package coding

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

// countingLookup finds shell and counts its calls.
func countingLookup(shell string, calls *int) func() (ShellConfig, error) {
	return func() (ShellConfig, error) {
		*calls++
		return ShellConfig{Shell: shell, Args: []string{"-c"}}, nil
	}
}

func shellFile(t *testing.T) string {
	t.Helper()
	shell := filepath.Join(t.TempDir(), "shell")
	if err := os.WriteFile(shell, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return shell
}

// The cacheShellConfig cases port pi's shell-config-cache.test.ts (upstream
// f710a8ba5, #13103) with the platform taken from the host value, as pi's
// stub of process.platform does.
var windowsShellHost = shellHost{windows: true, exists: shellPathExists}

func TestCacheShellConfigWindowsLooksUpOnceWhileTheShellExists(t *testing.T) {
	calls := 0
	resolve := windowsShellHost.cacheShellConfig(countingLookup(shellFile(t), &calls))
	first, _ := resolve()
	second, _ := resolve()
	if first.Shell != second.Shell || calls != 1 {
		t.Fatalf("calls = %d (shells %q, %q), want one lookup", calls, first.Shell, second.Shell)
	}
}

func TestCacheShellConfigWindowsLooksUpAgainOnceTheShellIsGone(t *testing.T) {
	shell := shellFile(t)
	calls := 0
	resolve := windowsShellHost.cacheShellConfig(countingLookup(shell, &calls))
	_, _ = resolve()
	if err := os.Remove(shell); err != nil {
		t.Fatal(err)
	}
	_, _ = resolve()
	_, _ = resolve()
	if calls != 3 {
		t.Fatalf("calls = %d, want 3", calls)
	}
}

func TestCacheShellConfigWindowsDoesNotKeepAFailedLookup(t *testing.T) {
	shell := shellFile(t)
	calls := 0
	resolve := windowsShellHost.cacheShellConfig(func() (ShellConfig, error) {
		calls++
		if calls == 1 {
			return ShellConfig{}, errors.New("No shell found")
		}
		return ShellConfig{Shell: shell, Args: []string{"-c"}}, nil
	})
	if _, err := resolve(); err == nil || err.Error() != "No shell found" {
		t.Fatalf("first resolve err = %v, want No shell found", err)
	}
	if got, err := resolve(); err != nil || got.Shell != shell {
		t.Fatalf("second resolve = (%q, %v), want %q", got.Shell, err, shell)
	}
	_, _ = resolve()
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
}

func TestCacheShellConfigElsewhereLooksUpOnEveryCall(t *testing.T) {
	calls := 0
	resolve := shellHost{windows: false, exists: shellPathExists}.cacheShellConfig(countingLookup(shellFile(t), &calls))
	_, _ = resolve()
	_, _ = resolve()
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
}

// TestCacheShellConfigWindowsConcurrentCallersShareOneLookup pins the Go-only
// contract on cacheShellConfig: tools run in parallel, so concurrent first
// calls wait for the one lookup in flight instead of each running their own.
func TestCacheShellConfigWindowsConcurrentCallersShareOneLookup(t *testing.T) {
	shell := shellFile(t)
	var calls atomic.Int32
	resolve := windowsShellHost.cacheShellConfig(func() (ShellConfig, error) {
		calls.Add(1)
		return ShellConfig{Shell: shell, Args: []string{"-c"}}, nil
	})
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			if got, err := resolve(); err != nil || got.Shell != shell {
				t.Errorf("resolve = (%q, %v), want %q", got.Shell, err, shell)
			}
		})
	}
	wg.Wait()
	if got := calls.Load(); got != 1 {
		t.Fatalf("lookups = %d, want 1", got)
	}
}
