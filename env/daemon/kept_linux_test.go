package daemon

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Upstream 9123df765: a holder whose listener can't take a connection (out
// of descriptors, with a connection waiting) waits a second before it tries
// again instead of spinning at full CPU. The holder's descriptor limit is
// lowered to none, a connection waits on its socket, and its CPU time over
// two seconds is read from /proc.
func TestAHolderOutOfDescriptorsDoesNotSpin(t *testing.T) {
	// Short, so the socket path stays under sun_path's limit.
	tmpdir, err := os.MkdirTemp("", "pa")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmpdir) })
	t.Setenv("TMPDIR", tmpdir)
	folder, id := scopePath("s"), newTerminalID()
	cmd := exec.Command(goDaemon, "hold", folder, id)
	cmd.Env = append(os.Environ(), "TMPDIR="+tmpdir)
	cmd.Stdin = strings.NewReader(`{"op":"pty","argv":["sleep","100"],"cwd":"/","cols":80,"rows":24,"keep":{"scope":"s"}}`)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	holder := cmd.Process.Pid
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	line, _ := bufio.NewReader(stdout).ReadString('\n')
	var started struct {
		PID int `json:"pid"`
	}
	if err := json.Unmarshal([]byte(line), &started); err != nil || started.PID == 0 {
		t.Fatalf("holder answered %q", line)
	}
	t.Cleanup(func() { _ = unix.Kill(started.PID, unix.SIGKILL) })
	// Let the holder settle (its goroutines, its first metadata write).
	time.Sleep(200 * time.Millisecond)
	// No new descriptor at all; those open stay usable.
	var limit unix.Rlimit
	if err := unix.Prlimit(holder, unix.RLIMIT_NOFILE, nil, &limit); err != nil {
		t.Fatal(err)
	}
	limit.Cur = 0
	if err := unix.Prlimit(holder, unix.RLIMIT_NOFILE, &limit, nil); err != nil {
		t.Fatal(err)
	}
	client, err := unix.Socket(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(client)
	if err := unix.Connect(client, &unix.SockaddrUnix{Name: socketPath(folder, id)}); err != nil {
		t.Fatal(err)
	}
	before, _ := cpuTicks(t, holder)
	time.Sleep(2 * time.Second)
	after, state := cpuTicks(t, holder)
	// A holder that exited uses no CPU either: it must still be running.
	if state == "Z" || state == "X" {
		t.Fatalf("the holder exited (state %s)", state)
	}
	// Clock ticks are hundredths of a second: spinning takes about 200.
	if used := after - before; used > 20 {
		t.Fatalf("the holder used %d ticks of CPU in 2 s", used)
	}
}

// cpuTicks is a process's user and system time in clock ticks
// (/proc/<pid>/stat's utime and stime), and its state.
func cpuTicks(t *testing.T, pid int) (ticks int, state string) {
	t.Helper()
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		t.Fatal(err)
	}
	// The fields after the command's name, which ends with the last ")":
	// utime and stime are the 14th and 15th of the line.
	fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+2:]))
	utime, err := strconv.Atoi(fields[11])
	if err != nil {
		t.Fatal(err)
	}
	stime, err := strconv.Atoi(fields[12])
	if err != nil {
		t.Fatal(err)
	}
	return utime + stime, fields[0]
}
