package daemon

import (
	"bufio"
	"bytes"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/sky-valley/pi/env/internal/frame"
)

// Ported from exec.rs's tests (upstream 0799481f2).

// execArgv runs argv in cwd as exec request 1 until it settles: its result,
// its failure and its stdout.
func execArgv(t *testing.T, argv []string, cwd string, timeout time.Duration, ctl *control) (object, *failure, string) {
	t.Helper()
	out := newOutput()
	var written bytes.Buffer
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		out.run(bufio.NewWriter(&written))
	}()
	request := execRequest{launch: launch{cwd: cwd, inheritEnv: true}, argv: argv, hasArgv: true}
	if timeout > 0 {
		request.timeout, request.hasTimeout = timeout, true
	}
	result, fail := runExec(1, request, tmpdir(), out, ctl, newGroups())
	out.close()
	<-drained
	var stdout strings.Builder
	frames := bufio.NewReader(&written)
	for {
		f, err := frame.Read(frames)
		if err != nil {
			break
		}
		if f.ID == 1 && f.Kind == frame.Event && get(parseJSON(f.JSON), "stream") == "stdout" {
			stdout.Write(f.Payload)
		}
	}
	return result, fail, stdout.String()
}

// Characterization: unchanged by the port.
func TestACommandReportsItsExitCodeAndOutput(t *testing.T) {
	argv := []string{"sh", "-c", "echo out; exit 3"}
	if runtime.GOOS == "windows" {
		argv = []string{"cmd.exe", "/c", "echo out& exit 3"}
	}
	result, fail, stdout := execArgv(t, argv, tmpdir(), 0, newControl())
	if fail != nil {
		t.Fatal(fail)
	}
	if result["exitCode"] != int64(3) {
		t.Fatalf("exit code %v, want 3", result["exitCode"])
	}
	if strings.TrimSpace(stdout) != "out" {
		t.Fatalf("stdout %q, want out", stdout)
	}
}

// pi #11613: a timeout after the process exited, while what it left running
// kept writing, keeps its exit code.
func TestATimeoutAfterTheProcessExitedReportsItsExitCodeAndRunTime(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix only, as upstream")
	}
	script := "(while :; do echo tick; sleep 0.02; done) & sleep 0.2; exit 3"
	_, fail, _ := execArgv(t, []string{"sh", "-c", script}, tmpdir(), time.Second, newControl())
	if fail == nil {
		t.Fatal("the command did not time out")
	}
	failure := fail.json()
	if failure["code"] != "timeout" {
		t.Fatalf("code %v, want timeout", failure["code"])
	}
	if failure["exitCode"] != int64(3) {
		t.Fatalf("exitCode %v, want 3", failure["exitCode"])
	}
	after, ok := failure["exitedAfterMs"].(uint64)
	// From 100: the shell already runs while Start returns, and the clock starts
	// after that (upstream 5af5d4a76c).
	if !ok || after < 100 || after >= 1000 {
		t.Fatalf("exited after %v ms", failure["exitedAfterMs"])
	}
}

func TestATimeoutWhileTheProcessRunsReportsNoExit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix only, as upstream")
	}
	_, fail, _ := execArgv(t, []string{"sleep", "5"}, tmpdir(), 200*time.Millisecond, newControl())
	if fail == nil {
		t.Fatal("the command did not time out")
	}
	failure := fail.json()
	if failure["code"] != "timeout" {
		t.Fatalf("code %v, want timeout", failure["code"])
	}
	if _, ok := failure["exitCode"]; ok {
		t.Fatalf("exitCode %v, want none", failure["exitCode"])
	}
}

// longRunning starts a program that runs for half a minute, in its group.
func longRunning(t *testing.T) *command {
	t.Helper()
	program, args := "sleep", []string{"30"}
	if runtime.GOOS == "windows" {
		program, args = "cmd.exe", []string{"/c", "ping -n 30 127.0.0.1 >nul"}
	}
	c, fail := startCommand(program, args, launch{cwd: tmpdir(), inheritEnv: true}, false)
	if fail != nil {
		t.Fatal(fail)
	}
	return c
}

func TestARegistrationEndsAndForgetsOnlyItsOwnGroup(t *testing.T) {
	running := newGroups()
	firstCommand := longRunning(t)
	defer firstCommand.close()
	first := running.register(firstCommand.group)
	secondCommand := longRunning(t)
	defer secondCommand.close()
	second := running.register(secondCommand.group)
	secondExited := make(chan struct{})
	go func() {
		defer close(secondExited)
		_, _ = secondCommand.process.wait()
	}()
	defer func() {
		// A test that stops early leaves nothing running.
		running.killAll()
		<-secondExited
	}()
	first.end()
	if _, err := firstCommand.process.wait(); err != nil {
		t.Fatal(err)
	}
	// Forgotten, the first registration reaches nothing, also once its pid
	// names another program.
	first.kill()
	select {
	case <-secondExited:
		t.Fatal("the second command was killed")
	case <-time.After(200 * time.Millisecond):
	}
	if n := len(running.byToken); n != 1 {
		t.Fatalf("%d registrations, want 1", n)
	}
	running.killAll()
	select {
	case <-secondExited:
	case <-time.After(10 * time.Second):
		t.Fatal("killAll left the second command running")
	}
	group := second.forget()
	if group == nil {
		t.Fatal("the second registration was gone")
	}
	group.close()
	if n := len(running.byToken); n != 0 {
		t.Fatalf("%d registrations left", n)
	}
}
