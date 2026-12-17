package env

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
)

// terminalWriteChunk: input larger than this goes to the daemon in several
// writes; frames are at most 16 MiB.
const terminalWriteChunk = 1024 * 1024

// TerminalKeep keeps a terminal's program running on the machine when the
// connection ends, for a later AttachTerminal.
type TerminalKeep struct {
	// Scope is who sees the terminal: ListTerminals, AttachTerminal and
	// CloseTerminal of the same scope.
	Scope string
	// Tag is any JSON value, reported by ListTerminals; nil sends none.
	Tag any
}

// TerminalOptions configure OpenTerminal.
type TerminalOptions struct {
	// Cwd is the working directory of the program; it must exist.
	Cwd string
	// Argv is the program and its arguments; nil is the user's shell, on
	// Unix SHELL (in Env or the daemon's environment) as a login shell; on
	// Windows OpenSSH's DefaultShell, else PowerShell 7 on PATH, Windows
	// PowerShell, then ComSpec (upstream's daemon: the Go daemon runs no
	// terminals on Windows yet).
	Argv []string
	// Env is added to the daemon's environment, or is the whole environment
	// with InheritEnv false. Set TERM here.
	Env map[string]string
	// InheritEnv nil is the daemon's default (true).
	InheritEnv *bool
	Cols       int
	Rows       int
	// Keep keeps the program running when the connection ends (daemons with
	// feature keptPty); the terminal's Kept is its id.
	Keep *TerminalKeep
	// OnData receives the terminal's raw output, in order, from one
	// goroutine, with the offset of its first byte in the terminal's output
	// since the start.
	OnData func(data []byte, offset int64)
}

// TerminalAttached is where an attachment to a kept terminal starts.
type TerminalAttached struct {
	// From is the offset of the first byte it delivers: the requested one, or
	// the oldest kept if that is later.
	From int64
	// Skipped counts the bytes after the requested offset that are no longer
	// kept.
	Skipped int64
	// End is the output's end when it attached: output before this offset is
	// replay, from this offset on it is live.
	End  int64
	Cols int
	Rows int
}

// AttachTerminalOptions configure AttachTerminal.
type AttachTerminalOptions struct {
	Scope string
	// ID is the kept terminal's id (RemoteTerminal.Kept, KeptTerminal.ID).
	ID string
	// From delivers output from this offset on (0: all that is kept).
	From int64
	// OnData receives the output from From on, as for OpenTerminal.
	OnData func(data []byte, offset int64)
}

// KeptTerminal is a kept terminal as ListTerminals reports it.
type KeptTerminal struct {
	ID  string `json:"id"`
	PID int    `json:"pid"`
	// Tag is the tag it was opened with, as JSON; null without one.
	Tag  json.RawMessage `json:"tag"`
	Cols int             `json:"cols"`
	Rows int             `json:"rows"`
	// StartedAt is when it started, in milliseconds since the epoch.
	StartedAt int64 `json:"startedAt"`
	// End is the offset after its last output byte.
	End int64 `json:"end"`
	// ExitCode is the program's exit code; nil while it runs.
	ExitCode *int `json:"exitCode"`
}

// ForegroundKind is what is in front of a terminal (TerminalForeground).
type ForegroundKind string

const (
	// ForegroundProgram is the terminal's program itself: a shell at its
	// prompt.
	ForegroundProgram ForegroundKind = "program"
	// ForegroundJob is a job the program started, such as an editor.
	ForegroundJob ForegroundKind = "job"
	// ForegroundUnknown is where the system can't tell (Windows, which has
	// no process groups): a job may be running there.
	ForegroundUnknown ForegroundKind = "unknown"
)

// TerminalForeground is what is in front of a terminal: its program itself,
// a job the program started, or unknown.
type TerminalForeground struct {
	Kind ForegroundKind
	// PID is a job's process group id; 0 for other kinds.
	PID int
	// Name is a job's leader's name if the system tells; "" otherwise.
	Name string
}

// RemoteTerminal is a program running in a pseudo-terminal of a pi-env
// daemon. An unkept terminal ends when the program exits, Close kills it, or
// the connection is lost (the daemon then kills it). A kept terminal's
// program keeps running when the attachment ends (Detach, a lost
// connection); Close kills it.
type RemoteTerminal struct {
	// PID is the program's process id.
	PID int
	// Kept is a kept terminal's id; "" for an unkept one.
	Kept string
	// Attached is where an attachment of AttachTerminal started; nil for
	// OpenTerminal's.
	Attached *TerminalAttached

	connection *Connection
	id         uint32
	session    int
	abort      context.CancelFunc
	// scope is a kept terminal's scope.
	scope string

	exited   chan struct{}
	exitCode int
	exitErr  error
}

// Wait waits for the program to end and its output to be delivered, and
// returns its exit code. It fails with the daemon's error: code aborted after
// Detach (and after Close of an unkept terminal), ECONNRESET when a kept
// terminal's holder died before its program.
func (t *RemoteTerminal) Wait() (int, error) {
	<-t.exited
	return t.exitCode, t.exitErr
}

// Done is closed once the terminal has ended.
func (t *RemoteTerminal) Done() <-chan struct{} { return t.exited }

// Write sends input; once the terminal has ended, input is dropped. Input
// keeps its order across calls.
func (t *RemoteTerminal) Write(data []byte) {
	for offset := 0; offset < len(data); offset += terminalWriteChunk {
		t.request("ptyWrite", object{}, data[offset:min(offset+terminalWriteChunk, len(data))])
	}
}

// Resize changes the size; the program receives SIGWINCH (on Windows, a
// console buffer size event).
func (t *RemoteTerminal) Resize(cols, rows int) {
	t.request("ptyResize", object{}.with("cols", cols).with("rows", rows), nil)
}

// Close kills the program and everything in its session. A kept terminal is
// closed for good (CloseTerminal): Wait then returns the killed program's
// exit code once its output was delivered. Close does not wait for
// confirmation; for teardown, call CloseTerminal before closing the
// connection.
func (t *RemoteTerminal) Close() {
	if t.Kept == "" {
		t.abort()
		return
	}
	go func() { _ = CloseTerminal(context.Background(), t.connection, t.scope, t.Kept) }()
}

// Detach ends this attachment; a kept terminal's program keeps running. An
// unkept terminal is killed, as by Close.
func (t *RemoteTerminal) Detach() { t.abort() }

// Foreground is what is in the terminal's foreground: the program itself, a
// job it started (what a shell runs, such as an editor), or unknown
// (Windows). It fails once the terminal has ended.
func (t *RemoteTerminal) Foreground(ctx context.Context) (TerminalForeground, error) {
	reply, err := t.connection.Request(ctx, "ptyForeground", object{}.with("target", t.id), &RequestOptions{Session: t.session})
	if err != nil {
		return TerminalForeground{}, err
	}
	// Wire input, as docs/protocol.md has it.
	var front struct {
		Kind ForegroundKind `json:"kind"`
		PID  int            `json:"pid"`
		Name *string        `json:"name"`
	}
	if err := json.Unmarshal(reply.JSON, &front); err != nil {
		return TerminalForeground{}, err
	}
	if front.Kind != ForegroundJob {
		return TerminalForeground{Kind: front.Kind}, nil
	}
	foreground := TerminalForeground{Kind: ForegroundJob, PID: front.PID}
	if front.Name != nil {
		foreground.Name = *front.Name
	}
	return foreground, nil
}

// request sends a request about the terminal without waiting for it: a
// terminal that ended or a lost connection is what Wait reports.
func (t *RemoteTerminal) request(op string, fields object, payload []byte) {
	_, _ = t.connection.begin(context.Background(), op, fields.with("target", t.id), &RequestOptions{Session: t.session, Payload: payload})
}

// requireTerminals fails with not_supported when the daemon cannot run
// terminals: a Windows daemon released before them (feature pty; Unix
// daemons always could).
func requireTerminals(ctx context.Context, connection *Connection) error {
	info, err := connection.Info(ctx)
	if err != nil {
		return err
	}
	if info.OS == "windows" && !info.hasFeature("pty") {
		return newRemoteError(map[string]any{"code": "not_supported", "message": "The pi-env daemon cannot run terminals on Windows; update it"})
	}
	return nil
}

// requireKept fails with not_supported when the daemon was released before
// kept terminals (on Windows, before Windows' ones).
func requireKept(ctx context.Context, connection *Connection) error {
	info, err := connection.Info(ctx)
	if err != nil {
		return err
	}
	if !info.hasFeature("keptPty") {
		return newRemoteError(map[string]any{"code": "not_supported", "message": "The pi-env daemon cannot keep terminals; update it"})
	}
	return nil
}

// follow runs op (pty or ptyAttach) and returns its terminal once started or
// attached arrives; ending ctx before then ends it. Output offsets of unkept
// terminals are counted here; kept terminals' come from the daemon. scope is
// a kept terminal's (nil for an unkept one), and id the attached one's.
func follow(ctx context.Context, connection *Connection, op string, fields object, onData func([]byte, int64), scope *string, id string) (*RemoteTerminal, error) {
	abortCtx, abort := context.WithCancel(context.Background())
	terminal := &RemoteTerminal{connection: connection, abort: abort, exited: make(chan struct{})}
	started := make(chan struct{})
	var startOnce sync.Once
	var counted int64
	var request struct {
		id      uint32
		session int
		known   bool
	}
	go func() {
		defer abort()
		reply, err := connection.Request(abortCtx, op, fields, &RequestOptions{
			OnStart: func(id uint32, session int) {
				request.id, request.session, request.known = id, session, true
			},
			OnEvent: func(event json.RawMessage, payload []byte) {
				var e struct {
					Kind    string   `json:"kind"`
					PID     float64  `json:"pid"`
					Offset  *float64 `json:"offset"`
					Kept    *string  `json:"kept"`
					From    float64  `json:"from"`
					Skipped float64  `json:"skipped"`
					End     float64  `json:"end"`
					Cols    float64  `json:"cols"`
					Rows    float64  `json:"rows"`
				}
				if json.Unmarshal(event, &e) != nil {
					return
				}
				if e.Kind == "output" {
					offset := counted
					if e.Offset != nil {
						offset = int64(*e.Offset)
					}
					counted = offset + int64(len(payload))
					if onData != nil {
						onData(payload, offset)
					}
					return
				}
				if (e.Kind != "started" && e.Kind != "attached") || !request.known {
					return
				}
				startOnce.Do(func() {
					terminal.id, terminal.session = request.id, request.session
					terminal.PID = int(e.PID)
					kept := id
					if e.Kept != nil {
						kept = *e.Kept
					}
					if scope != nil && kept != "" {
						terminal.Kept, terminal.scope = kept, *scope
					}
					if e.Kind == "attached" {
						terminal.Attached = &TerminalAttached{
							From: int64(e.From), Skipped: int64(e.Skipped), End: int64(e.End),
							Cols: int(e.Cols), Rows: int(e.Rows),
						}
					}
					close(started)
				})
			},
		})
		if err == nil {
			var result struct {
				ExitCode float64 `json:"exitCode"`
			}
			if decodeErr := json.Unmarshal(reply.JSON, &result); decodeErr != nil {
				err = decodeErr
			}
			terminal.exitCode = int(result.ExitCode)
		}
		terminal.exitErr = err
		close(terminal.exited)
	}()
	select {
	case <-started:
		return terminal, nil
	case <-terminal.exited:
		// Failing before it started fails the open; afterwards, Wait
		// carries it.
		select {
		case <-started:
			return terminal, nil
		default:
		}
		if terminal.exitErr == nil {
			return nil, errors.New("pi-env ended the terminal before it started")
		}
		return nil, terminal.exitErr
	case <-ctx.Done():
		abort()
		<-terminal.exited
		return nil, ctx.Err()
	}
}

// OpenTerminal starts a program in a new pseudo-terminal of the daemon
// behind connection. It returns once the program started; ending ctx before
// then ends it. It fails with not_supported when the daemon cannot run
// terminals (a Windows daemon released before them) or, with Keep, cannot
// keep them.
func OpenTerminal(ctx context.Context, connection *Connection, options TerminalOptions) (*RemoteTerminal, error) {
	require := requireTerminals
	if options.Keep != nil {
		require = requireKept
	}
	if err := require(ctx, connection); err != nil {
		return nil, err
	}
	fields := object{}.with("cwd", options.Cwd)
	if options.Argv != nil {
		fields = fields.with("argv", options.Argv)
	}
	if options.Env != nil {
		fields = fields.with("env", options.Env)
	}
	if options.InheritEnv != nil {
		fields = fields.with("inheritEnv", *options.InheritEnv)
	}
	fields = fields.with("cols", options.Cols).with("rows", options.Rows)
	var scope *string
	if options.Keep != nil {
		keep := object{}.with("scope", options.Keep.Scope)
		if options.Keep.Tag != nil {
			keep = keep.with("tag", options.Keep.Tag)
		}
		fields = fields.with("keep", keep)
		scope = &options.Keep.Scope
	}
	return follow(ctx, connection, "pty", fields, options.OnData, scope, "")
}

// AttachTerminal attaches to a kept terminal: the kept output from From on,
// then live output, until the program ended and its output was delivered.
// It fails with ENOENT for an unknown id, not_supported when the daemon
// cannot keep terminals.
func AttachTerminal(ctx context.Context, connection *Connection, options AttachTerminalOptions) (*RemoteTerminal, error) {
	if err := requireKept(ctx, connection); err != nil {
		return nil, err
	}
	fields := object{}.with("scope", options.Scope).with("id", options.ID).with("from", options.From)
	return follow(ctx, connection, "ptyAttach", fields, options.OnData, &options.Scope, options.ID)
}

// ListTerminals lists the kept terminals of scope, oldest first, ended ones
// included until they are closed.
func ListTerminals(ctx context.Context, connection *Connection, scope string) ([]KeptTerminal, error) {
	if err := requireKept(ctx, connection); err != nil {
		return nil, err
	}
	reply, err := connection.Request(ctx, "ptyList", object{}.with("scope", scope), nil)
	if err != nil {
		return nil, err
	}
	var answer struct {
		Terminals []KeptTerminal `json:"terminals"`
	}
	if err := json.Unmarshal(reply.JSON, &answer); err != nil {
		return nil, err
	}
	return answer.Terminals, nil
}

// CloseTerminal kills a kept terminal's program and everything in its
// session, and forgets its output; ENOENT for an unknown id.
func CloseTerminal(ctx context.Context, connection *Connection, scope, id string) error {
	if err := requireKept(ctx, connection); err != nil {
		return err
	}
	_, err := connection.Request(ctx, "ptyClose", object{}.with("scope", scope).with("id", id), nil)
	return err
}
