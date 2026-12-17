//go:build darwin || linux

package daemon

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/sky-valley/pi/env/internal/frame"
	"golang.org/x/sys/unix"
)

// `pi-env hold <folder> <id>`: the holder of a kept terminal, a process of
// its own that outlives the daemon's connection. The daemon starts it in a
// session of its own with the pty request on stdin. It starts the program in
// a pseudo-terminal as pty does, reports { pid } or { error } as one line on
// stdout, and then keeps the last 4 MiB of output at absolute offsets and
// serves the daemon's attachments on its Unix socket, until the terminal is
// closed or a day after the program ended.

const (
	// ringBytes is the output kept for replay.
	ringBytes = 4 * 1024 * 1024
	// endedLifetime: a holder whose program ended exits this long after the
	// end unless it was closed before.
	endedLifetime = 24 * time.Hour
	// holderExitGrace: after the program exits, output still arriving is
	// collected until this much silence, as for pty.
	holderExitGrace = 100 * time.Millisecond
	// checkInterval is how often the holder checks that its socket and
	// metadata are still in place, to recreate them after a cleaner of
	// temporary files removed them.
	checkInterval = 5 * time.Second
	// outputChunk is the largest output event an attachment sends.
	outputChunk = 256 * 1024
	// killLimit is how long close waits for the program to end after it was
	// killed.
	killLimit = 10 * time.Second
	// drainLimit is how long close waits for attachments to send the output
	// through the end.
	drainLimit = 5 * time.Second
	// acceptWait is how long the listener waits for a connection before the
	// holder looks at its files again, and how long it waits after it could
	// not take one.
	acceptWait = time.Second
)

// ring is the last ringBytes of output and the absolute offset of its first
// byte. The byte at offset o is at buf[o % ringBytes].
type ring struct {
	start  uint64
	length int
	buf    []byte
}

func (r *ring) end() uint64 { return r.start + uint64(r.length) }

func (r *ring) push(data []byte) {
	if len(data) == 0 {
		return
	}
	if r.buf == nil {
		r.buf = make([]byte, ringBytes)
	}
	end := r.end() + uint64(len(data))
	if len(data) > ringBytes {
		data = data[len(data)-ringBytes:]
	}
	at := int((end - uint64(len(data))) % ringBytes)
	copied := copy(r.buf[at:], data)
	copy(r.buf, data[copied:])
	r.length = min(r.length+len(data), ringBytes)
	r.start = end - uint64(r.length)
}

// read is up to outputChunk bytes from offset, which is within the ring.
func (r *ring) read(offset uint64) []byte {
	n := int(min(r.end()-offset, outputChunk))
	chunk := make([]byte, n)
	at := int(offset % ringBytes)
	copied := copy(chunk, r.buf[at:])
	copy(chunk[copied:], r.buf)
	return chunk
}

type holder struct {
	folder, id, scope string
	tag               any
	pid               int
	startedAt         uint64
	// stop stops the reader and the writer of the program's terminal once
	// the end is recorded.
	stop       *atomic.Bool
	registered registration

	mu   sync.Mutex
	ring ring
	cols uint16
	rows uint16
	// running is the program's terminal (its master and input) while it
	// runs, nil once it ended and its output was collected: replay needs
	// neither a pseudo-terminal nor a goroutine waiting for input.
	running *terminal
	// exitCode is the exit code once running is nil.
	exitCode int64
	// sending counts the attachments still sending output.
	sending int
	closing bool
	// changed is closed and replaced when output arrives, the program ends,
	// an attachment detaches or stops sending (notify).
	changed chan struct{}
}

// notify wakes every waiter; the caller holds h.mu.
func (h *holder) notify() {
	close(h.changed)
	h.changed = make(chan struct{})
}

// wait waits, with h.mu held, until notify or deadline (zero: none); false
// once the deadline passed.
func (h *holder) wait(deadline time.Time) bool {
	changed := h.changed
	h.mu.Unlock()
	defer h.mu.Lock()
	if deadline.IsZero() {
		<-changed
		return true
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return false
	}
	timer := time.NewTimer(remaining)
	defer timer.Stop()
	select {
	case <-changed:
		return true
	case <-timer.C:
		return false
	}
}

// waitWhile waits, with h.mu held, while condition holds, at most limit.
func (h *holder) waitWhile(limit time.Duration, condition func() bool) {
	deadline := time.Now().Add(limit)
	for condition() && h.wait(deadline) {
	}
}

// hold runs the holder with its arguments (after "hold") and returns the
// process's exit status.
func hold(args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: pi-env hold <folder> <id> (started by pi-env serve)")
		return 2
	}
	folder, id := args[0], args[1]
	if !validTerminalID(id) {
		return 2
	}
	request, _ := io.ReadAll(os.Stdin)
	// Without a terminal of its own the holder gets no hangup anyway; this
	// keeps one sent to it by mistake from ending every kept program. Caught,
	// not ignored, so the program starts with the default disposition; a
	// broken pipe is an error, as in Rust.
	sink := make(chan os.Signal, 1)
	signal.Notify(sink, syscall.SIGHUP, syscall.SIGPIPE)
	h, messages, fail := startHold(folder, id, request)
	var report object
	if fail != nil {
		report = object{"error": fail.json()}
	} else {
		report = object{"pid": int64(h.pid)}
	}
	fmt.Fprintf(os.Stdout, "%s\n", marshal(report))
	if fail != nil {
		return 1
	}
	// The daemon's pipes are no business of the holder's: a connection over
	// SSH must close when the daemon exits.
	detachStdio()
	h.collect(messages)
	return h.linger()
}

// startHold binds the socket, starts the program and the goroutines that
// serve it (the socket's among them, so a running program is reported only
// with something to serve the request to close it: Rust fails the start if
// that thread cannot spawn, which a goroutine cannot), and writes the
// metadata.
func startHold(folder, id string, data []byte) (*holder, <-chan commandMessage, *failure) {
	json := parseJSON(data)
	if json == nil {
		return nil, nil, newFailure("EINVAL", "invalid request: not a JSON value")
	}
	scope, ok := asString(get(get(json, "keep"), "scope"))
	if !ok {
		return nil, nil, newFailure("EINVAL", "keep needs scope")
	}
	request, fail := ptyRequestFromJSON(json)
	if fail != nil {
		return nil, nil, fail
	}
	if !pathExists(request.cwd) {
		return nil, nil, newFailure("spawn_error", "Working directory does not exist: "+request.cwd)
	}
	listener, fail := listenHolder(folder, id, scope)
	if fail != nil {
		return nil, nil, fail
	}
	failed := func(err error) *failure {
		listener.close()
		removeTerminalFiles(folder, id)
		return newFailure("spawn_error", ioErrorText(unwrapPathError(err)))
	}
	master, process, err := spawnPty(request)
	if err != nil {
		return nil, nil, failed(err)
	}
	pid := process.pid
	// As for pty: once the program exits, the rest of its session is killed
	// before it is reaped.
	registered := newGroups().register(newGroup(process))
	term := &terminal{input: newQueue[input](), master: master, pid: pid}
	h := &holder{
		folder:     folder,
		id:         id,
		scope:      scope,
		tag:        get(get(json, "keep"), "tag"),
		pid:        pid,
		startedAt:  uint64(time.Now().UnixMilli()),
		stop:       new(atomic.Bool),
		registered: registered,
		cols:       request.cols,
		rows:       request.rows,
		running:    term,
		changed:    make(chan struct{}),
	}
	messages := make(chan commandMessage, 64)
	// The holder always reads, so a slow attachment never slows the program;
	// it skips ahead instead.
	go func() {
		term.read(h.stop, func(b []byte) bool {
			messages <- commandMessage{data: b}
			return true
		})
		messages <- commandMessage{ended: true}
	}()
	go func() {
		for {
			in, ok := term.input.pop()
			if !ok || !term.writeAll(in.data, h.stop) {
				term.input.close()
				return
			}
		}
	}()
	waitInBackground(process, &registered, messages, nil)
	h.mu.Lock()
	h.writeMetadata()
	h.mu.Unlock()
	go h.accept(listener)
	return h, messages, nil
}

// holderListener is the holder's listening socket and the inode it was
// bound as, to tell when the file was removed or replaced.
type holderListener struct {
	fd    int
	inode uint64
}

func (l *holderListener) close() { unix.Close(l.fd) }

// listenHolder binds the socket under a draft name and renames it into
// place, so a socket file at its path always listens: a client refused there
// may remove it as stale. It creates scope's folders first; folder must be
// theirs.
func listenHolder(folder, id, scope string) (*holderListener, *failure) {
	draft, path := socketDraft(folder, id), socketPath(folder, id)
	if fail := checkSocketPath(path); fail != nil {
		return nil, fail
	}
	// The last holder can remove the empty folder between mkdir and bind.
	// Once bound, even the draft keeps it.
	var fd int
	for {
		if fail := claimFolder(folder, scope); fail != nil {
			return nil, fail
		}
		_ = removeFile(draft)
		var err error
		fd, err = bindSocket(draft)
		if err == nil {
			break
		}
		if err != unix.ENOENT {
			return nil, ioFailure(err, "bind", path)
		}
	}
	var st unix.Stat_t
	err := unix.Chmod(draft, 0o600)
	if err == nil {
		err = rename(draft, path)
	}
	if err == nil {
		err = retry(func() error { return unix.Stat(path, &st) })
	}
	if err == nil {
		err = unix.SetNonblock(fd, true)
	}
	if err != nil {
		_ = removeFile(draft)
		unix.Close(fd)
		return nil, ioFailure(unwrapPathError(err), "bind", path)
	}
	return &holderListener{fd: fd, inode: uint64(st.Ino)}, nil
}

// claimFolder creates scope's folder (and the runtime folder) and checks that
// it is folder, the one the holder was given.
func claimFolder(folder, scope string) *failure {
	for {
		// The last holder can remove the empty folder right after it was
		// created: create it again.
		checked, ok, fail := scopeFolder(scope, true)
		if fail != nil {
			return fail
		}
		if !ok {
			continue
		}
		// Rust compares the two as Paths, by component.
		if !samePath(checked, folder) {
			return newFailure("EINVAL", "wrong folder for the terminal's scope")
		}
		return nil
	}
}

// bindSocket is a Unix socket bound at path and listening.
func bindSocket(path string) (int, error) {
	fd, err := unixSocket()
	if err != nil {
		return -1, err
	}
	err = unix.Bind(fd, &unix.SockaddrUnix{Name: path})
	if err == nil {
		err = unix.Listen(fd, unix.SOMAXCONN)
	}
	if err != nil {
		unix.Close(fd)
		return -1, err
	}
	return fd, nil
}

// detachStdio points stdin, stdout and stderr at /dev/null.
func detachStdio() {
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return
	}
	defer null.Close()
	for fd := range 3 {
		_ = unix.Dup2(int(null.Fd()), fd)
	}
}

// collect keeps the program's output until it exited and the terminal
// closed (or went silent after the exit, as for pty), then records the exit.
func (h *holder) collect(messages <-chan commandMessage) {
	var (
		status    int64 = -1
		exited    bool
		ended     bool
		idleUntil time.Time
	)
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for !exited || !ended {
		wait := time.Hour
		if !idleUntil.IsZero() {
			wait = time.Until(idleUntil)
			if wait < 0 {
				// A background job may keep the terminal open after the
				// program exited.
				break
			}
		}
		timer.Reset(wait)
		select {
		case message := <-messages:
			switch {
			case message.data != nil:
				h.mu.Lock()
				h.ring.push(message.data)
				h.notify()
				h.mu.Unlock()
				if exited {
					idleUntil = time.Now().Add(holderExitGrace)
				}
			case message.ended:
				ended = true
			case message.exited:
				exited = true
				if message.err != nil {
					// Waiting failed, so the exit code is unknown; the
					// session was killed.
					status, idleUntil = -1, time.Now()
				} else {
					status, idleUntil = message.code, time.Now().Add(holderExitGrace)
				}
			}
		case <-timer.C:
		}
	}
	h.stop.Store(true)
	// Readers that still send are drained, so they never block.
	go func() {
		for range messages {
		}
	}()
	h.mu.Lock()
	term := h.running
	h.running, h.exitCode = nil, status
	h.writeMetadata()
	h.notify()
	h.mu.Unlock()
	// Ends the writer waiting for input; the master's descriptor closes once
	// the reader and writer are out of it.
	term.input.close()
	term.master.Close()
}

// linger waits after the end to be closed, or exits on its own a day later.
func (h *holder) linger() int {
	h.mu.Lock()
	h.waitWhile(endedLifetime, func() bool { return !h.closing })
	if h.closing {
		// The connection that closes the terminal exits the process once it
		// answered.
		h.mu.Unlock()
		select {}
	}
	h.mu.Unlock()
	removeTerminalFiles(h.folder, h.id)
	return 0
}

// accept accepts the daemon's connections, and puts the socket and metadata
// back in place when they went missing.
func (h *holder) accept(listener *holderListener) {
	checked := time.Now()
	for {
		conn, err := listener.accept(acceptWait)
		switch {
		case err != nil:
			// Out of descriptors, say: wait as long as a quiet listener
			// would rather than spin, and try again. The program keeps
			// running; giving up would end it over what passes.
			time.Sleep(acceptWait)
		case conn != nil:
			go h.serve(conn)
		}
		if time.Since(checked) >= checkInterval {
			checked = time.Now()
			if repaired := h.repair(listener); repaired != nil {
				listener.close()
				listener = repaired
			}
		}
	}
}

// accept is a connection of one of the user's processes, after at most
// timeout; nil without one. It fails when the socket can't take one now
// (out of descriptors, say).
func (l *holderListener) accept(timeout time.Duration) (*os.File, error) {
	fds := []unix.PollFd{{Fd: int32(l.fd), Events: unix.POLLIN}}
	n, err := unix.Poll(fds, int(timeout.Milliseconds()))
	switch {
	case err == unix.EINTR:
		return nil, nil
	case err != nil:
		return nil, err
	case n == 0:
		return nil, nil
	}
	fd, err := acceptSocket(l.fd)
	switch err {
	case nil:
	// The client left before it was accepted.
	case unix.EAGAIN, unix.ECONNABORTED, unix.EINTR:
		return nil, nil
	default:
		return nil, err
	}
	// Only the holder's user may attach; the folder is private too, this
	// holds where it was not.
	if uid, err := peerUID(fd); err != nil || uid != os.Getuid() {
		unix.Close(fd)
		return nil, nil
	}
	if err := unix.SetNonblock(fd, false); err != nil {
		unix.Close(fd)
		return nil, err
	}
	return os.NewFile(uintptr(fd), "holder"), nil
}

// repair is a new socket when the old one's file was removed or replaced (by
// a cleaner of temporary files, say), with its folders and the metadata
// recreated, and recreates the metadata when only it is missing; nil while
// all is in place, when only the metadata was recreated, or when nothing
// could be recreated yet.
func (h *holder) repair(listener *holderListener) *holderListener {
	var st unix.Stat_t
	listening := unix.Lstat(socketPath(h.folder, h.id), &st) == nil && uint64(st.Ino) == listener.inode
	if listening && pathExists(metadataPath(h.folder, h.id)) {
		return nil
	}
	// Serialized with close, so a repair cannot put the files back after
	// close removed them.
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closing {
		return nil
	}
	var repaired *holderListener
	if listening {
		if claimFolder(h.folder, h.scope) != nil {
			return nil
		}
	} else {
		var fail *failure
		if repaired, fail = listenHolder(h.folder, h.id, h.scope); fail != nil {
			return nil
		}
	}
	h.writeMetadata()
	return repaired
}

// frameWriter is frames to one connection; the attachment's output and
// replies to its requests share it.
type frameWriter struct {
	mu sync.Mutex
	w  *bufio.Writer
}

func (w *frameWriter) send(f frame.Frame) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return writeFrame(w.w, f) == nil
}

// serve is one connection: its first frame says what it wants
// (docs/protocol.md has the internal protocol).
func (h *holder) serve(conn *os.File) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	writer := &frameWriter{w: bufio.NewWriter(conn)}
	first, err := frame.Read(reader)
	if err != nil {
		return
	}
	reply := func(result object, fail *failure) {
		if fail != nil {
			writer.send(frame.Frame{Kind: frame.Error, ID: first.ID, JSON: marshal(fail.json())})
		} else {
			writer.send(frame.Frame{Kind: frame.Result, ID: first.ID, JSON: marshal(result)})
		}
	}
	json := parseRequestJSON(first.JSON)
	if protocol, ok := asU64(get(json, "protocol")); !ok || protocol != keptProtocol {
		reply(nil, newFailure("EPROTO", "the kept terminal's holder speaks another version"))
		return
	}
	// A scope with the same folder name (a hash collision) does not see this
	// terminal.
	if scope, ok := asString(get(json, "scope")); !ok || scope != h.scope {
		reply(nil, unknownKept())
		return
	}
	switch op, _ := asString(get(json, "op")); op {
	case "info":
		reply(h.info(), nil)
	case "close":
		h.close()
		reply(object{}, nil)
		os.Exit(0)
	case "attach":
		h.attach(json, reader, writer, conn)
	default:
		reply(nil, newFailure("EINVAL", "unknown holder operation"))
	}
}

// attach is an attachment: output from the requested offset on one
// goroutine, the daemon's input, resizes and foreground queries in order on
// this one, until the daemon detaches.
func (h *holder) attach(json any, reader *bufio.Reader, writer *frameWriter, conn *os.File) {
	detached := new(atomic.Bool)
	h.mu.Lock()
	h.sending++
	h.mu.Unlock()
	from, _ := asU64(get(json, "from"))
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		h.sendOutput(writer, from, detached)
		// Everything through the end was sent: the daemon's read ends here.
		shutdownSocket(conn, unix.SHUT_WR)
		h.mu.Lock()
		h.sending--
		h.notify()
		h.mu.Unlock()
	}()
	for {
		request, err := frame.Read(reader)
		if err != nil {
			break
		}
		json := parseRequestJSON(request.JSON)
		switch op, _ := asString(get(json, "op")); op {
		case "write":
			h.mu.Lock()
			if h.running != nil {
				h.running.input.push(input{data: request.Payload})
			}
			h.mu.Unlock()
		case "resize":
			h.resize(json)
		case "foreground":
			result, fail := h.foreground()
			if fail != nil {
				writer.send(frame.Frame{Kind: frame.Error, ID: request.ID, JSON: marshal(fail.json())})
			} else {
				writer.send(frame.Frame{Kind: frame.Result, ID: request.ID, JSON: marshal(result)})
			}
		}
	}
	h.mu.Lock()
	detached.Store(true)
	h.notify()
	h.mu.Unlock()
	// The connection closes once the output stopped too.
	<-sent
}

// sendOutput sends attached (with the output's end at this moment: what
// comes before it is replay), then the kept output from requested on and
// live output; ended once the program ended, and returns once everything
// through its end was sent. An attachment that falls behind the ring skips
// ahead: the next output's offset shows the gap.
func (h *holder) sendOutput(writer *frameWriter, requested uint64, detached *atomic.Bool) {
	h.mu.Lock()
	start, end := h.ring.start, h.ring.end()
	offset := min(max(requested, start), end)
	var skipped uint64
	if start > requested {
		skipped = start - requested
	}
	attached := object{"kind": "attached", "pid": int64(h.pid), "cols": uint64(h.cols), "rows": uint64(h.rows), "from": offset, "skipped": skipped, "end": end}
	h.mu.Unlock()
	if !writer.send(frame.Frame{Kind: frame.Event, JSON: marshal(attached)}) {
		return
	}
	endedSent := false
	for {
		var next frame.Frame
		h.mu.Lock()
		for {
			if detached.Load() {
				h.mu.Unlock()
				return
			}
			if h.running == nil && !endedSent {
				endedSent = true
				next = frame.Frame{Kind: frame.Event, JSON: marshal(object{"kind": "ended", "exitCode": h.exitCode, "end": h.ring.end()})}
				break
			}
			if offset < h.ring.end() {
				at := max(offset, h.ring.start)
				data := h.ring.read(at)
				offset = at + uint64(len(data))
				next = frame.Frame{Kind: frame.Event, JSON: marshal(object{"kind": "output", "offset": at}), Payload: data}
				break
			}
			if h.running == nil {
				h.mu.Unlock()
				return
			}
			h.wait(time.Time{})
		}
		h.mu.Unlock()
		if !writer.send(next) {
			return
		}
	}
}

// info is what ptyList reports about this terminal.
func (h *holder) info() object {
	h.mu.Lock()
	defer h.mu.Unlock()
	return object{
		"id":        h.id,
		"pid":       int64(h.pid),
		"tag":       h.tag,
		"cols":      uint64(h.cols),
		"rows":      uint64(h.rows),
		"startedAt": h.startedAt,
		"end":       h.ring.end(),
		"exitCode":  h.exitValue(),
	}
}

// exitValue is the exit code, or nil while the program runs; the caller
// holds h.mu.
func (h *holder) exitValue() any {
	if h.running != nil {
		return nil
	}
	return h.exitCode
}

// writeMetadata writes the metadata file: who holds which program for which
// scope, and its end once it ended. The caller holds h.mu.
func (h *holder) writeMetadata() {
	var end any
	if h.running == nil {
		end = h.ring.end()
	}
	metadata := object{
		"holder":    int64(os.Getpid()),
		"pid":       int64(h.pid),
		"scope":     h.scope,
		"tag":       h.tag,
		"cols":      uint64(h.cols),
		"rows":      uint64(h.rows),
		"startedAt": h.startedAt,
		"exitCode":  h.exitValue(),
		"end":       end,
	}
	draft := metadataDraft(h.folder, h.id)
	write := func() error {
		if err := os.WriteFile(draft, marshal(metadata), 0o666); err != nil {
			return err
		}
		return rename(draft, metadataPath(h.folder, h.id))
	}
	err := write()
	// The last holder of the scope may have removed the empty folder just
	// now: claim it again, unless this terminal is being closed.
	if err != nil && !h.closing && claimFolder(h.folder, h.scope) == nil {
		err = write()
	}
	if err != nil {
		_ = removeFile(draft)
	}
}

func (h *holder) resize(json any) {
	cols, okCols := asU64(get(json, "cols"))
	rows, okRows := asU64(get(json, "rows"))
	if !okCols || !okRows {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.running != nil && h.running.setSize(uint16(cols), uint16(rows)) == nil {
		h.cols, h.rows = uint16(cols), uint16(rows)
		h.writeMetadata()
	}
}

// foreground is ptyForeground's answer: the group is read under the lock,
// the job's name outside it.
func (h *holder) foreground() (object, *failure) {
	h.mu.Lock()
	if h.running == nil {
		h.mu.Unlock()
		return nil, hasEnded()
	}
	group, err := h.running.foregroundGroup()
	h.mu.Unlock()
	if err != nil {
		return nil, ioFailure(err, "tcgetpgrp", "pty")
	}
	return foregroundReply(group, h.pid), nil
}

// close kills the program and its session, waits for its end and for
// attachments to send the output through it, and removes the files.
func (h *holder) close() {
	h.mu.Lock()
	h.closing = true
	h.notify()
	h.mu.Unlock()
	// Only while its registration stands: the waiter forgets it under the
	// lock before reaping the program.
	h.registered.kill()
	h.mu.Lock()
	h.waitWhile(killLimit, func() bool { return h.running != nil })
	h.waitWhile(drainLimit, func() bool { return h.sending > 0 })
	h.mu.Unlock()
	removeTerminalFiles(h.folder, h.id)
}
