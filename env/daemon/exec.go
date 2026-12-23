package daemon

import (
	"bytes"
	"encoding/hex"
	"errors"
	"maps"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/sky-valley/pi/env/internal/frame"
)

// exec: Durable's NodeExecutionEnv.exec semantics (docs/semantics.md), output
// streamed as output events; and what the commands of exec, pty and process
// share: cancellation, starting, reading pipes and reaping.

const (
	exitStdioGrace = 100 * time.Millisecond
	// unsentPoll is how often a delivery waiting for the link to drain looks
	// again.
	unsentPoll = 20 * time.Millisecond
	// readChunk is how much one read of a command's output takes.
	readChunk = 64 * 1024
)

// groups are the groups of the commands this daemon started and has not
// reaped, by registration: ended when the connection ends.
type groups struct {
	mu      sync.Mutex
	byToken map[uint64]*group
	// next is the last registration's token.
	next uint64
}

func newGroups() *groups { return &groups{byToken: map[uint64]*group{}} }

// registration is one command's entry in groups, its key there: a later
// command, even one with the same pid once this one is reaped, gets an entry
// of its own.
type registration struct {
	running *groups
	token   uint64
}

// register registers the group of a command just started.
func (g *groups) register(group *group) registration {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.next++
	g.byToken[g.next] = group
	return registration{running: g, token: g.next}
}

// kill ends the command's group while it is registered: whoever reaps the
// command forgets it first, so on Unix its pid names no other process here.
func (r registration) kill() {
	r.running.mu.Lock()
	defer r.running.mu.Unlock()
	if group, ok := r.running.byToken[r.token]; ok {
		group.end()
	}
}

// forget removes the registration, if it is still there, and hands back its
// group (nil if it was not), for the caller to release or close: on Windows
// closing it ends what is left in its job unless it was released.
func (r registration) forget() *group {
	r.running.mu.Lock()
	defer r.running.mu.Unlock()
	group := r.running.byToken[r.token]
	delete(r.running.byToken, r.token)
	return group
}

// end ends the command's group and forgets the registration, before the
// command is reaped, so that no kill looking in groups reaches a reused pid.
// Under the registry's lock: a killAll meanwhile waits for it, so a daemon
// that exits right after does not cut it short.
func (r registration) end() {
	r.running.mu.Lock()
	defer r.running.mu.Unlock()
	if group, ok := r.running.byToken[r.token]; ok {
		delete(r.running.byToken, r.token)
		group.end()
		group.close()
	}
}

// killAll ends the groups of every registered command.
func (g *groups) killAll() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, group := range g.byToken {
		group.end()
	}
}

// control is the cancellation of one request, registered before the request
// runs so a cancel that arrives first is not lost.
type control struct {
	// aborted: the command settles as aborted. killed: it is killed without
	// aborting, as cleanup() does, and settles with the killed process's status.
	aborted atomic.Bool
	killed  atomic.Bool
	// wake tells a running command that a flag was set.
	wake chan struct{}
}

func newControl() *control { return &control{wake: make(chan struct{}, 1)} }

func (c *control) cancel(kill bool) {
	if kill {
		c.killed.Store(true)
	} else {
		c.aborted.Store(true)
	}
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// targets are the running requests that follow-up requests address by the id
// in their target field: terminals (ptyWrite, ...) and processes
// (processWrite, ...).
type targets[T any] struct {
	mu   sync.Mutex
	byID map[uint32]*T
	// what names the kind in errors.
	what string
}

func newTargets[T any](what string) *targets[T] {
	return &targets[T]{byID: map[uint32]*T{}, what: what}
}

func (r *targets[T]) add(id uint32, value *T) {
	r.mu.Lock()
	r.byID[id] = value
	r.mu.Unlock()
}

func (r *targets[T]) remove(id uint32) {
	r.mu.Lock()
	delete(r.byID, id)
	r.mu.Unlock()
}

// find is the running request a follow-up request names in target.
func (r *targets[T]) find(json any) (*T, *failure) {
	target, ok := asU64(get(json, "target"))
	if !ok {
		return nil, newFailure("EINVAL", "missing field target")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.byID[uint32(target)]
	if !ok {
		return nil, newFailure("EBADF", "no running "+r.what+" with this id")
	}
	return value, nil
}

// launch is where and with which environment a command starts.
type launch struct {
	cwd        string
	env        object
	inheritEnv bool
}

// launchFromJSON reads a request's cwd (required: "<op> needs cwd"), env and
// inheritEnv (default true).
func launchFromJSON(json any, op string) (launch, *failure) {
	cwd, ok := asString(get(json, "cwd"))
	if !ok {
		return launch{}, newFailure("EINVAL", op+" needs cwd")
	}
	l := launch{cwd: cwd, inheritEnv: true}
	l.env, _ = asObject(get(json, "env"))
	if inherit, ok := asBool(get(json, "inheritEnv")); ok {
		l.inheritEnv = inherit
	}
	return l, nil
}

// argvField is the argv of a pty or process request: absent (false), or a
// non-empty array of strings.
func argvField(json any) ([]string, bool, *failure) {
	value := get(json, "argv")
	if value == nil {
		return nil, false, nil
	}
	argv, ok := asStrings(value)
	if !ok || len(argv) == 0 {
		return nil, false, newFailure("EINVAL", "argv must be a non-empty array of strings")
	}
	return argv, true, nil
}

type spillLimits struct{ afterBytes, afterLines uint64 }

type execRequest struct {
	launch
	command      string
	hasCommand   bool
	argv         []string
	hasArgv      bool
	shellPath    string
	hasShellPath bool
	timeout      time.Duration
	hasTimeout   bool
	spill        *spillLimits
	window       *window
}

func execRequestFromJSON(json any) (execRequest, *failure) {
	var r execRequest
	r.command, r.hasCommand = asString(get(json, "command"))
	r.argv, r.hasArgv = asStrings(get(json, "argv"))
	var fail *failure
	if r.launch, fail = launchFromJSON(json, "exec"); fail != nil {
		return r, fail
	}
	r.shellPath, r.hasShellPath = asString(get(json, "shellPath"))
	if ms, ok := asF64(get(json, "timeoutMs")); ok {
		seconds := ms / 1000
		// Rust's Duration::from_secs_f64 panics (and the request never
		// settles) on what it cannot represent; refuse it instead.
		if seconds < 0 || math.IsNaN(seconds) || seconds >= float64(math.MaxUint64) {
			return r, newFailure("EINVAL", "invalid field timeoutMs")
		}
		r.timeout, r.hasTimeout = secondsDuration(seconds), true
	}
	if spill, ok := asObject(get(json, "spill")); ok {
		afterBytes, ok1 := asU64(spill["afterBytes"])
		afterLines, ok2 := asU64(spill["afterLines"])
		if ok1 && ok2 {
			r.spill = &spillLimits{afterBytes, afterLines}
		}
	}
	if w, ok := windowFromJSON(get(json, "window")); ok {
		r.window = &w
	}
	return r, nil
}

func randomUUID() string {
	b := randomBytes()
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// ioErrorText is how Rust displays an I/O error: the system's text and its
// code, or the error's own text.
func ioErrorText(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		text := systemText(errno)
		if text != "" {
			text = strings.ToUpper(text[:1]) + text[1:]
		}
		return text + " (os error " + strconv.Itoa(int(errno)) + ")"
	}
	return err.Error()
}

// spill is the complete raw output, written to a file once it crosses either
// threshold, as Node's is.
type spill struct {
	spillLimits
	seenBytes    uint64
	seenNewlines uint64
	prefix       [][]byte
	file         *os.File
	path         string
	failed       string
}

func (s *spill) push(chunk []byte, tmpdir string) {
	if s.failed != "" || len(chunk) == 0 {
		return
	}
	if s.file == nil {
		s.seenBytes += uint64(len(chunk))
		s.seenNewlines += uint64(bytes.Count(chunk, []byte("\n")))
		lines := s.seenNewlines
		if chunk[len(chunk)-1] != '\n' {
			lines++
		}
		if s.seenBytes <= s.afterBytes && lines <= s.afterLines {
			s.prefix = append(s.prefix, append([]byte(nil), chunk...))
			return
		}
		if err := s.start(tmpdir); err != nil {
			s.failed = ioErrorText(err)
			return
		}
	}
	if err := writeAll(s.file, chunk); err != nil {
		s.failed = ioErrorText(err)
	}
}

// start is createTempFile({ prefix: "pi-output-", suffix: ".log" }): a fresh
// tmp- directory holding the file.
func (s *spill) start(tmpdir string) error {
	directory, err := mkdtemp(joinPath(tmpdir, "tmp-"))
	if err != nil {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			err = pathErr.Err
		}
		return err
	}
	path := joinPath(directory, "pi-output-"+randomUUID()+".log")
	file, err := openFile(path, modeAppend)
	if err != nil {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			err = pathErr.Err
		}
		return err
	}
	for _, chunk := range s.prefix {
		if err := writeAll(file, chunk); err != nil {
			file.Close()
			return err
		}
	}
	s.prefix = nil
	s.file, s.path = file, decodeUTF8([]byte(path))
	return nil
}

func (s *spill) close() {
	if s != nil && s.file != nil {
		s.file.Close()
	}
}

// commandMessage is what a command's readers and waiter report.
type commandMessage struct {
	stream int // for data and end of output
	data   []byte
	ended  bool
	exited bool
	code   int64
	err    error
}

// readPipe reads pipe until it ends or fails, sending each chunk; with a
// gate (no output window), reading waits while too much output is unsent.
// It stops when done closes.
func readPipe(stream int, pipe *os.File, messages chan<- commandMessage, done <-chan struct{}, stop *atomic.Bool, g *gate) {
	buf := make([]byte, readChunk)
	for !stop.Load() {
		n, err := pipe.Read(buf)
		if n > 0 {
			deliver := func() bool {
				select {
				case messages <- commandMessage{stream: stream, data: append([]byte(nil), buf[:n]...)}:
					return true
				case <-done:
					return false
				}
			}
			if !g.pass(stop, deliver) {
				return
			}
		}
		if err != nil {
			break
		}
	}
	select {
	case messages <- commandMessage{stream: stream, ended: true}:
	case <-done:
	}
}

// waitInBackground reaps the command on a goroutine of its own, which
// reports its exit unless done closes first. With ending, the registration
// of a process or pty program, what the command started in its group is
// killed once it exits, before it is reaped and its exit reported.
func waitInBackground(process child, ending *registration, messages chan<- commandMessage, done <-chan struct{}) {
	go func() {
		var code int64
		var err error
		if ending == nil {
			code, err = process.wait()
		} else {
			exited := process.waitForExit()
			// After a failed wait, ending the group kills the program, so the
			// reap below still returns.
			ending.end()
			code, err = process.wait()
			if exited != nil {
				err = exited
			}
		}
		select {
		case messages <- commandMessage{exited: true, code: code, err: err}:
		case <-done:
		}
	}()
}

func outputFrame(id uint32, stream, text string, skipped object) frame.Frame {
	json := object{"kind": "output", "stream": stream}
	if skipped != nil {
		json["skipped"] = skipped
	}
	return frame.Frame{Kind: frame.Event, ID: id, JSON: marshal(json), Payload: []byte(text)}
}

// runExec runs one command, sending output events for request id, until it
// settles.
func runExec(id uint32, request execRequest, tmpdir string, out *output, ctl *control, running *groups) (object, *failure) {
	if ctl.aborted.Load() {
		return nil, newFailure("aborted", "aborted")
	}
	// A string runs through the shell (as its last argument, on stdin for
	// legacy WSL bash, or in an environment variable for bash on Windows);
	// argv runs directly.
	var (
		program      string
		args         []string
		stdinCommand string
		pipeCommand  bool
	)
	// The request's launch; under transportEnv its env is a copy with the
	// command added.
	shellLaunch := request.launch
	switch {
	case request.hasCommand:
		shell, fail := resolveShell(request.shellPath, request.hasShellPath)
		if fail != nil {
			return nil, fail
		}
		program, args = shell.program, shell.args
		switch shell.transport {
		case transportArgv:
			args = append(args, request.command)
		case transportStdin:
			stdinCommand, pipeCommand = request.command, true
		case transportEnv:
			env := maps.Clone(shellLaunch.env)
			if env == nil {
				env = object{}
			}
			env[shellCommandEnvVar] = request.command
			shellLaunch.env = env
		}
	case request.hasArgv:
		if len(request.argv) == 0 {
			return nil, newFailure("spawn_error", "Empty argv: no program to run")
		}
		resolved, fail := resolveArgvProgram(request.argv[0], request.cwd, request.env)
		if fail != nil {
			return nil, fail
		}
		program, args = resolved, request.argv[1:]
	default:
		return nil, newFailure("EINVAL", "exec needs command or argv")
	}
	if !pathExists(request.cwd) {
		return nil, newFailure("spawn_error", "Working directory does not exist: "+request.cwd+"\nCannot execute bash commands.")
	}
	command, fail := startCommand(program, args, shellLaunch, pipeCommand)
	if fail != nil {
		return nil, fail
	}
	// The process runs once the spawn returns: its run time and the deadline
	// count from here, not from after the setup below (writing the command to
	// its stdin may wait for it to read), and not the work of the spawn itself.
	started := time.Now()
	if pipeCommand {
		// As Rust's `let _ = stdin.write_all(...)`: a shell that exits without
		// reading its script reports through its exit code.
		_ = writeAll(command.stdin, []byte(stdinCommand))
		command.stdin.Close()
	}
	registered := running.register(command.group)
	var deadline time.Time
	if request.hasTimeout {
		deadline = started.Add(request.timeout)
	}
	stop := new(atomic.Bool)
	done := make(chan struct{})
	defer close(done)
	messages := make(chan commandMessage, 64)
	// Without a window, output is not coalesced; reading then waits for the
	// link.
	var readers *gate
	if request.window == nil {
		readers = newGate(out)
	}
	for stream, pipe := range command.output {
		go readPipe(stream, pipe, messages, done, stop, readers)
	}
	waitInBackground(command.process, nil, messages, done)

	decoders := [2]*decoder{newStreamDecoder(), newStreamDecoder()}
	var spilled *spill
	if request.spill != nil {
		spilled = &spill{spillLimits: *request.spill}
	}
	defer spilled.close()
	var held *pending
	if request.window != nil {
		held = newPending(*request.window)
	}
	unsent := new(atomic.Int64)
	names := [2]string{"stdout", "stderr"}
	emit := func(stream int, text string) {
		if text == "" {
			return
		}
		if held != nil {
			held.push(names[stream], text)
		} else {
			out.sendBulk(outputFrame(id, names[stream], text, nil), nil)
		}
	}
	deliver := func() {
		for _, event := range held.take() {
			out.sendBulk(outputFrame(id, event.stream, event.text, event.skipped), unsent)
		}
	}
	var (
		ended     [2]bool
		exited    bool
		reported  bool
		code      int64
		waitErr   error
		idleUntil time.Time
		timedOut  bool
		aborted   bool
		killed    bool
		// When the process exited, if before a timeout or abort: then only
		// what it left running held the pipes.
		exitedBeforeInterruption time.Duration
		exitedBefore             bool
	)
	kill := func() {
		if !killed {
			killed = true
			registered.kill()
		}
	}
	if ctl.killed.Load() {
		kill()
	}
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		now := time.Now()
		// Node's timer stays armed until the command settles, including the
		// grace period after exit.
		if !timedOut && request.hasTimeout && !now.Before(deadline) {
			timedOut = true
			kill()
		}
		if exited && ended[0] && ended[1] {
			break
		}
		if !idleUntil.IsZero() && !now.Before(idleUntil) {
			if !readers.isHeld() {
				// A descendant may hold the pipes open after the process
				// exited; stop waiting for it.
				break
			}
			// Silence while the link holds a reader up is not the end of
			// the output: the pipe may hold more.
			idleUntil = now.Add(exitStdioGrace)
		}
		if held != nil && !held.isEmpty() && !now.Before(held.nextSend) && unsent.Load() == 0 {
			deliver()
		}
		wait := time.Hour
		if request.hasTimeout && !timedOut {
			wait = min(wait, max(deadline.Sub(now), 0))
		}
		if !idleUntil.IsZero() {
			wait = min(wait, max(idleUntil.Sub(now), 0))
		}
		if held != nil && !held.isEmpty() {
			if unsent.Load() > 0 {
				wait = min(wait, unsentPoll)
			} else {
				wait = min(wait, max(held.nextSend.Sub(now), 0))
			}
		}
		timer.Reset(wait)
		select {
		case message := <-messages:
			switch {
			case message.data != nil:
				emit(message.stream, decoders[message.stream].decode(message.data, false))
				if spilled != nil {
					spilled.push(message.data, tmpdir)
					if spilled.failed != "" {
						kill()
					}
				}
				if exited {
					idleUntil = time.Now().Add(exitStdioGrace)
				}
			case message.ended:
				ended[message.stream] = true
			case message.exited:
				exited = true
				if !timedOut && !aborted {
					exitedBeforeInterruption, exitedBefore = time.Since(started), true
				}
				if message.err != nil {
					waitErr = message.err
					idleUntil = time.Now()
				} else {
					reported, code = true, message.code
					idleUntil = time.Now().Add(exitStdioGrace)
				}
			}
		case <-ctl.wake:
			if ctl.aborted.Load() {
				aborted = true
				kill()
			}
			if ctl.killed.Load() {
				kill()
			}
		case <-timer.C:
		}
	}
	// Like Node destroying its streams: stop reading, so the pipes close even
	// if a descendant still holds them.
	stop.Store(true)
	for _, pipe := range command.output {
		pipe.Close()
	}
	// What the command left running in the background (`server &`, `start /b
	// server`) keeps running once it settled, as Node leaves it; only a kill
	// while it runs reaches it.
	if group := registered.forget(); group != nil {
		group.release()
	}
	emit(0, decoders[0].decode(nil, true))
	emit(1, decoders[1].decode(nil, true))
	if held != nil && !held.isEmpty() {
		deliver()
	}
	// A timeout or abort carries the spill file and, when the process had
	// exited before it, its exit code and run time.
	interrupted := func(reason string) *failure {
		extra := object{}
		if spilled != nil && spilled.path != "" {
			extra["spillPath"] = spilled.path
		}
		if exitedBefore && reported {
			extra["exitCode"] = code
			// As Rust's `as_millis() as u64`: whole milliseconds, truncated.
			extra["exitedAfterMs"] = uint64(exitedBeforeInterruption.Milliseconds())
		}
		return newFailure(reason, reason).withExtra(extra)
	}
	if timedOut {
		return nil, interrupted("timeout")
	}
	if aborted {
		return nil, interrupted("aborted")
	}
	if spilled != nil && spilled.failed != "" {
		return nil, newFailure("unknown", "Failed to preserve complete shell output: "+spilled.failed)
	}
	if waitErr != nil {
		return nil, newFailure("spawn_error", waitErr.Error())
	}
	if !reported {
		return nil, newFailure("spawn_error", "process did not report its exit")
	}
	result := object{"exitCode": code}
	if spilled != nil && spilled.path != "" {
		result["spillPath"] = spilled.path
	}
	return result, nil
}

// command is a started command: its process, its group, its output pipes
// (stdout, stderr), and its stdin when the command goes there.
type command struct {
	process child
	group   *group
	output  [2]*os.File
	stdin   *os.File
}

// close closes the daemon's ends of the command's pipes.
func (c *command) close() {
	for _, pipe := range c.output {
		pipe.Close()
	}
	if c.stdin != nil {
		c.stdin.Close()
	}
}

// startCommand starts program with args in the launch's working directory
// and environment, stdin empty (or a pipe), and stdout and stderr piped, with
// its group.
func startCommand(program string, args []string, l launch, pipeStdin bool) (*command, *failure) {
	spawnError := func(err error) (*command, *failure) {
		return nil, newFailure("spawn_error", ioErrorText(unwrapPathError(err)))
	}
	var parentEnds, childEnds []*os.File
	closeAll := func() {
		for _, f := range append(parentEnds, childEnds...) {
			f.Close()
		}
	}
	var stdin *os.File
	if pipeStdin {
		ours, theirs, err := childPipe(false)
		if err != nil {
			return spawnError(err)
		}
		childEnds, parentEnds = append(childEnds, theirs), append(parentEnds, ours)
		stdin = ours
	} else {
		null, err := openNullInput()
		if err != nil {
			return spawnError(err)
		}
		childEnds = append(childEnds, null)
	}
	var outputs [2]*os.File
	for i := range outputs {
		ours, theirs, err := childPipe(true)
		if err != nil {
			closeAll()
			return spawnError(err)
		}
		childEnds, parentEnds = append(childEnds, theirs), append(parentEnds, ours)
		outputs[i] = ours
	}
	process, group, err := spawnProcess(program, args, l.cwd, l.env, l.inheritEnv, childEnds)
	for _, f := range childEnds {
		f.Close()
	}
	childEnds = nil
	if err != nil {
		closeAll()
		return spawnError(err)
	}
	return &command{process: process, group: group, output: outputs, stdin: stdin}, nil
}

func unwrapPathError(err error) error {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}
