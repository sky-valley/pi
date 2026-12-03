package env

import (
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
func pipeTransport(t *testing.T, mu *sync.Mutex, opened *[]*pipeEnd) func(context.Context, string, *TransportEvents) (Transport, error) {
	return func(_ context.Context, token string, events *TransportEvents) (Transport, error) {
		cmd := exec.Command(testDaemon, "serve", "--token", token)
		stdin, err := cmd.StdinPipe()
		mustDo(t, err)
		stdout, err := cmd.StdoutPipe()
		mustDo(t, err)
		stderr, err := cmd.StderrPipe()
		mustDo(t, err)
		mustDo(t, cmd.Start())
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
	connection := NewConnection(ConnectionOptions{Transport: pipeTransport(t, &mu, &opened), OnLog: logged.add})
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
	connection := NewConnection(ConnectionOptions{Transport: pipeTransport(t, &mu, &opened)})
	t.Cleanup(connection.Close)
	first, err := connection.Session(background())
	mustDo(t, err)
	pending := make(chan error, 1)
	go func() {
		_, err := connection.Request(background(), "exec", map[string]any{"command": "sleep 5", "cwd": "/"}, nil)
		pending <- err
	}()
	time.Sleep(100 * time.Millisecond)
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
	connection.Close()
	close(release)
	err := <-started
	if err == nil || err.Error() != "Connection closed" || IsConnectionLost(err) {
		t.Fatalf("%v, want Connection closed", err)
	}
	waitFor(t, 5*time.Second, "the transport to be closed", transport.closed.Load)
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
