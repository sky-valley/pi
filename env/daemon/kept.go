//go:build darwin || linux

package daemon

import (
	"bufio"
	"io"
	"os"
	"slices"
	"time"

	"github.com/sky-valley/pi/env/internal/frame"
	"golang.org/x/sys/unix"
)

// Kept terminals: pty with keep, ptyAttach, ptyList and ptyClose. The program
// runs under a holder (`pi-env hold`, kept_holder.go), a process of its own
// that outlives the daemon's connection, keeps the end of the output and
// serves attachments on a Unix socket in the user's runtime folder
// (kept_place.go). The daemon's requests are attachments to it
// (kept_attachment.go); cancelling one, or losing the connection, only
// detaches (docs/protocol.md).

// terminalFeatures are the hello features of terminals (pty) and kept
// terminals (keptPty).
var terminalFeatures = []string{"pty", "keptPty"}

const (
	// keptProtocol is the version of the daemon's protocol with its
	// holders, which may be of another release.
	keptProtocol = 1
	// infoLimit is how long ptyList waits for a holder's answer.
	infoLimit = 5 * time.Second
	// closeLimit is how long ptyClose waits for a holder's answer; it waits
	// up to 15 seconds for the program and attachments.
	closeLimit = 30 * time.Second
)

// holderExecutable is the binary startHolder runs as `pi-env hold`: this
// one (tests stand in another).
var holderExecutable = os.Executable

func keptScope(value any) (string, *failure) {
	scope, ok := asString(value)
	if !ok {
		return "", newFailure("EINVAL", "missing field scope")
	}
	return scope, nil
}

func unknownKept() *failure { return newFailure("ENOENT", "no kept terminal with this id") }

// keptStart is pty with keep: start a holder with the program, then attach
// from offset 0.
func keptStart(id uint32, json any, out *output, ctl *control, terms *terminals) (object, *failure) {
	// Checked here too, so a bad request fails before a holder starts.
	if _, fail := ptyRequestFromJSON(json); fail != nil {
		return nil, fail
	}
	scope, fail := keptScope(get(get(json, "keep"), "scope"))
	if fail != nil {
		return nil, fail
	}
	folder := scopePath(scope)
	terminal := newTerminalID()
	if fail := checkSocketPath(socketPath(folder, terminal)); fail != nil {
		return nil, fail
	}
	if fail := startHolder(folder, terminal, json); fail != nil {
		return nil, fail
	}
	conn, err := dialHolder(socketPath(folder, terminal))
	if err != nil {
		return nil, newFailure("spawn_error", "the kept terminal's holder does not answer: "+ioErrorText(err))
	}
	return follow(id, conn, object{"protocol": uint64(keptProtocol), "scope": scope, "op": "attach", "from": uint64(0)}, terminal, out, ctl, terms)
}

// startHolder starts `pi-env hold` in a session of its own, outside the
// daemon's process groups, so neither the daemon's exit nor its killing of
// what it started reaches it; it answers one line once the program runs.
func startHolder(folder, terminal string, json any) *failure {
	failed := func(err error) *failure { return newFailure("spawn_error", ioErrorText(unwrapPathError(err))) }
	executable, err := holderExecutable()
	if err != nil {
		return failed(err)
	}
	stdin, holderStdin, err := childPipe(false)
	if err != nil {
		return failed(err)
	}
	stdout, holderStdout, err := childPipe(true)
	if err != nil {
		stdin.Close()
		holderStdin.Close()
		return failed(err)
	}
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		stdin.Close()
		holderStdin.Close()
		stdout.Close()
		holderStdout.Close()
		return failed(err)
	}
	process, err := startProcess(executable, []string{executable, "hold", folder, terminal}, childEnvironment(object{}, true), "/", []*os.File{holderStdin, holderStdout, null}, false)
	holderStdin.Close()
	holderStdout.Close()
	null.Close()
	if err != nil {
		stdin.Close()
		stdout.Close()
		return failed(err)
	}
	written := writeAll(stdin, marshal(json))
	stdin.Close()
	line, _ := bufio.NewReader(stdout).ReadString('\n')
	stdout.Close()
	// The holder is this process's child until it exits: reaped by a
	// goroutine of its own, it leaves no zombie.
	go process.wait()
	report := parseJSON([]byte(line))
	if _, ok := asU64(get(report, "pid")); ok {
		return nil
	}
	if reported, ok := asObject(get(report, "error")); ok {
		code, ok := asString(reported["code"])
		if !ok {
			code = "spawn_error"
		}
		message, _ := asString(reported["message"])
		return newFailure(code, message)
	}
	if written != nil {
		return newFailure("spawn_error", "the kept terminal's holder took no request")
	}
	return newFailure("spawn_error", "the kept terminal's holder did not start")
}

// openKept is a connection to the holder of terminal; ENOENT when it does
// not exist, removing the files of a holder that is gone.
func openKept(scope, terminal string) (*os.File, *failure) {
	folder, ok, fail := scopeFolder(scope, false)
	if fail != nil {
		return nil, fail
	}
	if !ok || !validTerminalID(terminal) {
		return nil, unknownKept()
	}
	conn, err := dialHolder(socketPath(folder, terminal))
	if err != nil {
		if holderGone(err) {
			removeTerminalFiles(folder, terminal)
		}
		return nil, unknownKept()
	}
	return conn, nil
}

// holderGone reports whether a refused connection means the holder is gone:
// its socket file is missing or nobody listens on it (a holder renames its
// socket into place only once it listens).
func holderGone(err error) bool { return err == unix.ENOENT || err == unix.ECONNREFUSED }

// keptAttach is ptyAttach: attach to a kept terminal from an offset.
func keptAttach(id uint32, json any, out *output, ctl *control, terms *terminals) (object, *failure) {
	scope, fail := keptScope(get(json, "scope"))
	if fail != nil {
		return nil, fail
	}
	terminal, ok := asString(get(json, "id"))
	if !ok {
		return nil, missingField("id")
	}
	from, _ := asU64(get(json, "from"))
	conn, fail := openKept(scope, terminal)
	if fail != nil {
		return nil, fail
	}
	return follow(id, conn, object{"protocol": uint64(keptProtocol), "scope": scope, "op": "attach", "from": from}, "", out, ctl, terms)
}

// askHolder sends one request to a holder and reads its answer.
func askHolder(conn *os.File, request object, limit time.Duration) (any, *failure) {
	defer conn.Close()
	broken := func(err error) *failure { return newFailure("ECONNRESET", ioErrorText(unwrapPathError(err))) }
	if err := setReadTimeout(conn, limit); err != nil {
		return nil, broken(err)
	}
	writer := bufio.NewWriter(conn)
	if err := writeFrame(writer, frame.Frame{Kind: frame.Request, ID: 1, JSON: marshal(request)}); err != nil {
		return nil, broken(err)
	}
	reply, err := frame.Read(bufio.NewReader(conn))
	switch {
	case err == io.EOF:
		return nil, newFailure("ECONNRESET", "the kept terminal's holder ended")
	case err != nil:
		return nil, broken(err)
	case reply.Kind == frame.Error:
		return nil, remoteFailure(parseRequestJSON(reply.JSON))
	}
	return parseRequestJSON(reply.JSON), nil
}

// remoteFailure is the failure a holder reported.
func remoteFailure(json any) *failure {
	code, ok := asString(get(json, "code"))
	if !ok {
		code = "unknown"
	}
	message, _ := asString(get(json, "message"))
	return newFailure(code, message)
}

// writeFrame writes one frame and flushes it.
func writeFrame(w *bufio.Writer, f frame.Frame) error {
	if err := frame.Write(w, f); err != nil {
		return err
	}
	return w.Flush()
}

// keptList is ptyList: the kept terminals of a scope, oldest first; the
// files of holders that are gone are removed.
func keptList(json any) (object, *failure) {
	scope, fail := keptScope(get(json, "scope"))
	if fail != nil {
		return nil, fail
	}
	folder, ok, fail := scopeFolder(scope, false)
	if fail != nil {
		return nil, fail
	}
	terminals := []any{}
	if !ok {
		return object{"terminals": terminals}, nil
	}
	for _, terminal := range terminalIDs(folder) {
		conn, err := dialHolder(socketPath(folder, terminal))
		if err != nil {
			if holderGone(err) {
				removeTerminalFiles(folder, terminal)
			}
			continue
		}
		if info, fail := askHolder(conn, object{"protocol": uint64(keptProtocol), "scope": scope, "op": "info"}, infoLimit); fail == nil {
			terminals = append(terminals, info)
		}
	}
	// Stable, as Rust's sort_by_key; a terminal without startedAt goes first.
	slices.SortStableFunc(terminals, func(a, b any) int {
		startedA, okA := asU64(get(a, "startedAt"))
		startedB, okB := asU64(get(b, "startedAt"))
		switch {
		case okA != okB:
			if okA {
				return 1
			}
			return -1
		case startedA < startedB:
			return -1
		case startedA > startedB:
			return 1
		}
		return 0
	})
	return object{"terminals": terminals}, nil
}

// keptClose is ptyClose: kill a kept terminal's program and everything in
// its session, and end its holder.
func keptClose(json any) (object, *failure) {
	scope, fail := keptScope(get(json, "scope"))
	if fail != nil {
		return nil, fail
	}
	terminal, ok := asString(get(json, "id"))
	if !ok {
		return nil, missingField("id")
	}
	conn, fail := openKept(scope, terminal)
	if fail != nil {
		return nil, fail
	}
	if _, fail := askHolder(conn, object{"protocol": uint64(keptProtocol), "scope": scope, "op": "close"}, closeLimit); fail != nil {
		return nil, fail
	}
	return object{}, nil
}
