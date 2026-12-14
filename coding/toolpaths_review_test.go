package coding

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/sky-valley/pi/agent"
)

// TestEditUnknownAccessErrorReadsAsPiString ports pi "should include the
// original error message for unknown edit access errors" (tools.test.ts at
// 9a1e8eb23): an access error without a code renders as String(error).
func TestEditUnknownAccessErrorReadsAsPiString(t *testing.T) {
	edit := editToolOps(t.TempDir(), &EditOperations{
		Access:    func(context.Context, string) error { return errors.New("disk offline") },
		ReadFile:  func(context.Context, string) ([]byte, error) { return []byte("hello\n"), nil },
		WriteFile: func(context.Context, string, string) error { return nil },
	})
	_, err := run(t, edit, editArgs("broken.txt", "hello", "world"))
	const want = "Could not edit file: broken.txt. Error: disk offline."
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

// TestEditAccessErrnoNamedAsNodeCode: an errno outside the common few reads
// as Node's error.code (pi `Error code: ${code}`), not Go's message.
func TestEditAccessErrnoNamedAsNodeCode(t *testing.T) {
	edit := editToolOps(t.TempDir(), &EditOperations{
		Access: func(_ context.Context, p string) error {
			return &os.PathError{Op: "open", Path: p, Err: syscall.EROFS}
		},
		ReadFile:  func(context.Context, string) ([]byte, error) { return []byte("hello\n"), nil },
		WriteFile: func(context.Context, string, string) error { return nil },
	})
	_, err := run(t, edit, editArgs("ro.txt", "hello", "world"))
	const want = "Could not edit file: ro.txt. Error code: EROFS."
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

// TestLsAndFindAbortedDuringExists: a custom Exists that answers after the
// call was aborted ends in "Operation aborted", as pi's abort listener has
// already rejected by then; never "Path not found".
func TestLsAndFindAbortedDuringExists(t *testing.T) {
	dir := t.TempDir()
	for name, build := range map[string]func(exists func(context.Context, string) (bool, error)) agent.AgentTool{
		"ls": func(exists func(context.Context, string) (bool, error)) agent.AgentTool {
			return lsToolOps(dir, &LsOperations{
				Exists:  exists,
				Stat:    func(context.Context, string) (bool, error) { return true, nil },
				Readdir: func(context.Context, string) ([]string, error) { return nil, nil },
			})
		},
		"find": func(exists func(context.Context, string) (bool, error)) agent.AgentTool {
			return findToolOps(dir, &FindOperations{Exists: exists})
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			tool := build(func(context.Context, string) (bool, error) {
				cancel()
				return false, nil
			})
			_, err := tool.Execute(ctx, "id", map[string]any{"path": filepath.Base(dir), "pattern": "*"}, func(agent.AgentToolResult) {})
			if err == nil || err.Error() != "Operation aborted" {
				t.Fatalf("err = %v, want Operation aborted", err)
			}
		})
	}
}
