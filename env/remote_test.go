package env

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sky-valley/pi/coding"
)

// Ported from upstream's packages/env/test/remote.test.ts (d2e7d8b7c).

func TestTransfersOnlyAboutAWindowOfOutputWithExactCounts(t *testing.T) {
	env, _ := environment(t)
	const total = 5_000_000
	delivered, skipped := 0, 0
	tail := ""
	result, err := env.RunProgram(background(), []string{"sh", "-c", "yes 0123456789abcdef | head -c " + strconv.Itoa(total)}, &RunOptions{
		Window: &OutputWindow{MaxBytes: 1000, MaxLines: 20, MinIntervalMS: 20, BytesPerSecond: 1_000_000},
		OnOutput: func(text string, info OutputInfo) error {
			delivered += len(text)
			if info.Skipped != nil {
				skipped += int(info.Skipped.Bytes)
				tail = ""
			}
			tail += text
			return nil
		},
	})
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("exec: %+v, %v", result, err)
	}
	if delivered+skipped != total {
		t.Fatalf("delivered %d + skipped %d != %d", delivered, skipped, total)
	}
	if skipped == 0 || delivered >= total/10 {
		t.Fatalf("delivered %d, skipped %d: the window did not limit the transfer", delivered, skipped)
	}
	// After the last skip comes everything to the end, more than the window.
	full := strings.Repeat("0123456789abcdef\n", (total+16)/17)[:total]
	if !strings.HasSuffix(full, tail) {
		t.Fatal("the tail is not the end of the output")
	}
	if !(len(tail) > 1000 || strings.Count(tail, "\n") > 20) {
		t.Fatalf("the tail (%d bytes) is not more than the window", len(tail))
	}
}

func TestAbortsCommandsCancelledRightAfterTheyAreSent(t *testing.T) {
	env, _ := environment(t)
	started := time.Now()
	for attempt := 0; attempt < 20; attempt++ {
		ctx, cancel := context.WithCancel(background())
		if attempt%2 == 0 {
			cancel()
		} else {
			time.AfterFunc(time.Duration(attempt%5)*time.Millisecond, cancel)
		}
		_, err := env.RunProgram(ctx, []string{"sleep", "5"}, nil)
		cancel()
		if code := errorCode(err); code != "aborted" {
			t.Fatalf("attempt %d: %q, want aborted", attempt, code)
		}
	}
	if elapsed := time.Since(started); elapsed >= 10*time.Second {
		t.Fatalf("20 aborts took %v", elapsed)
	}
}

func TestReportsTheRemoteSystemInNodesNames(t *testing.T) {
	_, connection := environment(t)
	info, err := connection.Info(background())
	mustDo(t, err)
	platform, arch := NodePlatform(info)
	// process.platform and process.arch of a Node process on this machine.
	wantPlatform, wantArch := runtime.GOOS, runtime.GOARCH
	if wantPlatform == "windows" {
		wantPlatform = "win32"
	}
	if wantArch == "amd64" {
		wantArch = "x64"
	}
	if platform != wantPlatform || arch != wantArch {
		t.Fatalf("NodePlatform = %s %s, want %s %s", platform, arch, wantPlatform, wantArch)
	}
	for _, c := range []struct{ os, arch, platform, nodeArch string }{
		{"windows", "aarch64", "win32", "arm64"},
		{"macos", "x86_64", "darwin", "x64"},
	} {
		if p, a := NodePlatform(RemoteInfo{OS: c.os, Arch: c.arch}); p != c.platform || a != c.nodeArch {
			t.Errorf("NodePlatform(%s, %s) = %s %s", c.os, c.arch, p, a)
		}
	}
}

func TestReportsListFilesAsNotSupportedByOlderDaemons(t *testing.T) {
	env, connection := environment(t)
	info, err := connection.Info(background())
	mustDo(t, err)
	if !info.hasFeature("listFiles") {
		t.Fatal("the daemon does not report listFiles")
	}
	old := NewConnection(ConnectionOptions{Command: []string{os.Args[0], oldDaemonArg}})
	t.Cleanup(old.Close)
	oldEnv := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: old, ID: "pi-env:old", Cwd: env.Cwd()})
	_, err = oldEnv.ListFiles(background(), ".", nil)
	if code := errorCode(err); code != "not_supported" {
		t.Fatalf("ListFiles on an old daemon: %q", code)
	}
}

func TestReportsFlushDirAsNotSupportedByOlderDaemonsAndFlushesWithNewerOnes(t *testing.T) {
	env, connection := environment(t)
	info, err := connection.Info(background())
	mustDo(t, err)
	if !info.hasFeature("fsyncdir") {
		t.Fatal("the daemon does not report fsyncdir")
	}
	if err := env.FlushDir(background(), "."); err != nil {
		t.Fatalf("FlushDir: %v", err)
	}
	old := NewConnection(ConnectionOptions{Command: []string{os.Args[0], oldDaemonArg}})
	t.Cleanup(old.Close)
	oldEnv := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: old, ID: "pi-env:old", Cwd: env.Cwd()})
	err = oldEnv.FlushDir(background(), ".")
	if code := errorCode(err); code != "not_supported" {
		t.Fatalf("FlushDir on an old daemon: %q", code)
	}
	var fileErr *FileError
	if !errors.As(err, &fileErr) || fileErr.Message != "The pi-env daemon does not flush directories; update it" {
		t.Fatalf("FlushDir on an old daemon: %v", err)
	}
}

func TestAnswersFlushDirWithAFileErrorWhenAbortedOrWhenTheDaemonCannotStart(t *testing.T) {
	env, _ := environment(t)
	// The feature check runs inside the error handling, so a failure while
	// asking is a FileError too.
	ctx, cancel := context.WithCancel(background())
	cancel()
	if code := errorCode(env.FlushDir(ctx, ".")); code != "aborted" {
		t.Fatalf("aborted FlushDir: %q", code)
	}
	missing := NewConnection(ConnectionOptions{Command: []string{filepath.Join(os.TempDir(), "no-such-pi-env-daemon")}})
	t.Cleanup(missing.Close)
	missingEnv := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: missing, ID: "pi-env:missing", Cwd: env.Cwd()})
	err := missingEnv.FlushDir(background(), ".")
	var fileErr *FileError
	if !errors.As(err, &fileErr) {
		t.Fatalf("FlushDir with no daemon: %v", err)
	}
}

func TestRefusesAFIFOInFlushDirAtOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no FIFOs on Windows")
	}
	env, _ := environment(t)
	mustDo(t, exec.Command("mkfifo", filepath.Join(env.Cwd(), "pipe")).Run())
	// Opening the path before checking its kind would block on a FIFO.
	if code := errorCode(env.FlushDir(background(), "pipe")); code != "not_directory" {
		t.Fatalf("FlushDir on a FIFO: %q", code)
	}
}

// #12704 (upstream 73076d885): Git Bash cuts quoted arguments after about
// 8 KB and splits unquoted ones at newlines. It locks the fix on Windows; on
// other systems, whose bash takes the command as an argument, it is a
// characterization test.
func TestRunsShellCommandsInFullThatGitBashWouldCutOrSplitAsAnArgument(t *testing.T) {
	env, _ := environment(t)
	output := ""
	long := `printf 'START\n'; # ` + strings.Repeat("a ", 10_000) + "\ntrue\nprintf '%s\\n' \"${PI_BASH_COMMAND-unset}\" DONE"
	result, err := env.RunShell(background(), long, &RunOptions{OnOutput: func(text string, _ OutputInfo) error {
		output += text
		return nil
	}})
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("long command: %+v, %v", result, err)
	}
	if output != "START\nunset\nDONE\n" {
		t.Fatalf("long command output %q", output)
	}
	// Split at the newline, `bash -c true` would run with $0 set to false and
	// exit 0.
	result, err = env.RunShell(background(), "true\nfalse", nil)
	if err != nil || result.ExitCode != 1 {
		t.Fatalf("true\\nfalse: %+v, %v", result, err)
	}
}

func TestCancelsAListingInTheDaemon(t *testing.T) {
	env, connection := environment(t)
	for dir := 0; dir < 100; dir++ {
		path := filepath.Join(env.Cwd(), "d"+strconv.Itoa(dir))
		mustDo(t, os.Mkdir(path, 0o755))
		for file := 0; file < 100; file++ {
			mustDo(t, os.WriteFile(filepath.Join(path, "f"+strconv.Itoa(file)), nil, 0o644))
		}
	}
	// The cancel follows the request at once, bypassing the client's own
	// abort check, so the daemon stops the walk.
	_, err := connection.Request(abortedContext(), "listFiles", object{}.with("path", env.Cwd()), nil)
	if code := errorCode(err); code != "aborted" {
		t.Fatalf("cancelled listing: %q", code)
	}
	listed, err := env.ListFiles(background(), ".", nil)
	mustDo(t, err)
	if len(listed.Entries) != 10_100 || listed.Truncated {
		t.Fatalf("listing: %d entries, truncated %v", len(listed.Entries), listed.Truncated)
	}
	bounded, err := env.ListFiles(background(), ".", &ListFilesOptions{MaxEntries: new(int64(5000))})
	mustDo(t, err)
	if len(bounded.Entries) != 5000 || !bounded.Truncated {
		t.Fatalf("bounded listing: %d entries, truncated %v", len(bounded.Entries), bounded.Truncated)
	}
}

func TestTimesOutACommandThatProducesNoOutput(t *testing.T) {
	env, _ := environment(t)
	started := time.Now()
	_, err := env.RunProgram(background(), []string{"sleep", "5"}, &RunOptions{Timeout: 0.3})
	if code := errorCode(err); code != "timeout" {
		t.Fatalf("%q, want timeout", code)
	}
	if elapsed := time.Since(started); elapsed >= 3*time.Second {
		t.Fatalf("took %v", elapsed)
	}
}

// #11613 (upstream 12bc72fe59). Unix only, as for NodeExecutionEnv: the
// shell is `sh -c`, which Windows has as Git Bash at best.
func TestGivesTheExitCodeAndRunTimeOfACommandThatExitedBeforeATimeoutItsBackgroundOutputReached(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix only, as upstream")
	}
	env, _ := environment(t)
	ticker := "(while :; do echo tick; sleep 0.02; done)"
	_, err := env.RunShell(background(), ticker+" & sleep 0.2; exit 3", &RunOptions{Timeout: 1})
	var failure *ExecutionError
	if !errors.As(err, &failure) || failure.Code != ExecTimeout {
		t.Fatalf("%v, want a timeout", err)
	}
	if failure.Exited == nil || failure.Exited.ExitCode != 3 {
		t.Fatalf("exited %+v, want exit code 3", failure.Exited)
	}
	// Below the sleep: the shell already runs while the daemon's start returns,
	// and the clock starts after that (upstream 5af5d4a76c).
	if after := failure.Exited.AfterMs; after < 100 || after >= 1000 {
		t.Fatalf("exited after %v ms", after)
	}
}

func TestFailsRequestsOnHandlesOfALostConnection(t *testing.T) {
	env, connection := environment(t)
	mustDo(t, env.WriteFile(background(), "a.txt", []byte("AAA")))
	mustDo(t, env.WriteFile(background(), "b.txt", []byte("BBB")))
	a, err := env.OpenBinaryReader(background(), "a.txt", nil)
	mustDo(t, err)
	info, err := connection.Info(background())
	mustDo(t, err)
	pid := info.PID
	killPID(t, pid)
	time.Sleep(300 * time.Millisecond)
	// The new daemon numbers its handles from 1 again.
	b, err := env.OpenBinaryReader(background(), "b.txt", nil)
	mustDo(t, err)
	if info, err = connection.Info(background()); err != nil || info.PID == pid {
		t.Fatal("the daemon was not started again")
	}
	if _, err := a.Read(background(), 0, 3); errorCode(err) != "unknown" {
		t.Fatalf("read on a stale handle: %v", err)
	}
	if data, err := b.Read(background(), 0, 3); err != nil || string(data) != "BBB" {
		t.Fatalf("read %q, %v", data, err)
	}
	a.Close()
	b.Close()
}

func TestComputesTheCommandAtEachStartAndRetriesAFailedStart(t *testing.T) {
	cwd := tempDir(t, "pi-env-remote-")
	starts := 0
	connection := NewConnection(ConnectionOptions{CommandFunc: func(context.Context) ([]string, error) {
		starts++
		if starts == 1 {
			return nil, errors.New("ssh gpu-box failed: Network is unreachable")
		}
		return []string{testDaemon}, nil
	}})
	t.Cleanup(connection.Close)
	env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: connection, ID: "pi-env:test", Cwd: cwd})
	_, err := env.ReadTextFile(background(), "missing.txt")
	var failure *FileError
	if !errors.As(err, &failure) || failure.Code != "unknown" || failure.Message != "ssh gpu-box failed: Network is unreachable" {
		t.Fatalf("offline read: %#v", err)
	}
	result, err := env.RunProgram(background(), []string{"sh", "-c", "exit 0"}, nil)
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("exec after the failed start: %+v, %v", result, err)
	}
	if starts != 2 {
		t.Fatalf("%d starts", starts)
	}
}

func TestWritesAndReadsFilesLargerThanOneTransferChunkInOrder(t *testing.T) {
	env, _ := environment(t)
	content := make([]byte, 3_500_017)
	for i := range content {
		content[i] = byte((i * 7919) % 251)
	}
	mustDo(t, env.WriteFile(background(), "big.bin", content))
	mustDo(t, env.AppendFile(background(), "big.bin", content))
	read, err := env.ReadBinaryFile(background(), "big.bin")
	mustDo(t, err)
	if len(read) != 2*len(content) || !bytes.Equal(read[:len(content)], content) || !bytes.Equal(read[len(content):], content) {
		t.Fatalf("read %d bytes, not the content twice", len(read))
	}
	reader, err := env.OpenBinaryReader(background(), "big.bin", nil)
	mustDo(t, err)
	part, err := reader.Read(background(), 1_000_003, 2_000_000)
	mustDo(t, err)
	reader.Close()
	if !bytes.Equal(part, read[1_000_003:3_000_003]) {
		t.Fatal("the range differs")
	}
}

// TestReadsATextLineOfManyReadsInLinearTime: a line spanning many 64 KiB reads
// comes back whole, a multi-byte character split across reads included, and
// in time and memory linear in its length (upstream da7e26cc8): each read's
// text is scanned for the newline once, and the pending line is not copied
// again after every read. That copying cost 1.3 s and about 2 GiB of
// allocations for this 16 MiB line; what the reading allocates is bounded at
// a small multiple of the line, the transfer's own buffers included.
func TestReadsATextLineOfManyReadsInLinearTime(t *testing.T) {
	env, _ := environment(t)
	long := strings.Repeat("é", 8<<20) // 16 MiB, 256 reads
	mustDo(t, env.WriteFile(background(), "long.txt", []byte("a\n"+long+"\nz")))
	lines, err := env.OpenTextLineReader(background(), "long.txt")
	mustDo(t, err)
	defer lines.Close()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	var got []coding.TextLine
	for {
		line, err := lines.ReadLine(background())
		if errors.Is(err, io.EOF) {
			break
		}
		mustDo(t, err)
		got = append(got, line)
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	want := []coding.TextLine{{Text: "a", Terminated: true}, {Text: long, Terminated: true}, {Text: "z"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("read %d lines, not a, the 16 MiB line and an unterminated z", len(got))
	}
	allocated := after.TotalAlloc - before.TotalAlloc
	t.Logf("read in %v, allocating %d MiB", elapsed, allocated>>20)
	if limit := uint64(16 * len(long)); allocated > limit {
		t.Fatalf("reading the %d MiB line allocated %d MiB, want at most %d MiB: the pending line is copied per read", len(long)>>20, allocated>>20, limit>>20)
	}
}

// TestListsDirectoriesInNodesOrder: Node's readdir fails on an entry it
// cannot lstat, and libuv sorts names by their bytes on POSIX (a name that is
// not UTF-8 by its raw bytes) but keeps the file system's order on Windows; a
// directory reader skips entries removed meanwhile and fails on others. The
// entries come from a daemon that lists them unsorted (runListingDaemon).
func TestListsDirectoriesInNodesOrder(t *testing.T) {
	names := func(infos []coding.FileInfo) []string {
		var out []string
		for _, info := range infos {
			out = append(out, info.Name)
		}
		return out
	}
	for _, c := range []struct {
		system, cwd, first string
		want               []string
	}{
		{"linux", "/", "/sorted/B", []string{"B", "a", "b", "\ufffd"}},
		{"windows", `C:\`, `C:\sorted\b`, []string{"b", "a", "\ufffd", "B"}},
	} {
		connection := NewConnection(ConnectionOptions{Command: []string{os.Args[0], listingDaemonArg, c.system}})
		t.Cleanup(connection.Close)
		env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: connection, ID: "pi-env:listing", Cwd: c.cwd})
		infos, err := env.ListDir(background(), "sorted")
		mustDo(t, err)
		if got := names(infos); !reflect.DeepEqual(got, c.want) || infos[0].Path != c.first {
			t.Errorf("%s: ListDir %v (%s), want %v", c.system, got, infos[0].Path, c.want)
		}
		// An entry removed between enumeration and lstat is left out;
		// any other entry error fails the listing (upstream 75ca6e7d0).
		if infos, err := env.ListDir(background(), "vanishing"); err != nil || !reflect.DeepEqual(names(infos), []string{"x", "y"}) {
			t.Errorf("%s: ListDir with a vanished entry: %v %v", c.system, names(infos), err)
		}
		var denied *FileError
		if _, err := env.ListDir(background(), "denied"); !errors.As(err, &denied) || denied.Code != "permission_denied" || !strings.HasSuffix(denied.Path, "secret") {
			t.Errorf("%s: ListDir with an unreadable entry: %#v", c.system, err)
		}
		reader, err := env.OpenDirReader(background(), "vanishing")
		mustDo(t, err)
		entries, done, err := reader.Next(background(), 10)
		if err != nil || !done || !reflect.DeepEqual(names(entries), []string{"x", "y"}) {
			t.Errorf("%s: reading a directory with a vanished entry: %v %v %v", c.system, names(entries), done, err)
		}
		reader.Close()
		reader, err = env.OpenDirReader(background(), "denied")
		mustDo(t, err)
		_, _, err = reader.Next(background(), 10)
		var failure *FileError
		if !errors.As(err, &failure) || failure.Code != "permission_denied" || !strings.HasSuffix(failure.Path, "secret") {
			t.Errorf("%s: reading a directory with an unreadable entry: %#v", c.system, err)
		}
		reader.Close()
	}
}

// expiringContext is a context whose Err reports cancellation after a number
// of checks, to end an operation between two of its abort checkpoints.
type expiringContext struct {
	context.Context
	mu     sync.Mutex
	checks int
}

func (c *expiringContext) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checks--
	if c.checks < 0 {
		return context.Canceled
	}
	return nil
}

// endingContext ends, Err and Done, right after a number of Err checks that
// reported none, to end an operation just past one of its abort checkpoints.
type endingContext struct {
	context.Context
	cancel context.CancelFunc
	mu     sync.Mutex
	checks int
}

func newEndingContext(checks int) *endingContext {
	ctx, cancel := context.WithCancel(context.Background())
	return &endingContext{Context: ctx, cancel: cancel, checks: checks}
}

func (c *endingContext) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.checks > 0 {
		c.checks--
		if c.checks == 0 {
			c.cancel()
		}
		return nil
	}
	return c.Context.Err()
}

// TestEndedContextsAbortOnlyWhereUpstreamChecks: upstream's operations do
// not look at an abort signal after their last abort checkpoint (Stat after
// lstat, BinaryReader.Info after fstat, ListDir of an empty directory after
// readdir, CreateTempFile after mkdtemp): a context that ends there does not
// fail them, also when the connection is lost meanwhile and must start again.
// Waiting for the connection is a checkpoint of its own (c96e368e2), also
// when it is started already.
func TestEndedContextsAbortOnlyWhereUpstreamChecks(t *testing.T) {
	env, connection := environment(t)
	mustDo(t, env.WriteFile(background(), "a.txt", []byte("a")))
	mustDo(t, env.CreateDir(background(), "empty", nil))
	if _, err := connection.Info(abortedContext()); remoteCode(err) != "aborted" {
		t.Errorf("Info with an ended context: %v, want aborted", err)
	}
	failures := map[string]int{}
	for range 30 {
		if _, err := env.Stat(newEndingContext(2), "a.txt"); err != nil {
			failures["Stat"]++
		}
		reader, err := env.OpenBinaryReader(background(), "a.txt", nil)
		mustDo(t, err)
		if _, err := reader.Info(newEndingContext(1)); err != nil {
			failures["BinaryReader.Info"]++
		}
		reader.Close()
		if infos, err := env.ListDir(newEndingContext(2), "empty"); err != nil || len(infos) != 0 {
			failures["ListDir"]++
		}
		if path, err := env.CreateTempFile(newEndingContext(2), nil); err != nil {
			failures["CreateTempFile"]++
		} else {
			mustDo(t, os.RemoveAll(filepath.Dir(path)))
		}
	}
	if len(failures) != 0 {
		t.Errorf("failed with an ended context (of 30 each): %v", failures)
	}
	// A context that ends while the daemon starts fails CreateTempDir, which
	// checks before it waits for the start and while it waits.
	fresh := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: newConnection(t), ID: "pi-env:test", Cwd: env.Cwd()})
	if dir, err := fresh.CreateTempDir(newEndingContext(1), ""); errorCode(err) != "aborted" {
		t.Errorf("CreateTempDir with a context that ended while the daemon started: %q, %v, want aborted", dir, err)
	}
	// The listing daemon exits when the handle of "exiting" is closed, after
	// readdir: ListDir starts it again for the remote's path rules.
	listing := NewConnection(ConnectionOptions{Command: []string{os.Args[0], listingDaemonArg, "linux"}})
	t.Cleanup(listing.Close)
	listingEnv := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: listing, ID: "pi-env:listing", Cwd: "/"})
	if infos, err := listingEnv.ListDir(newEndingContext(2), "exiting"); err != nil || len(infos) != 0 {
		t.Errorf("ListDir with the connection lost after readdir: %v, %v", infos, err)
	}
}

// TestWriteChecksForAbortsBetweenChunksAndAppendDoesNot: Node's writeFile
// checks its signal before each 512 KiB write, appendFile only before and
// after, so an append aborted midway still writes everything. The first
// check is the wait for the connection. The write is staged, so the abort
// leaves the file as it was; on a daemon without stagedWrite it leaves what was
// written so far, as Node's.
func TestWriteChecksForAbortsBetweenChunksAndAppendDoesNot(t *testing.T) {
	env, connection := environment(t)
	content := bytes.Repeat([]byte("0123456789abcdef"), 3*1024*1024/16)
	// The third check is the wait for the daemon's features.
	err := env.WriteFile(&expiringContext{Context: background(), checks: 3}, "w.bin", content)
	if errorCode(err) != "aborted" {
		t.Fatalf("staged write aborted midway: %v", err)
	}
	if info, err := os.Stat(filepath.Join(env.Cwd(), "w.bin")); !os.IsNotExist(err) {
		t.Fatalf("an aborted staged write left %v (%v), want no file", info, err)
	}
	withoutStagedWrite(t, connection)
	err = env.WriteFile(&expiringContext{Context: background(), checks: 3}, "w.bin", content)
	if errorCode(err) != "aborted" {
		t.Fatalf("write aborted midway: %v", err)
	}
	if info, err := os.Stat(filepath.Join(env.Cwd(), "w.bin")); err != nil || info.Size() != writeChunk {
		t.Fatalf("an aborted write wrote %d bytes, want %d (%v)", info.Size(), writeChunk, err)
	}
	err = env.AppendFile(&expiringContext{Context: background(), checks: 2}, "w.bin", content)
	if errorCode(err) != "aborted" {
		t.Fatalf("append aborted midway: %v", err)
	}
	if info, err := os.Stat(filepath.Join(env.Cwd(), "w.bin")); err != nil || info.Size() != int64(writeChunk+len(content)) {
		t.Fatalf("an aborted append left %d bytes, want %d (%v)", info.Size(), writeChunk+len(content), err)
	}
}
