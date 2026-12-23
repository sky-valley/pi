package env

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/sky-valley/pi/env/internal/frame"
	"github.com/sky-valley/pi/internal/jstext"
)

const (
	pingInterval = 5 * time.Second
	// silenceLimit: the daemon pings every five seconds; this much silence
	// after its hello means the connection is gone. Before hello, only
	// startTimeout applies: a daemon may take longer than this to start (a
	// VM booting without KVM, say).
	silenceLimit = 30 * time.Second
	// startTimeout is how long starting the daemon and its hello may take.
	startTimeout = 60 * time.Second
	// abortGrace is how long an aborted request waits for the daemon's answer
	// to its cancel before it settles as aborted on its own. A live daemon
	// answers within a round trip, with its own result (an exec's spill
	// file); a connection that died unnoticed (a rebooting host) would
	// otherwise hold the request until the keepalive gives up.
	abortGrace = time.Second
	// stopGrace is how long a closed connection's daemon has on Windows to
	// end what its commands started and exit before it is terminated.
	// Elsewhere killProcess sends SIGTERM, on which the daemon does the
	// same; Windows has no such signal.
	stopGrace = 2 * time.Second
)

// timing is how often a Connection pings, how much silence loses it, how
// long an aborted request waits for the daemon and how long the start may
// take; tests shorten them.
type timing struct {
	ping, silence, abortGrace, start time.Duration
}

// RemoteError is a failure reported by the daemon, with its Node-style code,
// or a failure of the connection itself (IsConnectionLost).
type RemoteError struct {
	Code    string
	Message string
	// Path is the path the daemon named, if any.
	Path string
	// Fields are all the fields of the daemon's error.
	Fields map[string]any
}

func (e *RemoteError) Error() string { return e.Message }

// newRemoteError reads the daemon's error fields as the RemoteError
// constructor does.
func newRemoteError(fields map[string]any) *RemoteError {
	e := &RemoteError{Code: "unknown", Message: "Remote operation failed", Fields: fields}
	if message, ok := fields["message"].(string); ok {
		e.Message = message
	}
	if code, ok := fields["code"].(string); ok {
		e.Code = code
	}
	if path, ok := fields["path"].(string); ok {
		e.Path = path
	}
	return e
}

// lost is a failed or ended connection: a request may succeed once it is
// started again.
func lost(message string) *RemoteError {
	return newRemoteError(map[string]any{"code": "unknown", "message": message, "lost": true})
}

func closedError() *RemoteError {
	return newRemoteError(map[string]any{"code": "unknown", "message": "Connection closed"})
}

func abortedError() *RemoteError {
	return newRemoteError(map[string]any{"code": "aborted", "message": "aborted"})
}

// IsConnectionLost reports whether err means the connection was lost, not
// that the daemon refused the request.
func IsConnectionLost(err error) bool {
	var remote *RemoteError
	return errors.As(err, &remote) && remote.Fields["lost"] == true
}

// RemoteInfo is what hello reports about the remote machine.
type RemoteInfo struct {
	Protocol int    `json:"protocol"`
	Version  string `json:"version"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Home     string `json:"home"`
	// DataHome is, on Windows, the folder the user's local data is in
	// (LOCALAPPDATA), as the daemon's environment says; "" on other systems
	// and from older daemons (RemoteUploadsDir then takes the default).
	DataHome string `json:"dataHome,omitempty"`
	Tmpdir   string `json:"tmpdir"`
	// Separator is "/", or "\" on Windows.
	Separator string `json:"separator"`
	// Cwd is the daemon's working directory, where Node's path.resolve would
	// fall back to process.cwd().
	Cwd string `json:"cwd"`
	// DriveCwds are Windows' per-drive working directories (C: → C:\work)
	// of the =C: variables.
	DriveCwds map[string]string `json:"driveCwds"`
	PID       int               `json:"pid"`
	// Features are operations added to protocol 1 that this daemon supports,
	// such as listFiles; nil from older daemons.
	Features []string `json:"features,omitempty"`
}

// hasFeature reports whether the daemon supports an operation added to
// protocol 1.
func (info RemoteInfo) hasFeature(name string) bool {
	for _, feature := range info.Features {
		if feature == name {
			return true
		}
	}
	return false
}

// NodePlatform gives the daemon's system and architecture in Node's names,
// which hello reports in Rust's spelling: windows is win32, macos is darwin,
// x86_64 is x64, aarch64 is arm64, so they compare with process.platform and
// process.arch. Other names are kept.
func NodePlatform(info RemoteInfo) (platform, arch string) {
	platform, arch = info.OS, info.Arch
	switch info.OS {
	case "windows":
		platform = "win32"
	case "macos":
		platform = "darwin"
	}
	switch info.Arch {
	case "x86_64":
		arch = "x64"
	case "aarch64":
		arch = "arm64"
	case "x86":
		arch = "ia32"
	}
	return platform, arch
}

// ConnectionOptions configure a Connection. Set one of Command, CommandFunc
// and Transport.
type ConnectionOptions struct {
	// Command starts the daemon, before its `serve --token <hex>`
	// arguments, e.g. ["ssh", "-T", "--", "host", "~/.local/share/pi/tools/pi-env"].
	Command []string
	// CommandFunc, when set, computes the command at each start instead
	// (detecting and deploying first, for example); its failure fails that
	// start, and the next request tries again. Its context ends when the
	// connection is closed: what it runs then stops, and it returns once
	// that is gone.
	CommandFunc func(ctx context.Context) ([]string, error)
	// Transport, when set, opens the byte stream to a daemon serving token
	// (a relayed channel, say) instead of starting a command; events may
	// begin before it returns. Its error fails that start, and the next
	// request tries again: a *RemoteError stands, any other error is a lost
	// spawn_error with its message. Its context ends when the connection is
	// closed, as for CommandFunc.
	Transport func(ctx context.Context, token string, events *TransportEvents) (Transport, error)
	// OnLog receives the daemon's and the transport's diagnostic output, in
	// order and one call at a time, on a goroutine of the connection's own;
	// it may use the connection.
	OnLog func(text string)
}

// Transport is a byte stream to one daemon, as its stdin and stdout are for
// `pi-env serve --token <token>`.
type Transport interface {
	// Write sends bytes to the daemon: frames, as on its stdin. Writes come
	// one at a time, in order; a write that blocks holds only those after it.
	Write(p []byte) (int, error)
	// Close ends the stream, as on stdin EOF: kept terminals detach, other
	// programs stop. It must end a Write in progress, and it may be
	// called from within a TransportEvents method. It returns once the stream
	// is gone (a daemon's process exited, say): Connection.Close waits for it.
	Close() error
}

// TransportEvents is what a transport tells its connection; nothing after
// End. Its methods may be called from any goroutine; Data calls
// must come one at a time, in the stream's order.
type TransportEvents struct {
	connection *Connection
	session    *session
}

// Data passes on bytes from the daemon as `pi-env serve` writes them to
// stdout: its sync line `PI-ENV <token>\n` (anything before it is logged as
// noise), then frames. Chunk boundaries carry no meaning; chunk is not kept
// after Data returns, by which time the frames it completed are dispatched.
func (e *TransportEvents) Data(chunk []byte) { e.connection.onData(e.session, chunk) }

// Log passes on diagnostic text (the daemon's stderr); the end of what
// arrives before the daemon's hello is part of a failed start's error.
func (e *TransportEvents) Log(text string) {
	s := e.session
	s.startMu.Lock()
	if !s.ready {
		s.stderr.add(text)
	}
	s.startMu.Unlock()
	e.connection.log(text)
}

// End reports that the stream ended. A *RemoteError is the error to fail
// with; any other reason's message is why the connection counts as lost (nil
// is "pi-env connection lost").
func (e *TransportEvents) End(reason error) {
	var err *RemoteError
	if !errors.As(reason, &err) {
		message := "pi-env connection lost"
		if reason != nil {
			message = reason.Error()
		}
		err = lost(message)
	}
	s := e.session
	s.startMu.Lock()
	ready := s.ready
	if !ready && s.failure == nil {
		s.failure = err
		close(s.failed)
	}
	s.startMu.Unlock()
	if ready {
		e.connection.teardown(s, err)
	}
}

// Reply is the daemon's result of a request.
type Reply struct {
	JSON    json.RawMessage
	Payload []byte
	// Session is the daemon session that answered; handles from it are only
	// valid while it lives.
	Session int
}

// RequestOptions are the optional parts of a request.
type RequestOptions struct {
	Payload []byte
	// OnEvent receives the request's progress events, such as exec output,
	// in order, on the goroutine that waits for the request.
	OnEvent func(json json.RawMessage, payload []byte)
	// OnStart receives the request's id and session, for Kill.
	OnStart func(id uint32, session int)
	// Session, when not zero, runs the request only in this daemon session,
	// for requests on handles it opened. After the connection was lost and
	// started again, such requests fail instead of reaching a daemon that
	// never opened the handle.
	Session int
}

// Connection is one connection to a pi-env daemon: started lazily on the
// first request and started again after it is lost. Requests in flight when
// it is lost fail with code unknown; for mutations their outcome is then
// unknown. A Connection is safe for concurrent use.
type Connection struct {
	options ConnectionOptions
	// life ends with Close, and with it any start in progress.
	life     context.Context
	stopLife context.CancelFunc

	timing timing
	// logs passes texts to OnLog: stdout and stderr are read on two
	// goroutines, which must not wait for it.
	logs serial[string]

	mu       sync.Mutex
	session  *session
	ready    *starting
	sessions int
	nextID   uint32
	closed   bool
	// closing has a channel for each transport being closed, closed once
	// its Close returned: the stream is gone.
	closing map[chan struct{}]struct{}
}

// NewConnection returns a connection that starts nothing until its first
// request.
func NewConnection(options ConnectionOptions) *Connection {
	life, stop := context.WithCancel(context.Background())
	c := &Connection{options: options, life: life, stopLife: stop, timing: timing{pingInterval, silenceLimit, abortGrace, startTimeout}, nextID: 1}
	c.logs.fn = options.OnLog
	return c
}

// starting is a start in progress, shared by the requests that wait for it.
type starting struct {
	done    chan struct{}
	info    RemoteInfo
	session *session
	err     error
}

// session is one running daemon.
type session struct {
	id    int
	token string
	// transport is set once, under Connection.mu, when it is open and
	// before any write is queued; teardown reads it under the lock, the
	// writes after it without.
	transport Transport
	// writes writes frames to the transport in order, on a goroutine of its
	// own: like upstream's writes to the child's stdin, they queue and never
	// block the writer, so a daemon that stopped reading cannot hold a
	// request, its cancel or a ping.
	writes serial[frame.Frame]
	// pending and live are guarded by Connection.mu.
	pending  map[uint32]*call
	live     bool
	lastSeen atomic.Int64
	stop     chan struct{}

	// inputMu guards input and synced, and makes Data calls one at a time.
	inputMu sync.Mutex
	// input is what was received and not yet parsed.
	input  []byte
	synced bool

	// startMu guards ready, stderr and failure.
	startMu sync.Mutex
	ready   bool
	// readied is closed once ready is set.
	readied chan struct{}
	// stderr is the end of what the transport logged until the session was
	// ready, for an error if it does not get there.
	stderr stderrTail
	// failure is what the transport ended with before the session was ready
	// (upstream's failed); failed is closed once it is set.
	failure error
	failed  chan struct{}
}

// Info connects if needed and returns what the daemon reported about its
// machine. Ending ctx stops waiting for the start (code aborted), not the
// start itself.
func (c *Connection) Info(ctx context.Context) (RemoteInfo, error) {
	st, err := c.connect(ctx)
	if err != nil {
		return RemoteInfo{}, err
	}
	return st.info, nil
}

// Session connects if needed and returns the live session's id.
func (c *Connection) Session(ctx context.Context) (int, error) {
	st, err := c.connect(ctx)
	if err != nil {
		return 0, err
	}
	return st.session.id, nil
}

// Request sends a request for op with fields (a JSON object; nil is {}) and
// waits for its result, starting the daemon first if needed. Ending ctx
// while the connection starts fails it at once with code aborted (the start
// goes on for other requests); after the request was sent, it sends cancel,
// and the request settles with the daemon's result or error, or with code
// aborted if the daemon does not answer within a second.
func (c *Connection) Request(ctx context.Context, op string, fields any, options *RequestOptions) (Reply, error) {
	call, err := c.begin(ctx, op, fields, options)
	if err != nil {
		return Reply{}, err
	}
	return call.wait(ctx)
}

// begin connects if needed and sends the request; the returned call waits for
// its result. Requests are written in the order begin is called.
func (c *Connection) begin(ctx context.Context, op string, fields any, options *RequestOptions) (*call, error) {
	if options == nil {
		options = &RequestOptions{}
	}
	body, err := requestJSON(op, fields)
	if err != nil {
		return nil, err
	}
	var s *session
	if options.Session != 0 {
		c.mu.Lock()
		current := c.session
		live := current != nil && current.live
		c.mu.Unlock()
		if current == nil || current.id != options.Session || !live {
			return nil, lost("pi-env connection lost")
		}
		s = current
	} else {
		st, err := c.connect(ctx)
		if err != nil {
			return nil, err
		}
		s = st.session
	}
	return c.send(s, body, options)
}

// requestJSON is {...fields, op}: the fields as JSON with op last.
func requestJSON(op string, fields any) ([]byte, error) {
	var object []byte
	if fields != nil {
		var buf bytes.Buffer
		encoder := json.NewEncoder(&buf)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(fields); err != nil {
			return nil, fmt.Errorf("encoding the %s request: %w", op, err)
		}
		object = bytes.TrimSpace(buf.Bytes())
		if len(object) < 2 || object[0] != '{' {
			return nil, fmt.Errorf("the fields of a %s request must be a JSON object, not %s", op, object)
		}
	}
	opJSON, _ := json.Marshal(op)
	if len(object) <= 2 || string(bytes.TrimSpace(object[1:len(object)-1])) == "" {
		return append(append([]byte(`{"op":`), opJSON...), '}'), nil
	}
	out := append([]byte(nil), object[:len(object)-1]...)
	out = append(out, `,"op":`...)
	out = append(append(out, opJSON...), '}')
	return out, nil
}

// Close stops the daemon. Kept terminals detach; CloseTerminal ends them.
// It returns once a start in progress stopped (the context of CommandFunc
// and Transport ends) and every transport is gone, as far as its Close
// tells.
func (c *Connection) Close() {
	c.mu.Lock()
	c.closed = true
	s, st := c.session, c.ready
	c.mu.Unlock()
	c.stopLife()
	if s != nil {
		c.teardown(s, closedError())
	}
	if st != nil {
		<-st.done
	}
	// No transport opens once the start ended: the rest are being closed.
	c.mu.Lock()
	closing := make([]chan struct{}, 0, len(c.closing))
	for gone := range c.closing {
		closing = append(closing, gone)
	}
	c.mu.Unlock()
	for _, gone := range closing {
		<-gone
	}
}

// closeTransport closes transport without waiting for it, keeping its end
// for Close until it is gone.
func (c *Connection) closeTransport(transport Transport) {
	c.mu.Lock()
	gone := c.closingLocked()
	c.mu.Unlock()
	go c.closeAs(transport, gone)
}

// closingLocked counts one more transport as closing for Close and returns
// the channel closeAs closes once it is gone. c.mu is held: a caller that
// lets go of the session under the same lock leaves no window in which Close
// sees neither the session nor its closing transport.
func (c *Connection) closingLocked() chan struct{} {
	gone := make(chan struct{})
	if c.closing == nil {
		c.closing = map[chan struct{}]struct{}{}
	}
	c.closing[gone] = struct{}{}
	return gone
}

// closeAs closes transport, then marks gone, which closingLocked returned.
func (c *Connection) closeAs(transport Transport, gone chan struct{}) {
	_ = transport.Close()
	c.mu.Lock()
	delete(c.closing, gone)
	c.mu.Unlock()
	close(gone)
}

// Kill kills one exec without aborting it.
func (c *Connection) Kill(id uint32, session int) {
	c.mu.Lock()
	current := c.session
	live := current != nil && current.id == session && current.live
	c.mu.Unlock()
	if live {
		c.write(current, frame.Frame{Kind: frame.Cancel, ID: id, JSON: []byte(`{"mode":"kill"}`)})
	}
}

// connect connects if needed and returns the live start. Ending ctx fails the
// wait with code aborted at once, already ended before it, and leaves the
// start going on for others (upstream's untilAborted).
func (c *Connection) connect(ctx context.Context) (*starting, error) {
	c.mu.Lock()
	closed := c.closed
	st := c.ready
	if !closed && st == nil {
		st = &starting{done: make(chan struct{})}
		c.ready = st
		go c.start(st)
	}
	c.mu.Unlock()
	// As upstream's untilAborted(this.#connect(), signal): the start begins
	// first, then an ended ctx fails the wait.
	if ctx.Err() != nil {
		return nil, abortedError()
	}
	if closed {
		return nil, closedError()
	}
	// A daemon already started answers; select alone would pick between the
	// two at random.
	select {
	case <-st.done:
		return st.result()
	default:
	}
	select {
	case <-st.done:
		return st.result()
	case <-ctx.Done():
		return nil, abortedError()
	}
}

func (st *starting) result() (*starting, error) {
	if st.err != nil {
		return nil, st.err
	}
	return st, nil
}

// start starts a daemon; a failed start is not remembered, so the next
// request tries again.
func (c *Connection) start(st *starting) {
	info, s, err := c.startSession()
	c.mu.Lock()
	if err != nil && c.ready == st {
		c.ready = nil
	}
	st.info, st.session, st.err = info, s, err
	c.mu.Unlock()
	close(st.done)
}

func (c *Connection) startSession() (RemoteInfo, *session, error) {
	tokenBytes := make([]byte, 16)
	_, _ = rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)
	c.mu.Lock()
	c.sessions++
	s := &session{
		id:      c.sessions,
		token:   token,
		pending: map[uint32]*call{},
		live:    true,
		stop:    make(chan struct{}),
		readied: make(chan struct{}),
		failed:  make(chan struct{}),
	}
	c.mu.Unlock()
	s.writes.fn = func(f frame.Frame) { c.writeNow(s, f) }
	s.lastSeen.Store(time.Now().UnixNano())

	transport, err := c.open(token, &TransportEvents{connection: c, session: s}, s.readied)
	if err != nil {
		if c.isClosed() {
			return RemoteInfo{}, nil, closedError()
		}
		// A transport's own errors stand; anything else failing the start is
		// a spawn error the next request retries.
		var remote *RemoteError
		if errors.As(err, &remote) && (c.options.Transport != nil || remote.Code == "spawn_error") {
			return RemoteInfo{}, nil, remote
		}
		return RemoteInfo{}, nil, newRemoteError(map[string]any{"code": "spawn_error", "message": err.Error(), "lost": true})
	}
	c.mu.Lock()
	s.transport = transport
	closed, live := c.closed, s.live
	if !closed {
		c.session = s
	}
	c.mu.Unlock()
	if closed {
		c.closeTransport(transport)
		return RemoteInfo{}, nil, closedError()
	}
	if !live {
		// Torn down by what it sent while it opened (a corrupt frame).
		c.closeTransport(transport)
	}
	go c.ping(s)

	hello, err := c.send(s, []byte(`{"protocol":1,"op":"hello"}`), &RequestOptions{})
	var reply Reply
	if err == nil {
		if beforeHello != nil {
			beforeHello(s)
		}
		reply, err = c.awaitHello(s, hello)
	}
	if err == nil {
		var info RemoteInfo
		var protocol struct {
			Protocol json.RawMessage `json:"protocol"`
		}
		_ = json.Unmarshal(reply.JSON, &protocol)
		if n, ok := jsNumber(protocol.Protocol); !ok || n != 1 {
			err = lost("Unsupported protocol " + jsString(protocol.Protocol))
		} else if decodeErr := json.Unmarshal(reply.JSON, &info); decodeErr != nil {
			err = lost("Unexpected hello from pi-env: " + decodeErr.Error())
		} else {
			if beforeReady != nil {
				beforeReady(s)
			}
			s.startMu.Lock()
			s.ready, s.stderr = true, nil
			close(s.readied)
			ended := s.failure != nil
			s.startMu.Unlock()
			// The stream may have ended between the hello's answer and the
			// lines above, when End still read ready false and only failed
			// the start, which had its answer already (pi has no such
			// window: the continuation that sets ready runs before the next
			// event). The ready session fails here instead of waiting for
			// the silence limit.
			if ended {
				c.teardown(s, lost("pi-env connection lost"))
			}
			return info, s, nil
		}
	}
	err = s.startFailure(err)
	c.teardown(s, err)
	return RemoteInfo{}, nil, err
}

// open opens the start's transport: Transport's, or the command's.
func (c *Connection) open(token string, events *TransportEvents, ready <-chan struct{}) (Transport, error) {
	if c.options.Transport != nil {
		return c.options.Transport(c.life, token, events)
	}
	command := c.options.Command
	if c.options.CommandFunc != nil {
		computed, err := c.options.CommandFunc(c.life)
		if err != nil {
			return nil, err
		}
		command = computed
	}
	if c.isClosed() {
		return nil, closedError()
	}
	return startCommand(command, token, events, ready)
}

// beforeReady is a test hook run just before a started session is marked
// ready; nil outside tests.
var beforeReady func(*session)

// beforeTransportClose is a test hook run in teardown between letting go of
// the connection and closing the session's transport; nil outside tests.
var beforeTransportClose func(*session)

// beforeHello is a test hook run just before the start waits for the hello's
// answer; nil outside tests.
var beforeHello func(*session)

// isReady reports whether the session's daemon answered its hello.
func (s *session) isReady() bool {
	select {
	case <-s.readied:
		return true
	default:
		return false
	}
}

// startFailure is the error a failed start ends with: a RemoteError gets the
// end of the daemon's stderr (withStderr), keeping its other fields.
func (s *session) startFailure(err error) error {
	remote, ok := err.(*RemoteError)
	if !ok {
		return err
	}
	s.startMu.Lock()
	tail := s.stderr.String()
	s.startMu.Unlock()
	fields := maps.Clone(remote.Fields)
	if fields == nil {
		fields = map[string]any{}
	}
	fields["message"] = withStderr(remote.Message, tail)
	return newRemoteError(fields)
}

// awaitHello waits for the hello's answer, the transport's end before it,
// or the start timeout. An answer that came before the end wins, as
// upstream's race settles with what came first.
func (c *Connection) awaitHello(s *session, hello *call) (Reply, error) {
	timer := time.NewTimer(c.timing.start)
	defer timer.Stop()
	for {
		select {
		case <-hello.signal:
			if reply, err, ok := hello.deliver(); ok {
				return reply, err
			}
		case <-s.failed:
			if reply, err, ok := hello.deliver(); ok {
				return reply, err
			}
			s.startMu.Lock()
			defer s.startMu.Unlock()
			return Reply{}, s.failure
		case <-timer.C:
			// The message names the production limit, which tests shorten.
			return Reply{}, lost(fmt.Sprintf("pi-env did not answer within %d s", startTimeout/time.Second))
		}
	}
}

// spawnError is Node's message for a program that could not be started.
func spawnError(err error, program string) *RemoteError {
	message := err.Error()
	switch {
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		message = "spawn " + program + " ENOENT"
	case errors.Is(err, fs.ErrPermission):
		message = "spawn " + program + " EACCES"
	}
	return newRemoteError(map[string]any{"code": "spawn_error", "message": message, "lost": true})
}

// commandTransport is the default transport: a command with
// `serve --token <token>`, over its stdin and stdout.
type commandTransport struct {
	process *os.Process
	stdin   io.WriteCloser
	// exited is closed once the process has exited, after exitCode is set:
	// node's exit event.
	exited   chan struct{}
	exitCode string
	// stopped is closed by Close.
	stopped chan struct{}
	stop    sync.Once
}

// startCommand starts command with `serve --token <token>`. Before the
// daemon is ready (ready is closed), its end waits for the pipes to close,
// so the error carries all of its stderr; after, the daemon's exit ends it at
// once, even while a process it started keeps a pipe open.
func startCommand(command []string, token string, events *TransportEvents, ready <-chan struct{}) (*commandTransport, error) {
	if len(command) == 0 {
		return nil, newRemoteError(map[string]any{"code": "spawn_error", "message": "No daemon command"})
	}
	if err := verifyLocalDaemon(command[0]); err != nil {
		return nil, newRemoteError(map[string]any{"code": "spawn_error", "message": err.Error(), "lost": true})
	}
	cmd := exec.Command(command[0], append(append([]string(nil), command[1:]...), "serve", "--token", token)...)
	// A daemon started by a process without a console (Pi's detached worker)
	// would get a console of its own, which Windows shows as a new window.
	hideConsoleWindow(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, spawnError(err, command[0])
	}
	// The parent's ends of stdout and stderr are its own: Wait returns when
	// the process exits, even if a child of it still holds them, as Node's
	// exit event does; their readers end when the last holder closes them.
	stdoutRead, stdoutWrite, err := os.Pipe()
	if err != nil {
		return nil, spawnError(err, command[0])
	}
	stderrRead, stderrWrite, err := os.Pipe()
	if err != nil {
		stdoutRead.Close()
		stdoutWrite.Close()
		return nil, spawnError(err, command[0])
	}
	cmd.Stdout, cmd.Stderr = stdoutWrite, stderrWrite
	err = cmd.Start()
	stdoutWrite.Close()
	stderrWrite.Close()
	if err != nil {
		stdoutRead.Close()
		stderrRead.Close()
		return nil, spawnError(err, command[0])
	}
	t := &commandTransport{process: cmd.Process, stdin: stdin, exited: make(chan struct{}), stopped: make(chan struct{})}
	isReady := func() bool {
		select {
		case <-ready:
			return true
		default:
			return false
		}
	}

	// Node's exit and close events: the process has exited (Wait returns),
	// and it has exited and both its stdout and stderr reached their end
	// (the readers return).
	var streams sync.WaitGroup
	streams.Add(2)
	go func() {
		defer streams.Done()
		defer stdoutRead.Close()
		buf := make([]byte, 64*1024)
		for {
			n, err := stdoutRead.Read(buf)
			if n > 0 {
				events.Data(buf[:n])
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		defer streams.Done()
		defer stderrRead.Close()
		// Decoded as a stream: a character split between reads comes whole.
		var decoder stderrDecoder
		buf := make([]byte, 64*1024)
		for {
			n, err := stderrRead.Read(buf)
			if text := decoder.decode(buf[:n]); text != "" {
				events.Log(text)
			}
			if err != nil {
				if text := decoder.end(); text != "" {
					events.Log(text)
				}
				return
			}
		}
	}()
	go func() {
		state, _ := cmd.Process.Wait()
		t.exitCode = "null"
		if state != nil && state.ExitCode() >= 0 {
			t.exitCode = strconv.Itoa(state.ExitCode())
		}
		close(t.exited)
		// Upstream ends here only if the daemon is ready already. The start
		// may set ready just after this exit (pi has no such window: the
		// continuation that sets ready runs before Node's exit event), so a
		// daemon that exited unready ends the stream once it is ready too,
		// rather than leaving a ready session with a dead daemon until close.
		select {
		case <-ready:
			events.End(errors.New("pi-env connection lost"))
		case <-t.stopped:
		}
	}()
	go func() {
		<-t.exited
		streams.Wait()
		if isReady() {
			events.End(errors.New("pi-env connection lost"))
		} else {
			events.End(errors.New("pi-env exited with code " + t.exitCode + " before it was ready"))
		}
	}()
	return t, nil
}

func (t *commandTransport) Write(p []byte) (int, error) { return t.stdin.Write(p) }

// Close closes stdin and kills the process, as Node's child.kill(), and
// returns once it exited. On Windows the kill waits stopGrace for the daemon
// to exit on its own first.
func (t *commandTransport) Close() error {
	var kill *time.Timer
	t.stop.Do(func() {
		close(t.stopped)
		// The end of its input stops the daemon as SIGTERM does.
		_ = t.stdin.Close()
		if runtime.GOOS == "windows" {
			kill = time.AfterFunc(stopGrace, func() { killProcess(t.process) })
		} else {
			killProcess(t.process)
		}
	})
	<-t.exited
	if kill != nil {
		kill.Stop()
	}
	return nil
}

func (c *Connection) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// send registers a request in s and writes it.
func (c *Connection) send(s *session, body []byte, options *RequestOptions) (*call, error) {
	c.mu.Lock()
	if !s.live {
		c.mu.Unlock()
		return nil, lost("pi-env connection lost")
	}
	id := c.nextID
	c.nextID++
	call := &call{connection: c, session: s, id: id, signal: make(chan struct{}, 1), onEvent: options.OnEvent}
	s.pending[id] = call
	c.mu.Unlock()
	if options.OnStart != nil {
		options.OnStart(id, s.id)
	}
	// The write is queued: like upstream's frame(), it must not share the
	// caller's buffer, which the caller may reuse once this returns.
	c.write(s, frame.Frame{Kind: frame.Request, ID: id, JSON: body, Payload: bytes.Clone(options.Payload)})
	return call, nil
}

// write queues f for the daemon, after the frames written before it, and
// returns at once.
func (c *Connection) write(s *session, f frame.Frame) {
	c.mu.Lock()
	live := s.live
	c.mu.Unlock()
	if live {
		s.writes.push(f)
	}
}

// writeNow writes f to the transport. A write to a daemon that exited
// fails; its requests fail with the exit. A frame above the protocol's limit loses
// the connection, as upstream's daemon refuses it and exits.
func (c *Connection) writeNow(s *session, f frame.Frame) {
	c.mu.Lock()
	live := s.live
	c.mu.Unlock()
	if !live {
		return
	}
	w := bufio.NewWriterSize(s.transport, 13+len(f.JSON)+min(len(f.Payload), 64*1024))
	err := frame.Write(w, f)
	if err == nil {
		_ = w.Flush()
	}
	if errors.Is(err, frame.ErrTooLarge) {
		c.teardown(s, lost("pi-env connection lost"))
	}
}

// ping pings the daemon and, once the session is ready, loses the
// connection after the silence limit without input from it; before that only
// the start timeout bounds the wait for the hello. A ping queues behind a write in progress, as in
// upstream's stdin buffer, and the silence check does not wait for it, so a
// daemon that stopped reading cannot hold a blocked write forever: the
// teardown closes the transport, which ends that write.
func (c *Connection) ping(s *session) {
	ticker := time.NewTicker(c.timing.ping)
	defer ticker.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			c.write(s, frame.Frame{Kind: frame.Ping, JSON: []byte("{}")})
			if s.isReady() && time.Since(time.Unix(0, s.lastSeen.Load())) > c.timing.silence {
				c.teardown(s, lost("pi-env connection timed out"))
				return
			}
		}
	}
}

func (c *Connection) teardown(s *session, err error) {
	c.mu.Lock()
	if !s.live {
		c.mu.Unlock()
		return
	}
	s.live = false
	close(s.stop)
	if c.session == s {
		c.session = nil
		c.ready = nil
	}
	pending := s.pending
	s.pending = map[uint32]*call{}
	transport := s.transport
	// The transport counts as closing before the lock is let go, as pi's
	// #teardown adds to #closing synchronously: a Close on another goroutine
	// that no longer finds the session waits for it.
	var gone chan struct{}
	if transport != nil {
		gone = c.closingLocked()
	}
	c.mu.Unlock()
	// Closing the transport ends a write in progress; the frames still
	// queued are not written.
	s.writes.clear()
	if beforeTransportClose != nil {
		beforeTransportClose(s)
	}
	if transport != nil {
		go c.closeAs(transport, gone)
	}
	for _, call := range pending {
		call.finish(Reply{}, err)
	}
}

// killProcess is Node's child.kill(): SIGTERM, or termination on Windows.
func killProcess(p *os.Process) {
	if runtime.GOOS == "windows" {
		_ = p.Kill()
		return
	}
	_ = p.Signal(syscall.SIGTERM)
}

// log passes text to OnLog.
func (c *Connection) log(text string) {
	if c.options.OnLog != nil {
		c.logs.push(text)
	}
}

// onData takes bytes from the transport: everything before the sync line is
// noise, then frames, each dispatched before onData returns.
func (c *Connection) onData(s *session, chunk []byte) {
	s.inputMu.Lock()
	err := c.parse(s, chunk)
	s.inputMu.Unlock()
	if err != nil {
		c.teardown(s, err)
	}
}

// parse adds chunk to the input and dispatches the frames it completes; an
// error loses the session.
func (c *Connection) parse(s *session, chunk []byte) error {
	if !c.isLive(s) {
		return nil
	}
	s.lastSeen.Store(time.Now().UnixNano())
	s.input = append(s.input, chunk...)
	if !s.synced {
		// Shell startup files may print before the daemon runs; skip
		// everything before its sync line.
		marker := []byte("PI-ENV " + s.token + "\n")
		index := bytes.Index(s.input, marker)
		if index == -1 {
			if len(s.input) > 1024*1024 {
				s.input = append([]byte(nil), s.input[len(s.input)-len(marker):]...)
			}
			return nil
		}
		if noise := jstext.Trim(jstext.DecodeUTF8(s.input[:index])); noise != "" {
			c.log(noise)
		}
		s.input = s.input[index+len(marker):]
		s.synced = true
	}
	for len(s.input) >= 4 && c.isLive(s) {
		length := binary.BigEndian.Uint32(s.input)
		if length < 9 || length > frame.MaxFrame {
			return lost("Corrupt frame from pi-env")
		}
		if uint64(len(s.input)) < 4+uint64(length) {
			break
		}
		f, err := frame.Read(bytes.NewReader(s.input[:4+length]))
		s.input = s.input[4+length:]
		if err != nil {
			return lost("Corrupt frame from pi-env")
		}
		object := f.JSON
		if object == nil {
			object = []byte("{}")
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(object, &fields) != nil || fields == nil {
			return lost("Corrupt frame from pi-env")
		}
		// frame.Read reads into a body of its own, not a view of the input.
		c.dispatch(s, f.Kind, f.ID, object, f.Payload)
	}
	if len(s.input) == 0 {
		s.input = nil
	}
	return nil
}

func (c *Connection) isLive(s *session) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return s.live
}

func (c *Connection) dispatch(s *session, kind byte, id uint32, object json.RawMessage, payload []byte) {
	c.mu.Lock()
	if !s.live {
		c.mu.Unlock()
		return
	}
	call := s.pending[id]
	switch kind {
	case frame.Event:
		c.mu.Unlock()
		if call != nil && call.onEvent != nil {
			call.push(item{event: true, json: object, payload: payload})
		}
		return
	case frame.Result, frame.Error:
	default:
		c.mu.Unlock()
		return
	}
	if call == nil {
		c.mu.Unlock()
		return
	}
	delete(s.pending, id)
	c.mu.Unlock()
	if kind == frame.Result {
		call.finish(Reply{JSON: object, Payload: payload, Session: s.id}, nil)
		return
	}
	var fields map[string]any
	_ = json.Unmarshal(object, &fields)
	call.finish(Reply{}, newRemoteError(fields))
}

// call is a request in flight: its events and result queue up until the
// goroutine that waits for it takes them, so callbacks never run on the
// connection's reader.
type call struct {
	connection *Connection
	session    *session
	id         uint32
	onEvent    func(json.RawMessage, []byte)

	mu     sync.Mutex
	items  []item
	signal chan struct{}
}

type item struct {
	event   bool
	json    json.RawMessage
	payload []byte
	reply   Reply
	err     error
}

func (c *call) push(it item) {
	c.mu.Lock()
	c.items = append(c.items, it)
	c.mu.Unlock()
	select {
	case c.signal <- struct{}{}:
	default:
	}
}

func (c *call) finish(reply Reply, err error) { c.push(item{reply: reply, err: err}) }

// wait delivers the call's events to onEvent and returns its result. Ending
// ctx sends cancel once and waits for the daemon's answer for the abort
// grace; unanswered by then, the call settles with code aborted and a late
// answer is dropped.
func (c *call) wait(ctx context.Context) (Reply, error) {
	done := ctx.Done()
	var grace *time.Timer
	var graceEnded <-chan time.Time
	defer func() {
		if grace != nil {
			grace.Stop()
		}
	}()
	abort := func() {
		c.cancel()
		done = nil
		grace = time.NewTimer(c.connection.timing.abortGrace)
		graceEnded = grace.C
	}
	if ctx.Err() != nil {
		abort()
	}
	for {
		if reply, err, ok := c.deliver(); ok {
			return reply, err
		}
		select {
		case <-c.signal:
		case <-done:
			abort()
		case <-graceEnded:
			graceEnded = nil
			if c.drop() {
				// Events that came before the grace ended still reach onEvent.
				c.deliver()
				return Reply{}, abortedError()
			}
			// The answer came meanwhile; the next delivery has it.
		}
	}
}

// deliver passes the queued events to onEvent and returns the result, if it
// came.
func (c *call) deliver() (Reply, error, bool) {
	c.mu.Lock()
	items := c.items
	c.items = nil
	c.mu.Unlock()
	for _, it := range items {
		if !it.event {
			return it.reply, it.err, true
		}
		if c.onEvent != nil {
			c.onEvent(it.json, it.payload)
		}
	}
	return Reply{}, nil, false
}

// drop removes the call from its session's pending requests, unless it was
// answered or failed already.
func (c *call) drop() bool {
	c.connection.mu.Lock()
	defer c.connection.mu.Unlock()
	if c.session.pending[c.id] != c {
		return false
	}
	delete(c.session.pending, c.id)
	return true
}

func (c *call) cancel() {
	c.connection.write(c.session, frame.Frame{Kind: frame.Cancel, ID: c.id, JSON: []byte("{}")})
}

// jsNumber reads a JSON number.
func jsNumber(raw json.RawMessage) (float64, bool) {
	var n float64
	if json.Unmarshal(raw, &n) != nil {
		return 0, false
	}
	return n, true
}

// jsString is String(value) of a JSON value in a template literal.
func jsString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "undefined"
	}
	value, err := jstext.Parse(raw)
	if err != nil {
		return string(raw)
	}
	if s, ok := jstext.ToString(value); ok {
		return s
	}
	return string(raw)
}
