package env

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/sky-valley/pi/coding"
)

func daemonCommandsEnv(t *testing.T, options DaemonCommandsExecutionEnvOptions) *DaemonCommandsExecutionEnv {
	t.Helper()
	options.Connection = newConnection(t)
	if options.Cwd == "" {
		options.Cwd = tempDir(t, "pi-env-local-commands-")
	}
	return NewDaemonCommandsExecutionEnv(options)
}

func sameDir(t *testing.T, got, want string) {
	t.Helper()
	gotReal, err := filepath.EvalSymlinks(strings.TrimSpace(got))
	mustDo(t, err)
	wantReal, err := filepath.EvalSymlinks(want)
	mustDo(t, err)
	if gotReal != wantReal {
		t.Fatalf("ran in %q, want %q", got, want)
	}
}

// TestDaemonCommandsExecutionEnvCwd: a command runs in options.Cwd resolved
// by the local path rules against the environment's directory, else in the
// environment's directory, for RunProgram and coding.Shell's Exec alike.
func TestDaemonCommandsExecutionEnvCwd(t *testing.T) {
	env := daemonCommandsEnv(t, DaemonCommandsExecutionEnvOptions{})
	sub := filepath.Join(env.Cwd(), "sub")
	mustDo(t, os.Mkdir(sub, 0o755))

	var stdout, stderr strings.Builder
	result, err := env.RunProgram(background(), []string{"pwd"}, &RunOptions{Cwd: "sub", OnOutput: collectInto(&stdout, &stderr)})
	mustDo(t, err)
	if result.ExitCode != 0 {
		t.Fatalf("exit %d, stderr %q", result.ExitCode, stderr.String())
	}
	sameDir(t, stdout.String(), sub)

	shell, err := env.Exec(background(), "pwd", nil)
	mustDo(t, err)
	sameDir(t, shell.Stdout, env.Cwd())
	shell, err = env.Exec(background(), "pwd", &coding.ShellExecOptions{Cwd: "sub"})
	mustDo(t, err)
	sameDir(t, shell.Stdout, sub)
}

// TestDaemonCommandsExecutionEnvShellEnv: ShellEnv reaches the commands that
// inherit the environment, and only those.
func TestDaemonCommandsExecutionEnvShellEnv(t *testing.T) {
	env := daemonCommandsEnv(t, DaemonCommandsExecutionEnvOptions{ShellEnv: map[string]string{"PI_ENV_SHELL_ENV": "kept"}})
	read := func(inherit bool) string {
		var stdout, stderr strings.Builder
		_, err := env.RunShell(background(), `printf %s "$PI_ENV_SHELL_ENV"`, &RunOptions{InheritEnv: &inherit, OnOutput: collectInto(&stdout, &stderr)})
		mustDo(t, err)
		return stdout.String()
	}
	if got := read(true); got != "kept" {
		t.Fatalf("inheriting: %q", got)
	}
	if got := read(false); got != "" {
		t.Fatalf("not inheriting: %q", got)
	}
	shell, err := env.Exec(background(), `printf %s "$PI_ENV_SHELL_ENV"`, nil)
	mustDo(t, err)
	if shell.Stdout != "kept" {
		t.Fatalf("Exec: %q", shell.Stdout)
	}
}

// TestDaemonCommandsExecutionEnvCleanup: Cleanup kills the commands running
// in the daemon without aborting them, so they settle with their killed
// status.
func TestDaemonCommandsExecutionEnvCleanup(t *testing.T) {
	env := daemonCommandsEnv(t, DaemonCommandsExecutionEnvOptions{})
	ctx, cancel := context.WithCancel(background())
	t.Cleanup(cancel)
	started := make(chan struct{}, 1)
	type outcome struct {
		result RunResult
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		result, err := env.RunShell(ctx, "echo started; sleep 30", &RunOptions{OnOutput: func(string, OutputInfo) error {
			select {
			case started <- struct{}{}:
			default:
			}
			return nil
		}})
		done <- outcome{result, err}
	}()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("the command did not start")
	}
	mustDo(t, env.Cleanup())
	select {
	case got := <-done:
		mustDo(t, got.err)
		if runtime.GOOS != "windows" && got.result.ExitCode != 137 {
			t.Fatalf("exit %d, want 137", got.result.ExitCode)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Cleanup left the command running")
	}
}

// TestDaemonCommandsCwdFailure: a working directory that does not resolve
// fails the command with code unknown and the resolver's message, or with
// the timeout or abort that stopped the resolving, before anything runs.
func TestDaemonCommandsCwdFailure(t *testing.T) {
	// No daemon: a command that got past its cwd would fail starting it.
	connection := NewConnection(ConnectionOptions{Command: []string{filepath.Join(tempDir(t, "pi-env-no-daemon-"), "pi-env")}})
	t.Cleanup(connection.Close)
	missing := errors.New("no such folder")
	failing := newDaemonCommands(connection, "", nil, func(context.Context, string) (string, error) { return "", missing })
	_, err := failing.runProgram(background(), []string{"true"}, nil)
	var failure *ExecutionError
	if !errors.As(err, &failure) || failure.Code != ExecUnknown || failure.Message != "no such folder" || !errors.Is(err, missing) {
		t.Fatalf("failing cwd: %#v", err)
	}

	waiting := newDaemonCommands(connection, "", nil, func(ctx context.Context, _ string) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	if _, err := waiting.runProgram(background(), []string{"true"}, &RunOptions{Timeout: 0.05}); errorCode(err) != "timeout" || err.Error() != "timeout:0.05" {
		t.Fatalf("timed out cwd: %v", err)
	}
	ctx, cancel := context.WithCancel(background())
	time.AfterFunc(50*time.Millisecond, cancel)
	if _, err := waiting.runProgram(ctx, []string{"true"}, nil); errorCode(err) != "aborted" || err.Error() != "aborted" {
		t.Fatalf("aborted cwd: %v", err)
	}
}
