//go:build !windows

package env

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// Ported from upstream's packages/env/test/kept-terminal.test.ts
// (c4f758c56), which skips Windows: kept terminals need Unix.

// keptPlace is a test's runtime folders, under a short private TMPDIR: socket
// paths are at most 103 bytes on macOS.
type keptPlace struct {
	tmpdir string
	mu     sync.Mutex
	scopes map[string]bool
}

// newKeptPlace is a place under tmpdir ("" for a new one); its kept
// terminals are closed through the daemon and its folders removed after the
// test.
func newKeptPlace(t *testing.T, tmpdir string) *keptPlace {
	t.Helper()
	if tmpdir == "" {
		var err error
		tmpdir, err = os.MkdirTemp("/tmp", "pi-env-kept-")
		mustDo(t, err)
	}
	place := &keptPlace{tmpdir: tmpdir, scopes: map[string]bool{}}
	t.Cleanup(func() {
		connection := NewConnection(ConnectionOptions{Command: []string{"/usr/bin/env", "TMPDIR=" + place.tmpdir, testDaemon}})
		place.mu.Lock()
		for scope := range place.scopes {
			terminals, _ := ListTerminals(background(), connection, scope)
			for _, terminal := range terminals {
				_ = CloseTerminal(background(), connection, scope, terminal.ID)
			}
		}
		place.mu.Unlock()
		connection.Close()
		os.RemoveAll(place.tmpdir)
	})
	return place
}

// connectTo is a daemon whose kept terminals live under place.
func connectTo(t *testing.T, place *keptPlace) *Connection {
	connection := NewConnection(ConnectionOptions{Command: []string{"/usr/bin/env", "TMPDIR=" + place.tmpdir, testDaemon}})
	t.Cleanup(connection.Close)
	return connection
}

func keptOptions(place *keptPlace, scope string, argv []string, onData func([]byte, int64), tag any) TerminalOptions {
	place.mu.Lock()
	place.scopes[scope] = true
	place.mu.Unlock()
	return TerminalOptions{
		Cwd: place.tmpdir, Argv: argv, Env: map[string]string{"PS1": "$ ", "TERM": "xterm-256color"},
		Cols: 80, Rows: 24, Keep: &TerminalKeep{Scope: scope, Tag: tag}, OnData: onData,
	}
}

func ignoreData([]byte, int64) {}

// until reads until done, 250 tries 20 ms apart.
func until[T any](t *testing.T, read func() T, done func(T) bool) T {
	t.Helper()
	for range 250 {
		value := read()
		if done(value) {
			return value
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out")
	panic("unreachable")
}

func list(t *testing.T, connection *Connection, scope string) []KeptTerminal {
	t.Helper()
	terminals, err := ListTerminals(background(), connection, scope)
	mustDo(t, err)
	return terminals
}

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

func (c *collector) text() string { return string(c.bytes()) }

func TestKeptTerminalsKeepRunningWhenTheConnectionEnds(t *testing.T) {
	place := newKeptPlace(t, "")
	first := connectTo(t, place)
	output := &collector{}
	terminal, err := OpenTerminal(background(), first, keptOptions(place, "s", []string{"/bin/sh", "-c", "echo first; sleep 1; echo second; exec sleep 100"}, output.onTerminal, map[string]any{"name": "t1"}))
	mustDo(t, err)
	if !regexp.MustCompile(`^[a-z2-7]{12}$`).MatchString(terminal.Kept) {
		t.Fatalf("kept %q", terminal.Kept)
	}
	output.waitFor(t, "first")
	if offset := output.firstOffset(); offset != 0 {
		t.Fatalf("first offset %d", offset)
	}
	seen := int64(len(output.bytes()))
	first.Close()
	if _, err := waitTerminal(t, terminal); !errors.As(err, new(*RemoteError)) {
		t.Fatalf("the attachment of a closed connection: %v", err)
	}

	second := connectTo(t, place)
	listed := until(t, func() []KeptTerminal { return list(t, second, "s") }, func(terminals []KeptTerminal) bool {
		return len(terminals) > 0 && terminals[0].End > seen
	})[0]
	if listed.ID != terminal.Kept || listed.PID != terminal.PID || string(listed.Tag) != `{"name":"t1"}` ||
		listed.Cols != 80 || listed.Rows != 24 || listed.ExitCode != nil {
		t.Fatalf("listed %+v (tag %s)", listed, listed.Tag)
	}
	if listed.StartedAt <= time.Now().UnixMilli()-60_000 {
		t.Fatalf("started at %d", listed.StartedAt)
	}

	missed := &collector{}
	attached, err := AttachTerminal(background(), second, AttachTerminalOptions{Scope: "s", ID: terminal.Kept, From: seen, OnData: missed.onTerminal})
	mustDo(t, err)
	if attached.Kept != terminal.Kept {
		t.Fatalf("attached kept %q", attached.Kept)
	}
	if a := attached.Attached; a == nil || a.From != seen || a.Skipped != 0 || a.Cols != 80 || a.Rows != 24 {
		t.Fatalf("attached %+v", a)
	}
	// What was printed while detached is replay: the end at the attach is
	// after it.
	if attached.Attached.End < listed.End {
		t.Fatalf("attached at end %d before the listed end %d", attached.Attached.End, listed.End)
	}
	missed.waitFor(t, "second")
	if offset := missed.firstOffset(); offset != seen {
		t.Fatalf("first missed offset %d, want %d", offset, seen)
	}
	if strings.Contains(missed.text(), "first") {
		t.Fatalf("missed %q", missed.text())
	}

	all := &collector{}
	replay, err := AttachTerminal(background(), second, AttachTerminalOptions{Scope: "s", ID: terminal.Kept, OnData: all.onTerminal})
	mustDo(t, err)
	all.waitFor(t, "second")
	if want := output.text()[:seen] + missed.text(); all.text() != want {
		t.Fatalf("replay %q, want %q", all.text(), want)
	}
	attached.Detach()
	replay.Detach()
	if _, err := waitTerminal(t, attached); errorCode(err) != "aborted" {
		t.Fatalf("detached: %v", err)
	}
	if terminals := list(t, second, "s"); len(terminals) != 1 || terminals[0].ExitCode != nil {
		t.Fatalf("after detaching: %+v", terminals)
	}
}

func TestKeptTerminalsReportWhatAnOffsetBeforeTheKeptOutputSkipped(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	const size = 5_000_000
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"/bin/sh", "-c", "head -c " + strconv.Itoa(size) + ` /dev/zero | tr '\0' x; exec sleep 100`}, ignoreData, nil))
	mustDo(t, err)
	until(t, func() []KeptTerminal { return list(t, connection, "s") }, func(terminals []KeptTerminal) bool {
		return len(terminals) > 0 && terminals[0].End == size
	})
	const kept = 4 * 1024 * 1024
	output := &collector{}
	attached, err := AttachTerminal(background(), connection, AttachTerminalOptions{Scope: "s", ID: terminal.Kept, OnData: output.onTerminal})
	mustDo(t, err)
	if want := (TerminalAttached{From: size - kept, Skipped: size - kept, Cols: 80, Rows: 24, End: size}); attached.Attached == nil || *attached.Attached != want {
		t.Fatalf("attached %+v, want %+v", attached.Attached, want)
	}
	until(t, func() int { return len(output.bytes()) }, func(length int) bool { return length == kept })
	if offset := output.firstOffset(); offset != size-kept {
		t.Fatalf("first offset %d", offset)
	}
}

func TestKeptTerminalsDeliverToSeveralAttachmentsAndTakeInputThroughAny(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	opened := &collector{}
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"/bin/sh"}, opened.onTerminal, nil))
	mustDo(t, err)
	other := connectTo(t, place)
	attached := &collector{}
	attachment, err := AttachTerminal(background(), other, AttachTerminalOptions{Scope: "s", ID: terminal.Kept, OnData: attached.onTerminal})
	mustDo(t, err)
	attachment.Write([]byte("echo HELLO-$((6 * 7))\n"))
	opened.waitFor(t, "HELLO-42")
	attached.waitFor(t, "HELLO-42")
	attachment.Resize(100, 30)
	attachment.Write([]byte("stty size\n"))
	opened.waitFor(t, "30 100")
	if terminals := list(t, connection, "s"); len(terminals) != 1 || terminals[0].Cols != 100 || terminals[0].Rows != 30 {
		t.Fatalf("listed %+v", terminals)
	}
	terminal.Write([]byte("exit 3\n"))
	if code, err := waitTerminal(t, terminal); err != nil || code != 3 {
		t.Fatalf("exit %d, %v", code, err)
	}
	if code, err := waitTerminal(t, attachment); err != nil || code != 3 {
		t.Fatalf("attachment's exit %d, %v", code, err)
	}
	if attached.text() != opened.text() {
		t.Fatalf("attached %q, opened %q", attached.text(), opened.text())
	}
}

func TestKeptTerminalsReportTheForegroundJob(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	output := &collector{}
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"/bin/sh", "-i"}, output.onTerminal, nil))
	mustDo(t, err)
	terminal.Write([]byte("echo READY\n"))
	output.waitFor(t, "READY")
	if foreground, err := terminal.Foreground(background()); err != nil || foreground != (TerminalForeground{Kind: ForegroundProgram}) {
		t.Fatalf("foreground at the prompt: %+v, %v", foreground, err)
	}
	terminal.Write([]byte("sleep 100\n"))
	named := runtime.GOOS == "darwin" || runtime.GOOS == "linux"
	foreground := until(t, func() TerminalForeground {
		foreground, _ := terminal.Foreground(background())
		return foreground
	}, func(front TerminalForeground) bool {
		return front.Kind == ForegroundJob && (!named || front.Name == "sleep")
	})
	if foreground.PID == terminal.PID {
		t.Fatalf("foreground %+v is the program", foreground)
	}
}

func TestKeptTerminalsKeepAnEndedProgramsExitCodeAndOutputUntilClosed(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"/bin/sh", "-c", "echo bye; exit 7"}, ignoreData, nil))
	mustDo(t, err)
	if code, err := waitTerminal(t, terminal); err != nil || code != 7 {
		t.Fatalf("exit %d, %v", code, err)
	}
	if _, err := terminal.Foreground(background()); errorCode(err) != "EBADF" {
		t.Fatalf("foreground of an ended terminal: %v", err)
	}
	terminals := list(t, connection, "s")
	if len(terminals) != 1 || terminals[0].ID != terminal.Kept || terminals[0].ExitCode == nil || *terminals[0].ExitCode != 7 || terminals[0].End <= 0 {
		t.Fatalf("listed %+v", terminals)
	}

	output := &collector{}
	attached, err := AttachTerminal(background(), connection, AttachTerminalOptions{Scope: "s", ID: terminal.Kept, OnData: output.onTerminal})
	mustDo(t, err)
	if code, err := waitTerminal(t, attached); err != nil || code != 7 {
		t.Fatalf("attachment's exit %d, %v", code, err)
	}
	if output.text() != "bye\r\n" {
		t.Fatalf("replay %q", output.text())
	}

	mustDo(t, CloseTerminal(background(), connection, "s", terminal.Kept))
	if terminals := list(t, connection, "s"); len(terminals) != 0 {
		t.Fatalf("after close: %+v", terminals)
	}
	if _, err := AttachTerminal(background(), connection, AttachTerminalOptions{Scope: "s", ID: terminal.Kept, OnData: ignoreData}); errorCode(err) != "ENOENT" {
		t.Fatalf("attach to a closed terminal: %v", err)
	}
	if err := CloseTerminal(background(), connection, "s", terminal.Kept); errorCode(err) != "ENOENT" {
		t.Fatalf("close a closed terminal: %v", err)
	}
}

// holderPID is the pid of the holder of the scope's only terminal, from its
// metadata file.
func holderPID(t *testing.T, place *keptPlace, id string) int {
	t.Helper()
	folder := filepath.Join(place.tmpdir, "pi-env-"+strconv.Itoa(os.Getuid()))
	scopes, err := os.ReadDir(folder)
	mustDo(t, err)
	data, err := os.ReadFile(filepath.Join(folder, scopes[0].Name(), id+".json"))
	mustDo(t, err)
	var metadata struct {
		Holder int `json:"holder"`
	}
	mustDo(t, json.Unmarshal(data, &metadata))
	return metadata.Holder
}

// heldTerminals counts the pseudo-terminal masters process pid holds open.
func heldTerminals(t *testing.T, pid int) int {
	t.Helper()
	fds := "/proc/" + strconv.Itoa(pid) + "/fd"
	entries, err := os.ReadDir(fds)
	mustDo(t, err)
	held := 0
	for _, entry := range entries {
		if target, err := os.Readlink(filepath.Join(fds, entry.Name())); err == nil && target == "/dev/ptmx" {
			held++
		}
	}
	return held
}

// Upstream 60d7d03d7: once the program ended only replay is needed, so the
// holder lets go of the pseudo-terminal; its output and exit code stay.
func TestKeptTerminalsReleaseThePseudoTerminalOnceTheProgramEnded(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("reads the holder's descriptors from /proc")
	}
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"/bin/sh", "-c", "read line; echo bye; exit 7"}, ignoreData, nil))
	mustDo(t, err)
	holder := holderPID(t, place, terminal.Kept)
	if held := heldTerminals(t, holder); held != 1 {
		t.Fatalf("the holder of a running program holds %d terminals, want 1", held)
	}
	terminal.Write([]byte("\n"))
	if code, err := waitTerminal(t, terminal); err != nil || code != 7 {
		t.Fatalf("exit %d, %v", code, err)
	}
	until(t, func() int { return heldTerminals(t, holder) }, func(held int) bool { return held == 0 })
	if _, err := terminal.Foreground(background()); errorCode(err) != "EBADF" {
		t.Fatalf("foreground of an ended terminal: %v", err)
	}
	output := &collector{}
	attached, err := AttachTerminal(background(), connection, AttachTerminalOptions{Scope: "s", ID: terminal.Kept, OnData: output.onTerminal})
	mustDo(t, err)
	// Input and a resize after the end are ignored.
	attached.Write([]byte("ignored\n"))
	attached.Resize(100, 30)
	if code, err := waitTerminal(t, attached); err != nil || code != 7 {
		t.Fatalf("attachment's exit %d, %v", code, err)
	}
	if !strings.HasSuffix(output.text(), "bye\r\n") {
		t.Fatalf("replay %q", output.text())
	}
	if terminals := list(t, connection, "s"); len(terminals) != 1 || terminals[0].Cols != 80 || terminals[0].ExitCode == nil || *terminals[0].ExitCode != 7 {
		t.Fatalf("listed %+v", terminals)
	}
}

func TestKeptTerminalsCloseKillsTheProgramAndItsBackgroundJobs(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	output := &collector{}
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"/bin/sh", "-i"}, output.onTerminal, nil))
	mustDo(t, err)
	terminal.Write([]byte("sleep 100 & echo JOB=$!\n"))
	output.waitFor(t, "\n")
	jobPattern := regexp.MustCompile(`JOB=(\d+)`)
	match := until(t, func() []string { return jobPattern.FindStringSubmatch(output.text()) }, func(match []string) bool { return match != nil })
	job, _ := strconv.Atoi(match[1])
	if !alive(job) {
		t.Fatalf("job %d is not running", job)
	}
	terminal.Close()
	if code, err := waitTerminal(t, terminal); err != nil || code != 137 {
		t.Fatalf("exit %d, %v", code, err)
	}
	until(t, func() bool { return alive(job) || alive(terminal.PID) }, func(running bool) bool { return !running })
	if terminals := list(t, connection, "s"); len(terminals) != 0 {
		t.Fatalf("after close: %+v", terminals)
	}
}

func TestKeptTerminalsRemoveAScopeFolderOnlyAfterItsLastCloseEvenAsAnotherDaemonOpensInIt(t *testing.T) {
	place := newKeptPlace(t, "")
	first := connectTo(t, place)
	second := connectTo(t, place)
	root := filepath.Join(place.tmpdir, "pi-env-"+strconv.Itoa(os.Getuid()))
	open := func(connection *Connection) (*RemoteTerminal, error) {
		return OpenTerminal(background(), connection, keptOptions(place, "s", []string{"/bin/sh"}, ignoreData, nil))
	}
	ids := func(connection *Connection) []string {
		var ids []string
		for _, terminal := range list(t, connection, "s") {
			ids = append(ids, terminal.ID)
		}
		return ids
	}
	active, err := open(first)
	mustDo(t, err)
	next, err := open(second)
	mustDo(t, err)
	mustDo(t, CloseTerminal(background(), first, "s", active.Kept))
	if got := ids(first); !slices.Equal(got, []string{next.Kept}) {
		t.Fatalf("listed %v, want [%s]", got, next.Kept)
	}
	// An open racing the close of the scope's last terminal.
	var last *RemoteTerminal
	var openErr, closeErr error
	var wg sync.WaitGroup
	wg.Go(func() { last, openErr = open(first) })
	wg.Go(func() { closeErr = CloseTerminal(background(), second, "s", next.Kept) })
	wg.Wait()
	mustDo(t, openErr)
	mustDo(t, closeErr)
	if got := ids(second); !slices.Equal(got, []string{last.Kept}) {
		t.Fatalf("listed %v, want [%s]", got, last.Kept)
	}
	mustDo(t, CloseTerminal(background(), first, "s", last.Kept))
	entries, err := os.ReadDir(root)
	mustDo(t, err)
	if len(entries) != 0 {
		t.Fatalf("%s still holds %v", root, entries)
	}
}

func TestKeptTerminalsKeepScopesApart(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "a", []string{"sleep", "100"}, ignoreData, nil))
	mustDo(t, err)
	if terminals := list(t, connection, "b"); len(terminals) != 0 {
		t.Fatalf("scope b lists %+v", terminals)
	}
	if terminals := list(t, connection, "a"); len(terminals) != 1 || terminals[0].ID != terminal.Kept {
		t.Fatalf("scope a lists %+v", terminals)
	}
	if _, err := AttachTerminal(background(), connection, AttachTerminalOptions{Scope: "b", ID: terminal.Kept, OnData: ignoreData}); errorCode(err) != "ENOENT" {
		t.Fatalf("attach in another scope: %v", err)
	}
	if err := CloseTerminal(background(), connection, "b", terminal.Kept); errorCode(err) != "ENOENT" {
		t.Fatalf("close in another scope: %v", err)
	}
}

func TestKeptTerminalsDropATerminalWhoseHolderWasKilled(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"sleep", "100"}, ignoreData, nil))
	mustDo(t, err)
	folder := filepath.Join(place.tmpdir, "pi-env-"+strconv.Itoa(os.Getuid()))
	scopes, err := os.ReadDir(folder)
	mustDo(t, err)
	scopeFolder := filepath.Join(folder, scopes[0].Name())
	data, err := os.ReadFile(filepath.Join(scopeFolder, terminal.Kept+".json"))
	mustDo(t, err)
	var metadata struct {
		Holder int    `json:"holder"`
		PID    int    `json:"pid"`
		Scope  string `json:"scope"`
	}
	mustDo(t, json.Unmarshal(data, &metadata))
	if metadata.PID != terminal.PID || metadata.Scope != "s" {
		t.Fatalf("metadata %s", data)
	}
	mustDo(t, syscall.Kill(metadata.Holder, syscall.SIGKILL))
	if _, err := waitTerminal(t, terminal); errorCode(err) != "ECONNRESET" {
		t.Fatalf("attachment of a killed holder: %v", err)
	}
	// The orphaned program, by its pid.
	if alive(terminal.PID) {
		_ = syscall.Kill(terminal.PID, syscall.SIGKILL)
	}
	if terminals := list(t, connection, "s"); len(terminals) != 0 {
		t.Fatalf("listed %+v", terminals)
	}
	if _, err := os.Stat(filepath.Join(scopeFolder, terminal.Kept+".sock")); !os.IsNotExist(err) {
		t.Fatalf("the socket is still there: %v", err)
	}
}

func TestKeptTerminalsPutTheirSocketBackWhenACleanerRemovedTheRuntimeFolder(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"sleep", "100"}, ignoreData, nil))
	mustDo(t, err)
	folder := filepath.Join(place.tmpdir, "pi-env-"+strconv.Itoa(os.Getuid()))
	mustDo(t, os.RemoveAll(folder))
	if terminals := list(t, connection, "s"); len(terminals) != 0 {
		t.Fatalf("listed %+v", terminals)
	}
	// The holder looks every five seconds.
	time.Sleep(6 * time.Second)
	if terminals := list(t, connection, "s"); len(terminals) != 1 || terminals[0].ID != terminal.Kept {
		t.Fatalf("listed %+v", terminals)
	}
	scopes, err := os.ReadDir(folder)
	mustDo(t, err)
	if _, err := os.Stat(filepath.Join(folder, scopes[0].Name(), terminal.Kept+".json")); err != nil {
		t.Fatal(err)
	}
}

// Upstream 4414d73c2: the holder's 5 s check also puts its metadata back
// when only that was removed.
func TestKeptTerminalsPutTheirMetadataBackWhenACleanerRemovedIt(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	terminal, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"sleep", "100"}, ignoreData, nil))
	mustDo(t, err)
	folder := filepath.Join(place.tmpdir, "pi-env-"+strconv.Itoa(os.Getuid()))
	scopes, err := os.ReadDir(folder)
	mustDo(t, err)
	metadata := filepath.Join(folder, scopes[0].Name(), terminal.Kept+".json")
	mustDo(t, os.Remove(metadata))
	// The holder looks every five seconds.
	time.Sleep(6 * time.Second)
	if _, err := os.Stat(metadata); err != nil {
		t.Fatal(err)
	}
	if terminals := list(t, connection, "s"); len(terminals) != 1 || terminals[0].ID != terminal.Kept {
		t.Fatalf("listed %+v", terminals)
	}
}

func TestKeptTerminalsFailToOpenInAMissingDirectoryLeavingNothingBehind(t *testing.T) {
	place := newKeptPlace(t, "")
	connection := connectTo(t, place)
	options := keptOptions(place, "s", []string{"true"}, ignoreData, nil)
	options.Cwd = filepath.Join(place.tmpdir, "missing")
	if _, err := OpenTerminal(background(), connection, options); errorCode(err) != "spawn_error" {
		t.Fatalf("open in a missing directory: %v", err)
	}
	if terminals := list(t, connection, "s"); len(terminals) != 0 {
		t.Fatalf("listed %+v", terminals)
	}
}

func TestKeptTerminalsLiveInMacOSsPerUserTemporaryFolderWhenTMPDIRIsTooLong(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only: elsewhere a TMPDIR that is too long is refused")
	}
	// A Nix shell's TMPDIR, long enough that the holders' socket paths below
	// it would not fit in 103 bytes.
	long := func() *keptPlace {
		tmpdir, err := os.MkdirTemp("/tmp", "pi-env-kept-"+strings.Repeat("x", 50)+"-")
		mustDo(t, err)
		return newKeptPlace(t, tmpdir)
	}
	place := long()
	scope := "long-" + strconv.FormatInt(time.Now().UnixMilli(), 10)
	output := &collector{}
	argv := []string{"sh", "-c", "echo ready; exec sleep 100"}
	terminal, err := OpenTerminal(background(), connectTo(t, place), keptOptions(place, scope, argv, output.onTerminal, nil))
	mustDo(t, err)
	output.waitFor(t, "ready")
	entries, err := os.ReadDir(place.tmpdir)
	mustDo(t, err)
	if len(entries) != 0 {
		t.Fatalf("files below the long TMPDIR: %v", entries)
	}
	userTemp, err := exec.Command("/usr/bin/getconf", "DARWIN_USER_TEMP_DIR").Output()
	mustDo(t, err)
	sockets, err := filepath.Glob(filepath.Join(strings.TrimSpace(string(userTemp)), "pi-env-"+strconv.Itoa(os.Getuid()), "*", terminal.Kept+".sock"))
	mustDo(t, err)
	if len(sockets) != 1 {
		t.Fatalf("sockets in the per-user temporary folder: %v", sockets)
	}
	// A daemon with another TMPDIR finds it, also one too long: both go to
	// the same folder.
	other := long()
	other.scopes[scope] = true
	elsewhere := connectTo(t, other)
	if terminals := list(t, elsewhere, scope); len(terminals) != 1 || terminals[0].ID != terminal.Kept {
		t.Fatalf("listed %+v, want %s", terminals, terminal.Kept)
	}
	replay := &collector{}
	attached, err := AttachTerminal(background(), elsewhere, AttachTerminalOptions{Scope: scope, ID: terminal.Kept, OnData: replay.onTerminal})
	mustDo(t, err)
	replay.waitFor(t, "ready")
	attached.Detach()
}

func TestKeptTerminalsRefuseAnOpenRuntimeFolderAndSocketPathsThatAreTooLong(t *testing.T) {
	place := newKeptPlace(t, "")
	mustDo(t, os.Mkdir(filepath.Join(place.tmpdir, "pi-env-"+strconv.Itoa(os.Getuid())), 0o755))
	mustDo(t, os.Chmod(filepath.Join(place.tmpdir, "pi-env-"+strconv.Itoa(os.Getuid())), 0o755))
	connection := connectTo(t, place)
	if _, err := ListTerminals(background(), connection, "s"); errorCode(err) != "EACCES" {
		t.Fatalf("list in an open runtime folder: %v", err)
	}
	if _, err := OpenTerminal(background(), connection, keptOptions(place, "s", []string{"true"}, ignoreData, nil)); errorCode(err) != "EACCES" {
		t.Fatalf("open in an open runtime folder: %v", err)
	}

	// macOS goes to its per-user temporary folder instead (the test above).
	if runtime.GOOS == "darwin" {
		return
	}
	long := newKeptPlace(t, "")
	deep := filepath.Join(long.tmpdir, strings.Repeat("d", 100))
	mustDo(t, os.Mkdir(deep, 0o700))
	far := connectTo(t, &keptPlace{tmpdir: deep, scopes: map[string]bool{}})
	if _, err := OpenTerminal(background(), far, keptOptions(long, "s", []string{"true"}, ignoreData, nil)); errorCode(err) != "ENAMETOOLONG" {
		t.Fatalf("open with a socket path that is too long: %v", err)
	}
}

func TestKeptTerminalsReportDaemonsWithoutThemAsNotSupported(t *testing.T) {
	connection := NewConnection(ConnectionOptions{Command: []string{os.Args[0], oldDaemonArg}})
	t.Cleanup(connection.Close)
	if _, err := ListTerminals(background(), connection, "s"); errorCode(err) != "not_supported" {
		t.Fatalf("list: %v", err)
	}
	if _, err := AttachTerminal(background(), connection, AttachTerminalOptions{Scope: "s", ID: "aaaaaaaaaaaa", OnData: ignoreData}); errorCode(err) != "not_supported" {
		t.Fatalf("attach: %v", err)
	}
	if _, err := OpenTerminal(background(), connection, TerminalOptions{Cwd: "/", Cols: 80, Rows: 24, Keep: &TerminalKeep{Scope: "s"}, OnData: ignoreData}); errorCode(err) != "not_supported" {
		t.Fatalf("open: %v", err)
	}
	if err := CloseTerminal(background(), connection, "s", "aaaaaaaaaaaa"); errorCode(err) != "not_supported" {
		t.Fatalf("close: %v", err)
	}
}

// TestKeptTerminalsSendUpstreamsFrames runs testdata/wire/kept/capture.mts's
// scenario: the frames must be those upstream's openTerminal (with keep),
// attachTerminal, listTerminals, closeTerminal, close() and detach() send,
// byte for byte (see wire_test.go).
func TestKeptTerminalsSendUpstreamsFrames(t *testing.T) {
	data, err := os.ReadFile("testdata/wire/kept/frames.json")
	mustDo(t, err)
	var golden struct {
		Frames []wireFrame `json:"frames"`
	}
	mustDo(t, json.Unmarshal(data, &golden))
	if len(golden.Frames) == 0 {
		t.Fatal("testdata/wire/kept/frames.json has no frames; recapture it with capture.mts")
	}
	place := newKeptPlace(t, "")
	place.scopes["w"] = true
	root, err := filepath.EvalSymlinks(place.tmpdir)
	mustDo(t, err)
	record := filepath.Join(tempDir(t, "pi-env-wire-record-"), "record.bin")
	connection := NewConnection(ConnectionOptions{Command: []string{"/usr/bin/env", "TMPDIR=" + root, "sh", "-c", `r=$0 d=$1; shift; tee "$r" | exec "$d" "$@"`, record, testDaemon}})
	defer connection.Close()
	ctx := background()
	info, err := connection.Info(ctx)
	mustDo(t, err)
	terminal, err := OpenTerminal(ctx, connection, TerminalOptions{
		Cwd: root, Argv: []string{"sh", "-c", "read x; exit 0"}, Env: map[string]string{"TERM": "xterm"},
		InheritEnv: new(true), Cols: 80, Rows: 24, Keep: &TerminalKeep{Scope: "w", Tag: map[string]int{"n": 1}}, OnData: ignoreData,
	})
	mustDo(t, err)
	terminal.Resize(100, 30)
	_, err = terminal.Foreground(ctx)
	mustDo(t, err)
	terminal.Write([]byte("ok\n"))
	_, err = waitTerminal(t, terminal)
	mustDo(t, err)
	_, err = ListTerminals(ctx, connection, "w")
	mustDo(t, err)
	attached, err := AttachTerminal(ctx, connection, AttachTerminalOptions{Scope: "w", ID: terminal.Kept, From: 1, OnData: ignoreData})
	mustDo(t, err)
	_, err = waitTerminal(t, attached)
	mustDo(t, err)
	closed, err := OpenTerminal(ctx, connection, TerminalOptions{Cwd: root, Argv: []string{"sleep", "5"}, Cols: 80, Rows: 24, Keep: &TerminalKeep{Scope: "w"}, OnData: ignoreData})
	mustDo(t, err)
	closed.Close()
	_, err = waitTerminal(t, closed)
	mustDo(t, err)
	detached, err := OpenTerminal(ctx, connection, TerminalOptions{Cwd: root, Argv: []string{"sleep", "5"}, Cols: 80, Rows: 24, Keep: &TerminalKeep{Scope: "w"}, OnData: ignoreData})
	mustDo(t, err)
	detached.Detach()
	_, _ = waitTerminal(t, detached)
	mustDo(t, CloseTerminal(ctx, connection, "w", detached.Kept))
	mustDo(t, CloseTerminal(ctx, connection, "w", terminal.Kept))
	connection.Close()

	stream, err := os.ReadFile(record)
	mustDo(t, err)
	frames := readWireFrames(stream, root, info.Tmpdir)
	keptID := regexp.MustCompile(`"id":"[a-z2-7]{12}"`)
	for i := range frames {
		frames[i].JSON = keptID.ReplaceAllString(frames[i].JSON, `"id":"<kept>"`)
	}
	for i := 0; i < max(len(frames), len(golden.Frames)); i++ {
		switch {
		case i >= len(frames):
			t.Fatalf("frame %d missing: upstream sends %+v", i, golden.Frames[i])
		case i >= len(golden.Frames):
			t.Fatalf("frame %d is extra: %+v", i, frames[i])
		case frames[i] != golden.Frames[i]:
			t.Fatalf("frame %d:\n got %+v\nwant %+v", i, frames[i], golden.Frames[i])
		}
	}
}
