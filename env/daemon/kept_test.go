//go:build darwin || linux

package daemon

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Ported from upstream's unit tests in packages/env/daemon/src/kept/
// (holder.rs, place.rs; c4f758c56).

func TestTheRingKeepsTheLastBytesAtTheirOffsets(t *testing.T) {
	var r ring
	r.push(bytes.Repeat([]byte{1}, ringBytes-2))
	r.push([]byte{2, 3, 4, 5})
	if r.start != 2 || r.end() != ringBytes+2 {
		t.Fatalf("start %d end %d, want 2 and %d", r.start, r.end(), ringBytes+2)
	}
	if got := r.read(ringBytes - 2); !bytes.Equal(got, []byte{2, 3, 4, 5}) {
		t.Fatalf("tail %v", got)
	}
	if got := r.read(r.start); len(got) != outputChunk {
		t.Fatalf("read %d bytes from the start, want %d", len(got), outputChunk)
	}
	// Beyond upstream's case: a push larger than the ring keeps its end, and
	// reads across the wrap keep the order.
	r.push(append(bytes.Repeat([]byte{6}, ringBytes), 7, 8))
	if r.start != 2*ringBytes+4-ringBytes || r.end() != 2*ringBytes+4 {
		t.Fatalf("start %d end %d after a large push", r.start, r.end())
	}
	if got := r.read(r.end() - 3); !bytes.Equal(got, []byte{6, 7, 8}) {
		t.Fatalf("across the wrap %v", got)
	}
}

func TestIDsAreShortAndNameNoPath(t *testing.T) {
	id := newTerminalID()
	if !validTerminalID(id) {
		t.Fatalf("%q is not valid", id)
	}
	if validTerminalID("../aaaaaaaaaa") || validTerminalID("aaaaaaaaaaa") {
		t.Fatal("a path or a short id is valid")
	}
	if newTerminalID() == id {
		t.Fatal("two ids are the same")
	}
}

func TestScopeNamesAreStableHex(t *testing.T) {
	if scopeName("a") != scopeName("a") || scopeName("a") == scopeName("b") || len(scopeName("a")) != scopeNameLength {
		t.Fatalf("%q %q", scopeName("a"), scopeName("b"))
	}
	// SHA-256 of "a".
	if scopeName("a") != "ca978112ca1b" {
		t.Fatalf("scope name %q", scopeName("a"))
	}
}

// runHolder runs `pi-env hold <folder> <id>` of the test daemon under tmpdir
// with request on stdin, and returns its first line; the holder is killed
// after it answered.
func runHolder(t *testing.T, tmpdir, folder, id, request string) (string, int) {
	t.Helper()
	cmd := exec.Command(goDaemon, "hold", folder, id)
	cmd.Env = append(os.Environ(), "TMPDIR="+tmpdir)
	cmd.Stdin = strings.NewReader(request)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, _ := bufio.NewReader(stdout).ReadString('\n')
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	return line, cmd.ProcessState.ExitCode()
}

// Upstream 60d7d03d7: the holder refuses an id that could name a path
// outside its folder before reading its request.
func TestTheHolderRefusesAnInvalidID(t *testing.T) {
	line, code := runHolder(t, t.TempDir(), t.TempDir(), "../aaaaaaaaa", "")
	if line != "" || code != 2 {
		t.Fatalf("answered %q with status %d, want nothing and 2", line, code)
	}
}

// Upstream 60d7d03d7: the holder binds only in its scope's folder, which it
// creates itself.
func TestTheHolderBindsOnlyInItsScopesFolder(t *testing.T) {
	tmpdir := t.TempDir()
	elsewhere := filepath.Join(tmpdir, "elsewhere")
	if err := os.Mkdir(elsewhere, 0o700); err != nil {
		t.Fatal(err)
	}
	request := `{"op":"pty","argv":["true"],"cwd":"/","cols":80,"rows":24,"keep":{"scope":"s"}}`
	line, _ := runHolder(t, tmpdir, elsewhere, newTerminalID(), request)
	want := `{"error":{"code":"EINVAL","message":"wrong folder for the terminal's scope"}}` + "\n"
	if line != want {
		t.Fatalf("answered %q, want %q", line, want)
	}
}

// Rust compares the holder's folder with its scope's as Paths, component by
// component (holder.rs at 60d7d03d7), so a folder spelled with a trailing or
// doubled separator, or a "." component, is still the scope's.
func TestTheHolderTakesItsScopesFolderInAnySpelling(t *testing.T) {
	request := `{"op":"pty","argv":["true"],"cwd":"/","cols":80,"rows":24,"keep":{"scope":"s"}}`
	runtime := "pi-env-" + strconv.Itoa(os.Getuid())
	for _, spell := range []func(tmpdir string) string{
		func(tmpdir string) string { return tmpdir + "/" + runtime + "/" + scopeName("s") + "/" },
		func(tmpdir string) string { return tmpdir + "//" + runtime + "/./" + scopeName("s") },
	} {
		// Short, so the misspelled socket path stays under sun_path's limit.
		tmpdir, err := os.MkdirTemp("/tmp", "pk")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(tmpdir) })
		folder := spell(tmpdir)
		line, _ := runHolder(t, tmpdir, folder, newTerminalID(), request)
		if !strings.HasPrefix(line, `{"pid":`) {
			t.Errorf("holder in %q answered %q, want a pid", folder, line)
		}
	}
}

// Upstream 4414d73c2: a metadata write that fails because the scope's
// folder is gone (the last holder of the scope removed it just then, or a
// cleaner of temporary files did) claims the folder again and writes once
// more, unless the terminal is being closed.
func TestTheHoldersMetadataWriteClaimsItsFolderAgain(t *testing.T) {
	// In /tmp, so the paths fit whatever TMPDIR is: on macOS the runtime
	// folder, removed below, would otherwise be the user's own.
	tmpdir, err := os.MkdirTemp("/tmp", "pm")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmpdir) })
	t.Setenv("TMPDIR", tmpdir)
	for _, closing := range []bool{false, true} {
		h := &holder{folder: scopePath("s"), id: newTerminalID(), scope: "s", closing: closing, changed: make(chan struct{})}
		h.mu.Lock()
		h.writeMetadata()
		h.mu.Unlock()
		_, err := os.Stat(metadataPath(h.folder, h.id))
		if closing != errors.Is(err, fs.ErrNotExist) {
			t.Errorf("closing %v: the metadata after the write: %v", closing, err)
		}
		if err := os.RemoveAll(filepath.Dir(h.folder)); err != nil {
			t.Fatal(err)
		}
	}
}

// Upstream 4414d73c2: a holder that took no request (its stdin closed before
// the daemon wrote it) and reported nothing fails the start with this
// spawn_error, not the write's error. The stand-in holder exits at once
// without reading; the request is larger than a pipe's buffer, so writing it
// fails (EPIPE) however the two race.
func TestAHolderThatTookNoRequestFailsTheStart(t *testing.T) {
	program, err := exec.LookPath("true")
	if err != nil {
		t.Skip("needs true")
	}
	defer func(executable func() (string, error)) { holderExecutable = executable }(holderExecutable)
	holderExecutable = func() (string, error) { return program, nil }
	request := object{"op": "pty", "padding": strings.Repeat("x", 1<<20)}
	fail := startHolder(t.TempDir(), newTerminalID(), request)
	if fail == nil || fail.code != "spawn_error" || fail.message != "the kept terminal's holder took no request" {
		t.Fatalf("start: %+v", fail)
	}
}
