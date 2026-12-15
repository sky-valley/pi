package daemon

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// Ported from exec.rs's tests (upstream 0799481f2): commands whose grandchild
// outlives its parent, which a walk of the process tree from the command's
// pid misses.

// grandchildPidFile is the environment variable naming the file the
// grandchild (runProcessProgram) writes its pid to.
const grandchildPidFile = "PI_ENV_TEST_GRANDCHILD_PID"

const (
	// orphanLine starts the grandchild through a cmd that exits at once, so
	// its parent is gone.
	orphanLine = "cmd /c start \"\" /b %GRANDCHILD%\r\n"
	// childLine starts the grandchild as a child of the command.
	childLine = "start \"\" /b %GRANDCHILD%\r\n"
	// waitLine keeps the command running for a minute.
	waitLine = "ping -n 60 127.0.0.1 >nul\r\n"
)

// scripts is a folder with command.cmd, which runs lines; %GRANDCHILD% in
// them starts the grandchild, which writes its pid to pid in the folder.
func scripts(t *testing.T, lines string) string {
	t.Helper()
	folder, err := os.MkdirTemp("", "pi-env-orphans-")
	if err != nil {
		t.Fatal(err)
	}
	// Not t.TempDir: a process that is still exiting may hold the folder.
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	grandchild := `"` + binary + `" ` + processProgramArg + " grandchild"
	script := "@echo off\r\nset \"" + grandchildPidFile + "=%~dp0pid\"\r\nset GRANDCHILD=" + grandchild + "\r\n" + lines
	if err := os.WriteFile(filepath.Join(folder, "command.cmd"), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	return folder
}

func commandScript(folder string) string { return filepath.Join(folder, "command.cmd") }

// runningGrandchild is the running grandchild, once it wrote its pid.
func runningGrandchild(t *testing.T, folder string) windows.Handle {
	t.Helper()
	path := filepath.Join(folder, "pid")
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if text, err := os.ReadFile(path); err == nil {
			if pid, err := strconv.ParseUint(strings.TrimSpace(string(text)), 10, 32); err == nil {
				h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, uint32(pid))
				if err != nil {
					t.Fatalf("the grandchild does not run: %v", err)
				}
				return h
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("the grandchild did not start")
		}
	}
}

// ended is whether process has ended within wait; one still running is
// killed, so no test leaves it behind. It closes the handle.
func ended(process windows.Handle, wait time.Duration) bool {
	defer windows.CloseHandle(process)
	event, _ := windows.WaitForSingleObject(process, uint32(wait.Milliseconds()))
	if event == uint32(windows.WAIT_TIMEOUT) {
		_ = windows.TerminateProcess(process, 1)
		_, _ = windows.WaitForSingleObject(process, 5000)
	}
	return event == windows.WAIT_OBJECT_0
}

// execScript runs folder's command.cmd as an exec request on a goroutine of
// its own: its failure, once it settles.
func execScript(t *testing.T, folder string, timeout time.Duration, ctl *control) <-chan *failure {
	settled := make(chan *failure, 1)
	go func() {
		_, fail, _ := execArgv(t, []string{"cmd.exe", "/c", commandScript(folder)}, folder, timeout, ctl)
		settled <- fail
	}()
	return settled
}

func TestAnAbortKillsWhatTheCommandStartedAlsoAfterItsParentExited(t *testing.T) {
	folder := scripts(t, orphanLine+waitLine)
	ctl := newControl()
	settled := execScript(t, folder, 0, ctl)
	grandchild := runningGrandchild(t, folder)
	ctl.cancel(false)
	if fail := <-settled; fail == nil || fail.code != "aborted" {
		t.Fatalf("settled with %v, want aborted", fail)
	}
	if !ended(grandchild, 5*time.Second) {
		t.Fatal("the grandchild survived the abort")
	}
}

func TestATimeoutKillsWhatTheCommandStartedAlsoAfterItsParentExited(t *testing.T) {
	folder := scripts(t, orphanLine+waitLine)
	settled := execScript(t, folder, 10*time.Second, newControl())
	grandchild := runningGrandchild(t, folder)
	if fail := <-settled; fail == nil || fail.code != "timeout" {
		t.Fatalf("settled with %v, want timeout", fail)
	}
	if !ended(grandchild, 5*time.Second) {
		t.Fatal("the grandchild survived the timeout")
	}
}

func TestWhatACommandLeavesInTheBackgroundKeepsRunning(t *testing.T) {
	folder := scripts(t, orphanLine)
	result, fail, _ := execArgv(t, []string{"cmd.exe", "/c", commandScript(folder)}, folder, 0, newControl())
	if fail != nil || result["exitCode"] != int64(0) {
		t.Fatalf("settled with %v, %v; want exit code 0", result, fail)
	}
	// It starts after the command settled: one killed with the command's job
	// never writes its pid.
	grandchild := runningGrandchild(t, folder)
	if ended(grandchild, 500*time.Millisecond) {
		t.Fatal("the background process ended with its command")
	}
}

func TestARunningCommandEndsWithTheDaemon(t *testing.T) {
	folder := scripts(t, orphanLine+waitLine)
	c, fail := startCommand("cmd.exe", []string{"/c", commandScript(folder)}, launch{cwd: folder, inheritEnv: true}, false)
	if fail != nil {
		t.Fatal(fail)
	}
	defer c.close()
	grandchild := runningGrandchild(t, folder)
	// The daemon's handles close when it ends, however it ends.
	c.group.close()
	if !ended(grandchild, 5*time.Second) {
		t.Fatal("the grandchild survived the end of the daemon's handles")
	}
	_, _ = c.process.wait()
}

func TestEndingAGroupKillsTheProgramsChildrenOutsideItsJob(t *testing.T) {
	// A child outside the job, as a packaged (MSIX) program's are: here one
	// started before the assignment.
	folder := scripts(t, childLine+waitLine)
	cmd := exec.Command("cmd.exe", "/c", commandScript(folder))
	cmd.Dir = folder
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	grandchild := runningGrandchild(t, folder)
	program, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, uint32(cmd.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(program)
	g, err := newGroup(program)
	if err != nil {
		t.Fatal(err)
	}
	g.end()
	if !ended(grandchild, 5*time.Second) {
		t.Fatal("the program's child survived the end of its group")
	}
	_ = cmd.Wait()
	g.close()
}
