//go:build !windows

package daemon

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sky-valley/pi/env/internal/frame"
	"golang.org/x/sys/unix"
)

// runTerminalWithJob runs a bash with job control in a terminal, which puts a
// background sleep in a process group of its own and then runs then; once the
// job has started, end (if any) is called with the request's control. It
// returns the job's pid once the request has settled.
func runTerminalWithJob(t *testing.T, then string, end func(*control)) int {
	t.Helper()
	bash := lookBash(t)
	dir := t.TempDir()
	jobFile := filepath.Join(dir, "job")
	script := "set -m; sleep 30 </dev/null >/dev/null 2>&1 & echo $! >" + jobFile + ".tmp && mv " + jobFile + ".tmp " + jobFile + "; " + then
	argv, _ := json.Marshal([]string{bash, "-c", script})
	cwd, _ := json.Marshal(dir)
	request, fail := ptyRequestFromJSON(parseJSON([]byte(`{"argv":` + string(argv) + `,"cwd":` + string(cwd) + `,"cols":80,"rows":24}`)))
	if fail != nil {
		t.Fatal(fail)
	}
	out := newOutput()
	go out.run(bufio.NewWriter(io.Discard))
	defer out.close()
	ctl := newControl()
	settled := make(chan *failure, 1)
	go func() {
		_, fail := runPty(1, request, out, ctl, newGroups(), newTerminals())
		settled <- fail
	}()
	job := 0
	for deadline := time.Now().Add(10 * time.Second); job == 0; time.Sleep(10 * time.Millisecond) {
		if text, err := os.ReadFile(jobFile); err == nil {
			if job, err = strconv.Atoi(strings.TrimSpace(string(text))); err != nil {
				t.Fatalf("pid: %q", text)
			}
		} else if time.Now().After(deadline) {
			ctl.cancel(true)
			t.Fatal("the job did not start")
		}
	}
	t.Cleanup(func() { _ = unix.Kill(job, unix.SIGKILL) })
	if end != nil {
		end(ctl)
	}
	select {
	case <-settled:
	case <-time.After(10 * time.Second):
		t.Fatal("the terminal did not settle")
	}
	return job
}

// Upstream 3da8737d6: closing a terminal kills its background jobs, which a
// shell with job control puts in groups of their own.
func TestClosingATerminalKillsItsBackgroundJobs(t *testing.T) {
	job := runTerminalWithJob(t, "wait", func(ctl *control) { ctl.cancel(true) })
	assertGone(t, job, "the job ended with its terminal")
}

// Upstream 094ba3a69: a terminal's background jobs end also when its shell
// exits on its own.
func TestATerminalsBackgroundJobsEndWhenItsShellExits(t *testing.T) {
	job := runTerminalWithJob(t, "exit 0", nil)
	assertGone(t, job, "the job ended with its shell")
}

// Upstream 4414d73c2: ptyForeground answers a tagged shape, { kind: "program" }
// while the program is in front and { kind: "job", pid, name } for another
// process group, for a terminal of its own and through a kept terminal's
// holder alike.
func TestPtyForegroundTellsTheProgramFromAJob(t *testing.T) {
	bash := lookBash(t)
	// Short, so the holder's socket path stays under sun_path's limit.
	tmpdir, err := os.MkdirTemp("/tmp", "pf")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmpdir) })
	d := startDaemon(t, testedDaemon(), append(os.Environ(), "TMPDIR="+tmpdir)...)
	// An interactive shell gives the terminal to the job it runs.
	argv, _ := json.Marshal([]string{bash, "--norc", "--noprofile", "-i"})
	cwd, _ := json.Marshal(tmpdir)
	for _, keep := range []string{"", `,"keep":{"scope":"s"}`} {
		id := d.start(`{"op":"pty","argv":`+string(argv)+`,"cwd":`+string(cwd)+`,"env":{},"cols":80,"rows":24`+keep+`}`, nil)
		var started struct {
			PID  int    `json:"pid"`
			Kept string `json:"kept"`
		}
		if err := json.Unmarshal(d.wait(id, func(f []frame.Frame) bool { return len(f) > 0 })[0].JSON, &started); err != nil {
			t.Fatal(err)
		}
		if started.Kept != "" {
			t.Cleanup(func() { d.request(`{"op":"ptyClose","scope":"s","id":"`+started.Kept+`"}`, nil) })
		}
		target := strconv.Itoa(int(id))
		foreground := func() string {
			return string(d.request(`{"op":"ptyForeground","target":`+target+`}`, nil)[0].JSON)
		}
		if got := foreground(); got != `{"kind":"program"}` {
			t.Fatalf("keep %q: foreground at the start: %s", keep, got)
		}
		d.request(`{"op":"ptyWrite","target":`+target+`}`, []byte("sleep 30\n"))
		want := `{"kind":"job","name":"sleep","pid":`
		got := foreground()
		for tries := 0; !strings.HasPrefix(got, want) && tries < 250; tries++ {
			time.Sleep(20 * time.Millisecond)
			got = foreground()
		}
		if !strings.HasPrefix(got, want) || strings.Contains(got, `"pid":`+strconv.Itoa(started.PID)+`}`) {
			t.Fatalf("keep %q: foreground of the job: %s (program %d)", keep, got, started.PID)
		}
		d.send(frame.Cancel, id, []byte(`{"mode":"kill"}`), nil)
		d.wait(id, finished)
	}
}
