//go:build darwin || linux

package daemon

import (
	"bufio"
	"io"
	"os"
	"sync"
	"sync/atomic"

	"github.com/sky-valley/pi/env/internal/frame"
	"golang.org/x/sys/unix"
)

// The daemon's side of one attachment to a kept terminal: it relays the
// holder's output as the request's events, and ptyWrite, ptyResize and
// ptyForeground to the holder in arrival order. Cancelling the request, or
// the end of the connection, only detaches.

// attachment is what ptyWrite, ptyResize and ptyForeground reach for an
// attachment to a kept terminal.
type attachment struct {
	// toHolder are frames for the holder, written in order by the
	// attachment's writer.
	toHolder *frameQueue
	// ended is set once the holder reported the program's end: input then
	// fails with EBADF.
	ended atomic.Bool
	mu    sync.Mutex
	// asking are the ptyForeground requests the holder has not answered.
	asking []uint32
	// finished is set once the attachment finished: asking is answered.
	finished bool
}

func hasEnded() *failure { return newFailure("EBADF", "the terminal has ended") }

func (a *attachment) send(f frame.Frame) *failure {
	if a.ended.Load() || !a.toHolder.push(f) {
		return hasEnded()
	}
	return nil
}

// write queues input for the program.
func (a *attachment) write(payload []byte) (object, *failure) {
	if fail := a.send(frame.Frame{Kind: frame.Request, JSON: marshal(object{"op": "write"}), Payload: payload}); fail != nil {
		return nil, fail
	}
	return object{}, nil
}

// resize queues a size change, in order with the input.
func (a *attachment) resize(cols, rows uint16) (object, *failure) {
	if fail := a.send(frame.Frame{Kind: frame.Request, JSON: marshal(object{"op": "resize", "cols": uint64(cols), "rows": uint64(rows)})}); fail != nil {
		return nil, fail
	}
	return object{}, nil
}

// foreground asks the holder for the foreground job; it answers request id
// itself, through follow.
func (a *attachment) foreground(id uint32) *failure {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.finished {
		return hasEnded()
	}
	if fail := a.send(frame.Frame{Kind: frame.Request, ID: id, JSON: marshal(object{"op": "foreground"})}); fail != nil {
		return fail
	}
	a.asking = append(a.asking, id)
	return nil
}

// answered forgets a ptyForeground request the holder answered.
func (a *attachment) answered(id uint32) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, asked := range a.asking {
		if asked == id {
			a.asking = append(a.asking[:i], a.asking[i+1:]...)
			break
		}
	}
}

// finish marks the attachment finished and returns the ptyForeground
// requests left unanswered.
func (a *attachment) finish() []uint32 {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.finished = true
	asking := a.asking
	a.asking = nil
	return asking
}

// follow attaches with request (the holder's attach) and relays until the
// program ended and its output through the end was delivered, the request is
// cancelled (aborted; the program keeps running), or the holder is gone
// (ECONNRESET). With kept, the first event is pty's started with the
// terminal's id; otherwise attached.
func follow(id uint32, conn *os.File, request object, kept string, out *output, ctl *control, terms *terminals) (object, *failure) {
	defer conn.Close()
	// A cancel from now on detaches; one before it aborts.
	select {
	case <-ctl.wake:
	default:
	}
	if ctl.aborted.Load() {
		return nil, newFailure("aborted", "aborted")
	}
	broken := func(err error) *failure { return newFailure("ECONNRESET", ioErrorText(unwrapPathError(err))) }
	writer := bufio.NewWriter(conn)
	if err := writeFrame(writer, frame.Frame{Kind: frame.Request, JSON: marshal(request)}); err != nil {
		return nil, broken(err)
	}
	reader := bufio.NewReader(conn)
	first, err := frame.Read(reader)
	if err == io.EOF {
		return nil, newFailure("ECONNRESET", "the kept terminal's holder ended")
	}
	if err != nil {
		return nil, broken(err)
	}
	if first.Kind == frame.Error {
		return nil, remoteFailure(parseRequestJSON(first.JSON))
	}
	event := parseRequestJSON(first.JSON)
	if kept != "" {
		event = object{"kind": "started", "pid": get(event, "pid"), "kept": kept}
	}
	out.sendControl(frame.Frame{Kind: frame.Event, ID: id, JSON: marshal(event)})

	// Cancelling (either mode) detaches: shutting the socket down ends the
	// reads below.
	stop := new(atomic.Bool)
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		select {
		case <-ctl.wake:
			stop.Store(true)
			shutdownSocket(conn, unix.SHUT_RDWR)
		case <-finished:
		}
	}()
	toHolder := newFrameQueue()
	go func() {
		for {
			f, ok := toHolder.pop()
			if !ok {
				return
			}
			if writeFrame(writer, f) != nil {
				toHolder.close()
				return
			}
		}
	}()
	attached := &attachment{toHolder: toHolder}
	terms.add(id, &terminal{kept: attached})

	// Like a full pipe: reading from the holder waits while the link is
	// behind; the holder skips ahead if it must.
	gate := newGate(out)
	var exitCode int64
	exited := false
	for {
		f, err := frame.Read(reader)
		if err != nil {
			break
		}
		json := parseRequestJSON(f.JSON)
		kind, _ := asString(get(json, "kind"))
		switch {
		case f.Kind == frame.Event && kind == "output":
			event := frame.Frame{Kind: frame.Event, ID: id, JSON: marshal(object{"kind": "output", "offset": get(json, "offset")}), Payload: f.Payload}
			gate.pass(stop, func() bool {
				out.sendBulk(event, nil)
				return true
			})
		case f.Kind == frame.Event && kind == "ended":
			attached.ended.Store(true)
			exitCode, exited = asI64(get(json, "exitCode"))
		case f.Kind == frame.Result || f.Kind == frame.Error:
			attached.answered(f.ID)
			f.JSON = marshal(json)
			out.sendControl(f)
		}
	}
	terms.remove(id)
	toHolder.close()
	shutdownSocket(conn, unix.SHUT_RDWR)
	for _, asked := range attached.finish() {
		out.sendControl(frame.Frame{Kind: frame.Error, ID: asked, JSON: marshal(hasEnded().json())})
	}
	if stop.Load() {
		return nil, newFailure("aborted", "aborted")
	}
	if !exited {
		return nil, newFailure("ECONNRESET", "the kept terminal's holder ended before its program")
	}
	return object{"exitCode": exitCode}, nil
}

// frameQueue is the unbounded queue of frames for a holder, written in
// arrival order by one writer, so queueing never holds up the goroutine that
// reads the client's frames.
type frameQueue struct {
	mu     sync.Mutex
	frames []frame.Frame
	closed bool
	ready  chan struct{}
}

func newFrameQueue() *frameQueue { return &frameQueue{ready: make(chan struct{}, 1)} }

// push queues a frame; false once the writer has stopped.
func (q *frameQueue) push(f frame.Frame) bool {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return false
	}
	q.frames = append(q.frames, f)
	q.mu.Unlock()
	select {
	case q.ready <- struct{}{}:
	default:
	}
	return true
}

// pop waits for the next frame; false once closed.
func (q *frameQueue) pop() (frame.Frame, bool) {
	for {
		q.mu.Lock()
		if q.closed {
			q.mu.Unlock()
			return frame.Frame{}, false
		}
		if len(q.frames) > 0 {
			next := q.frames[0]
			q.frames[0] = frame.Frame{}
			q.frames = q.frames[1:]
			q.mu.Unlock()
			return next, true
		}
		q.mu.Unlock()
		<-q.ready
	}
}

// close stops the writer; frames still queued are dropped.
func (q *frameQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.frames = nil
	q.mu.Unlock()
	select {
	case q.ready <- struct{}{}:
	default:
	}
}
