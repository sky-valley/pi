package env

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Ported from upstream's packages/env/test/remote.test.ts "RemoteExecutionEnv
// staged writes" (011a543e56): a large write over a dropped connection used to
// leave the remote file truncated.

const beforeWrite = "before\n"

var largeContent = bytes.Repeat([]byte("x"), 3_500_017)

// withoutStagedWrite makes the connected daemon look like one released before
// stagedWrite.
func withoutStagedWrite(t *testing.T, connection *Connection) {
	t.Helper()
	st, err := connection.connect(background())
	mustDo(t, err)
	st.info.Features = slices.DeleteFunc(slices.Clone(st.info.Features), func(f string) bool { return f == "stagedWrite" })
}

// opTap records the operations a connection sends and runs onChunk before the
// first chunk after the first request reaches the daemon.
type opTap struct {
	Transport
	mu      sync.Mutex
	ops     []string
	onChunk func()
}

func (o *opTap) Write(p []byte) (int, error) {
	_, rest, found := bytes.Cut(p[:min(len(p), 4096)], []byte(`"op":"`))
	if op, _, ok := bytes.Cut(rest, []byte(`"`)); found && ok {
		o.mu.Lock()
		o.ops = append(o.ops, string(op))
		onChunk := o.onChunk
		if strings.HasSuffix(string(op), "Chunk") {
			o.onChunk = nil
		} else {
			onChunk = nil
		}
		o.mu.Unlock()
		if onChunk != nil {
			onChunk()
		}
	}
	return o.Transport.Write(p)
}

func (o *opTap) sent(op string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Contains(o.ops, op)
}

// tappedEnvironment is an environment whose big.txt holds beforeWrite, over a
// connection tap watches; kill ends its daemon.
func tappedEnvironment(t *testing.T) (env *RemoteExecutionEnv, connection *Connection, tap *opTap, kill func()) {
	t.Helper()
	var mu sync.Mutex
	var opened []*pipeEnd
	open := pipeTransport(&mu, &opened)
	tap = &opTap{}
	connection = NewConnection(ConnectionOptions{Transport: func(ctx context.Context, token string, events *TransportEvents) (Transport, error) {
		inner, err := open(ctx, token, events)
		if err != nil {
			return nil, err
		}
		tap.Transport = inner
		return tap, nil
	}})
	t.Cleanup(connection.Close)
	env = NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: connection, ID: "pi-env:test", Cwd: tempDir(t, "pi-env-staged-")})
	mustDo(t, os.WriteFile(filepath.Join(env.Cwd(), "big.txt"), []byte(beforeWrite), 0o644))
	return env, connection, tap, func() {
		mu.Lock()
		defer mu.Unlock()
		_ = opened[0].cmd.Process.Kill()
	}
}

func expectContent(t *testing.T, env *RemoteExecutionEnv, want []byte) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(env.Cwd(), "big.txt"))
	mustDo(t, err)
	if !bytes.Equal(got, want) {
		t.Errorf("big.txt has %d bytes, want %d", len(got), len(want))
	}
}

func TestStagedWriteLeavesTheFileWhenTheConnectionIsLostMidway(t *testing.T) {
	env, _, tap, kill := tappedEnvironment(t)
	tap.onChunk = kill
	if err := env.WriteFile(background(), "big.txt", largeContent); errorCode(err) != "unknown" {
		t.Errorf("write over a lost connection: %v, want unknown", err)
	}
	expectContent(t, env, []byte(beforeWrite))
}

func TestStagedWriteLeavesTheFileWhenAbortedMidway(t *testing.T) {
	env, _, tap, _ := tappedEnvironment(t)
	ctx, cancel := context.WithCancel(background())
	defer cancel()
	tap.onChunk = cancel
	// More chunks than writeDepth, so the write waits for the first, and
	// with it for the abort, before it has sent them all.
	content := bytes.Repeat([]byte("x"), (writeDepth+4)*writeChunk)
	if err := env.WriteFile(ctx, "big.txt", content); errorCode(err) != "aborted" {
		t.Errorf("aborted write: %v, want aborted", err)
	}
	expectContent(t, env, []byte(beforeWrite))
	if tap.sent("commit") || !tap.sent("close") {
		t.Errorf("an aborted write must close its handle and not commit; sent %v", tap.ops)
	}
}

func TestLargeWritesAreStagedAndCommitted(t *testing.T) {
	env, _, tap, _ := tappedEnvironment(t)
	mustDo(t, env.WriteFile(background(), "big.txt", largeContent))
	expectContent(t, env, largeContent)
	if !tap.sent("stageChunk") || !tap.sent("commit") || tap.sent("writeChunk") || tap.sent("close") {
		t.Errorf("a staged write sent %v", tap.ops)
	}
	// Appends are not staged, nor is content of one chunk.
	staged := len(tap.ops)
	mustDo(t, env.AppendFile(background(), "big.txt", largeContent))
	expectContent(t, env, append(slices.Clone(largeContent), largeContent...))
	mustDo(t, env.WriteFile(background(), "big.txt", largeContent[:writeChunk]))
	expectContent(t, env, largeContent[:writeChunk])
	if later := tap.ops[staged:]; slices.Contains(later, "stageChunk") || !slices.Contains(later, "writeChunk") {
		t.Errorf("an append and a one-chunk write sent %v", later)
	}
}

func TestLargeWritesGoOverTheOpenFileWithoutStagedWrite(t *testing.T) {
	env, connection, tap, _ := tappedEnvironment(t)
	withoutStagedWrite(t, connection)
	mustDo(t, env.WriteFile(background(), "big.txt", largeContent))
	expectContent(t, env, largeContent)
	if !tap.sent("writeChunk") || tap.sent("stageChunk") {
		t.Errorf("a write to a daemon without stagedWrite sent %v", tap.ops)
	}
}

// TestFailedCommitReportsTheWritesError: the daemon opens the target only at
// commit, so its errors arrive there and read as an unstaged write's do.
func TestFailedCommitReportsTheWritesError(t *testing.T) {
	env, connection, tap, _ := tappedEnvironment(t)
	mustDo(t, os.Mkdir(filepath.Join(env.Cwd(), "dir"), 0o755))
	staged := env.WriteFile(background(), "dir", largeContent)
	if errorCode(staged) != "is_directory" {
		t.Errorf("staged write onto a directory: %v, want is_directory", staged)
	}
	if !tap.sent("commit") || tap.sent("close") {
		t.Errorf("a failed commit drops the handle by itself; sent %v", tap.ops)
	}
	withoutStagedWrite(t, connection)
	unstaged := env.WriteFile(background(), "dir", largeContent)
	if unstaged == nil || staged == nil || staged.Error() != unstaged.Error() {
		t.Errorf("staged: %v; unstaged: %v", staged, unstaged)
	}
}
