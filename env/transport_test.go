package env

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sky-valley/pi/env/internal/frame"
)

// Ported from upstream's packages/env/test/connection.test.ts "Connection
// over a transport" (492bd42e5).

// pipeEnd is one transport pipeTransport opened.
type pipeEnd struct {
	closed atomic.Bool
	events *TransportEvents
	stdin  io.WriteCloser
	cmd    *exec.Cmd
}

func (p *pipeEnd) Write(data []byte) (int, error) { return p.stdin.Write(data) }

func (p *pipeEnd) Close() error {
	p.closed.Store(true)
	return p.cmd.Process.Kill()
}

// pipeTransport is a transport to the real daemon over its pipes, as a
// relay would carry them: noise before the sync line, every chunk split into
// single bytes, so chunk boundaries carry no meaning.
func pipeTransport(mu *sync.Mutex, opened *[]*pipeEnd) func(context.Context, string, *TransportEvents) (Transport, error) {
	return func(_ context.Context, token string, events *TransportEvents) (Transport, error) {
		// It runs on the connection's goroutine: errors are returned, never
		// t.Fatal.
		cmd := exec.Command(testDaemon, "serve", "--token", token)
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return nil, err
		}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		stderr, err := cmd.StderrPipe()
		if err != nil {
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		end := &pipeEnd{events: events, stdin: stdin, cmd: cmd}
		mu.Lock()
		*opened = append(*opened, end)
		mu.Unlock()
		events.Data([]byte("relay banner\n"))
		var readers sync.WaitGroup
		readers.Add(2)
		go func() {
			defer readers.Done()
			buf := make([]byte, 4096)
			for {
				n, err := stdout.Read(buf)
				for _, b := range buf[:n] {
					events.Data([]byte{b})
				}
				if err != nil {
					return
				}
			}
		}()
		go func() {
			defer readers.Done()
			buf := make([]byte, 4096)
			for {
				n, err := stderr.Read(buf)
				if n > 0 {
					events.Log(string(buf[:n]))
				}
				if err != nil {
					return
				}
			}
		}()
		go func() {
			readers.Wait()
			_ = cmd.Wait()
			events.End(errors.New("pipe closed"))
		}()
		return end, nil
	}
}

func TestConnectionSpeaksTheProtocolOverATransport(t *testing.T) {
	var mu sync.Mutex
	var opened []*pipeEnd
	var logged logs
	connection := NewConnection(ConnectionOptions{Transport: pipeTransport(&mu, &opened), OnLog: logged.add})
	t.Cleanup(connection.Close)
	info, err := connection.Info(background())
	mustDo(t, err)
	if info.Protocol != 1 {
		t.Fatalf("protocol %d", info.Protocol)
	}
	reply, err := connection.Request(background(), "lstat", map[string]any{"path": info.Home}, nil)
	mustDo(t, err)
	var stat struct {
		Kind string `json:"kind"`
	}
	mustDo(t, json.Unmarshal(reply.JSON, &stat))
	if stat.Kind != "directory" {
		t.Fatalf("kind %q", stat.Kind)
	}
	waitFor(t, 5*time.Second, "the relay's noise to be logged", func() bool {
		return slices.Contains(logged.all(), "relay banner")
	})
	connection.Close()
	mu.Lock()
	defer mu.Unlock()
	if len(opened) != 1 || !opened[0].closed.Load() {
		t.Fatalf("%d transports opened, the first closed: %v", len(opened), len(opened) > 0 && opened[0].closed.Load())
	}
}

func TestConnectionFailsRequestsWithTheTransportsReasonAndOpensANewOne(t *testing.T) {
	var mu sync.Mutex
	var opened []*pipeEnd
	connection := NewConnection(ConnectionOptions{Transport: pipeTransport(&mu, &opened)})
	t.Cleanup(connection.Close)
	first, err := connection.Session(background())
	mustDo(t, err)
	pending := make(chan error, 1)
	sent := make(chan struct{})
	go func() {
		_, err := connection.Request(background(), "exec", map[string]any{"command": "sleep 5", "cwd": "/"}, &RequestOptions{OnStart: func(uint32, int) { close(sent) }})
		pending <- err
	}()
	<-sent
	mu.Lock()
	opened[0].events.End(errors.New("the relay went away"))
	mu.Unlock()
	err = <-pending
	if !IsConnectionLost(err) || err.Error() != "the relay went away" {
		t.Fatalf("%v (lost %v), want the relay went away", err, IsConnectionLost(err))
	}
	second, err := connection.Session(background())
	mustDo(t, err)
	if second == first {
		t.Fatalf("the same session %d after the transport ended", first)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(opened) != 2 {
		t.Fatalf("%d transports opened, want 2", len(opened))
	}
}

func TestConnectionReportsAFailingTransportAsALostSpawnErrorAndTriesAgain(t *testing.T) {
	var attempts atomic.Int32
	connection := NewConnection(ConnectionOptions{Transport: func(context.Context, string, *TransportEvents) (Transport, error) {
		attempts.Add(1)
		return nil, errors.New("Radius refused the channel (503)")
	}})
	t.Cleanup(connection.Close)
	err := startError(t, connection)
	if err.Code != "spawn_error" || !IsConnectionLost(err) || err.Message != "Radius refused the channel (503)" {
		t.Fatalf("%s %q (lost %v)", err.Code, err.Message, IsConnectionLost(err))
	}
	startError(t, connection)
	if n := attempts.Load(); n != 2 {
		t.Fatalf("%d attempts, want 2", n)
	}
	// Its own errors stand.
	refusing := NewConnection(ConnectionOptions{Transport: func(context.Context, string, *TransportEvents) (Transport, error) {
		return nil, newRemoteError(map[string]any{"code": "EACCES", "message": "not yours"})
	}})
	t.Cleanup(refusing.Close)
	refusal := startError(t, refusing)
	if refusal.Code != "EACCES" || IsConnectionLost(refusal) {
		t.Fatalf("%s %q (lost %v), want EACCES not lost", refusal.Code, refusal.Message, IsConnectionLost(refusal))
	}
}

// silentTransport takes what is written and ends nothing.
type silentTransport struct{ closed atomic.Bool }

func (s *silentTransport) Write(p []byte) (int, error) { return len(p), nil }
func (s *silentTransport) Close() error                { s.closed.Store(true); return nil }

func TestConnectionFailsTheStartWithTheEndsReasonAndTheLoggedText(t *testing.T) {
	connection := NewConnection(ConnectionOptions{Transport: func(_ context.Context, _ string, events *TransportEvents) (Transport, error) {
		time.AfterFunc(10*time.Millisecond, func() {
			events.Log("machine is offline\n")
			events.End(errors.New("channel closed (1011)"))
		})
		return &silentTransport{}, nil
	}})
	t.Cleanup(connection.Close)
	err := startError(t, connection)
	if want := "channel closed (1011)\nremote stderr:\nmachine is offline"; !IsConnectionLost(err) || err.Message != want {
		t.Fatalf("%q (lost %v), want %q", err.Message, IsConnectionLost(err), want)
	}
}

// TestConnectionClosesATransportOpenedAfterItClosed: a transport that opens
// once the connection was closed is closed again, and the start fails as
// closed.
func TestConnectionClosesATransportOpenedAfterItClosed(t *testing.T) {
	opening := make(chan struct{})
	release := make(chan struct{})
	transport := &silentTransport{}
	connection := NewConnection(ConnectionOptions{Transport: func(context.Context, string, *TransportEvents) (Transport, error) {
		close(opening)
		<-release
		return transport, nil
	}})
	started := make(chan error, 1)
	go func() {
		_, err := connection.Info(background())
		started <- err
	}()
	select {
	case <-opening:
	case err := <-started:
		t.Fatalf("the start ended without opening the transport: %v", err)
	}
	// Close waits for the start in progress, which this transport holds
	// until it is released.
	closing := make(chan struct{})
	go func() {
		connection.Close()
		close(closing)
	}()
	select {
	case <-closing:
		t.Fatal("Close returned while the start was still opening its transport")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	<-closing
	if !transport.closed.Load() {
		t.Fatal("Close returned before the transport opened after it was closed")
	}
	err := <-started
	if err == nil || err.Error() != "Connection closed" || IsConnectionLost(err) {
		t.Fatalf("%v, want Connection closed", err)
	}
}

// TestCommandFuncSpawnErrorStands: a spawn_error the command function returns
// fails the start as it is (upstream's "anything else failing the start is a
// spawn error"); other errors become a lost spawn_error with their message.
func TestCommandFuncSpawnErrorStands(t *testing.T) {
	connection := NewConnection(ConnectionOptions{CommandFunc: func(context.Context) ([]string, error) {
		return nil, newRemoteError(map[string]any{"code": "spawn_error", "message": "no daemon for this host"})
	}})
	t.Cleanup(connection.Close)
	err := startError(t, connection)
	if err.Code != "spawn_error" || err.Message != "no daemon for this host" || IsConnectionLost(err) {
		t.Fatalf("%s %q (lost %v), want the spawn_error as it is", err.Code, err.Message, IsConnectionLost(err))
	}
	wrapping := NewConnection(ConnectionOptions{CommandFunc: func(context.Context) ([]string, error) {
		return nil, newRemoteError(map[string]any{"code": "EACCES", "message": "not yours"})
	}})
	t.Cleanup(wrapping.Close)
	err = startError(t, wrapping)
	if err.Code != "spawn_error" || err.Message != "not yours" || !IsConnectionLost(err) {
		t.Fatalf("%s %q (lost %v), want a lost spawn_error", err.Code, err.Message, IsConnectionLost(err))
	}
}

// TestFailedStartUsesASessionNumber: every start takes the next session
// number, as upstream numbers its Session before it opens the transport.
func TestFailedStartUsesASessionNumber(t *testing.T) {
	var attempts atomic.Int32
	connection := NewConnection(ConnectionOptions{CommandFunc: func(context.Context) ([]string, error) {
		if attempts.Add(1) == 1 {
			return nil, errors.New("not yet")
		}
		return []string{testDaemon}, nil
	}})
	t.Cleanup(connection.Close)
	startError(t, connection)
	id, err := connection.Session(background())
	mustDo(t, err)
	if id != 2 {
		t.Fatalf("session %d after a failed start, want 2", id)
	}
}

// helloTransport answers the hello itself, as a daemon would, then calls
// after (if set) with its events.
type helloTransport struct {
	token  string
	events *TransportEvents
	after  func(*TransportEvents)
	closed atomic.Bool
	mu     sync.Mutex
	input  []byte
}

func (h *helloTransport) Write(p []byte) (int, error) {
	h.mu.Lock()
	h.input = append(h.input, p...)
	var answers []frame.Frame
	for {
		f, err := frame.Read(bytes.NewReader(h.input))
		if err != nil {
			break
		}
		h.input = h.input[4+9+len(f.JSON)+len(f.Payload):]
		if f.Kind == frame.Request && bytes.Contains(f.JSON, []byte(`"op":"hello"`)) {
			answers = append(answers, frame.Frame{Kind: frame.Result, ID: f.ID, JSON: []byte(`{"protocol":1,"version":"test","os":"linux","arch":"x86_64","home":"/","tmpdir":"/tmp","separator":"/","cwd":"/","pid":1}`)})
		}
	}
	h.mu.Unlock()
	for _, answer := range answers {
		var out bytes.Buffer
		out.WriteString("PI-ENV " + h.token + "\n")
		_ = frame.Write(&out, answer)
		h.events.Data(out.Bytes())
		if h.after != nil {
			h.after(h.events)
		}
	}
	return len(p), nil
}

func (h *helloTransport) Close() error { h.closed.Store(true); return nil }

func helloConnection(t *testing.T, after func(*TransportEvents)) (*Connection, *helloTransport) {
	t.Helper()
	opened := make(chan *helloTransport, 1)
	connection := NewConnection(ConnectionOptions{Transport: func(_ context.Context, token string, events *TransportEvents) (Transport, error) {
		h := &helloTransport{token: token, events: events, after: after}
		opened <- h
		return h, nil
	}})
	t.Cleanup(connection.Close)
	_, err := connection.Info(background())
	mustDo(t, err)
	return connection, <-opened
}

// TestStreamEndingBetweenTheHellosAnswerAndReadyFailsTheSessionAtOnce locks
// a window pi does not have: the stream ends after the hello was answered
// but before the start marks the session ready. The start succeeds (its
// answer came first) and the session is torn down at once, not kept until
// the silence limit.
func TestStreamEndingBetweenTheHellosAnswerAndReadyFailsTheSessionAtOnce(t *testing.T) {
	var events atomic.Pointer[TransportEvents]
	beforeReady = func(*session) { events.Load().End(errors.New("the relay went away")) }
	t.Cleanup(func() { beforeReady = nil })
	connection, h := helloConnection(t, func(e *TransportEvents) { events.Store(e) })
	connection.mu.Lock()
	s := connection.session
	connection.mu.Unlock()
	if s != nil {
		t.Fatalf("session %d is still live after its stream ended", s.id)
	}
	// The teardown closes the transport without waiting for it to be gone.
	waitFor(t, 5*time.Second, "the transport to be closed", h.closed.Load)
}

// TestHelloAnsweredBeforeTheStreamEndedWins: a hello answered before the
// stream ends (before ready) starts the session, as upstream's race settles
// with what came first; the wait sees both at once.
func TestHelloAnsweredBeforeTheStreamEndedWins(t *testing.T) {
	beforeHello = func(s *session) { <-s.failed }
	t.Cleanup(func() { beforeHello = nil })
	for range 50 {
		connection := NewConnection(ConnectionOptions{Transport: func(_ context.Context, token string, events *TransportEvents) (Transport, error) {
			return &helloTransport{token: token, events: events, after: func(e *TransportEvents) { e.End(errors.New("the relay went away")) }}, nil
		}})
		_, err := connection.Info(background())
		connection.Close()
		if err != nil {
			t.Fatalf("the start failed although its hello was answered first: %v", err)
		}
	}
}

func TestTransportEndWithoutAReasonLosesTheConnection(t *testing.T) {
	var mu sync.Mutex
	var opened []*pipeEnd
	connection := NewConnection(ConnectionOptions{Transport: pipeTransport(&mu, &opened)})
	t.Cleanup(connection.Close)
	_, err := connection.Session(background())
	mustDo(t, err)
	pending := make(chan error, 1)
	sent := make(chan struct{})
	go func() {
		_, err := connection.Request(background(), "exec", map[string]any{"command": "sleep 5", "cwd": "/"}, &RequestOptions{OnStart: func(uint32, int) { close(sent) }})
		pending <- err
	}()
	<-sent
	mu.Lock()
	opened[0].events.End(nil)
	mu.Unlock()
	err = <-pending
	if !IsConnectionLost(err) || err.Error() != "pi-env connection lost" {
		t.Fatalf("%v (lost %v), want pi-env connection lost", err, IsConnectionLost(err))
	}
}

// TestCorruptFrameWhileTheTransportOpensClosesIt: what a transport sends
// before it returned can lose the session; the start fails and the
// transport it then returns is closed.
func TestCorruptFrameWhileTheTransportOpensClosesIt(t *testing.T) {
	transport := &silentTransport{}
	connection := NewConnection(ConnectionOptions{Transport: func(_ context.Context, token string, events *TransportEvents) (Transport, error) {
		events.Data([]byte("PI-ENV " + token + "\n\x00\x00\x00\x03"))
		return transport, nil
	}})
	t.Cleanup(connection.Close)
	err := startError(t, connection)
	if !IsConnectionLost(err) || err.Message != "pi-env connection lost" {
		t.Fatalf("%q (lost %v)", err.Message, IsConnectionLost(err))
	}
	waitFor(t, 5*time.Second, "the transport to be closed", transport.closed.Load)
}

// TestCloseWaitsForATransportAnotherTeardownIsClosing: a session torn down on
// another goroutine (here its stream ended) has its transport counted as
// closing before teardown lets go of the connection, so a Close that comes in
// between waits for it as pi's close() awaits #closing, which #teardown fills
// synchronously.
func TestCloseWaitsForATransportAnotherTeardownIsClosing(t *testing.T) {
	connection, transport := helloConnection(t, nil)
	tornDown := make(chan struct{})
	closed := make(chan struct{})
	beforeTransportClose = func(*session) {
		close(tornDown)
		// Hold the transport's close until Close returned; a Close that
		// waits for it returns only after, so the hold ends on its own.
		select {
		case <-closed:
		case <-time.After(100 * time.Millisecond):
		}
	}
	t.Cleanup(func() { beforeTransportClose = nil })
	go transport.events.End(errors.New("the relay went away"))
	<-tornDown
	connection.Close()
	gone := transport.closed.Load()
	close(closed)
	if !gone {
		t.Fatal("Close returned before the transport another teardown was closing was gone")
	}
}
