package daemon

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fsyncdir (upstream 1e0cc0cc0): a directory is flushed; anything else fails
// at the open with the error the path's kind gives.
func TestFsyncDirFlushesOnlyDirectories(t *testing.T) {
	dir := t.TempDir()
	if _, fail := fsyncDirOp(dir); fail != nil {
		t.Fatalf("a directory: %s", fail.message)
	}
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0o444); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing")
	for _, c := range []struct{ path, code, message string }{
		// A read-only file answers ENOTDIR, not EPERM, on Windows too.
		{file, "ENOTDIR", "ENOTDIR: not a directory, open '" + file + "'"},
		{missing, "ENOENT", "ENOENT: no such file or directory, open '" + missing + "'"},
	} {
		_, fail := fsyncDirOp(c.path)
		if fail == nil {
			t.Fatalf("%s: flushed", c.path)
		}
		if fail.code != c.code || fail.message != c.message || fail.syscall != "open" || fail.path != c.path {
			t.Errorf("%s: %+v", c.path, *fail)
		}
	}
	if _, fail := fsyncDirOp(dir + "/a\x00b"); fail == nil || fail.syscall != "open" {
		t.Errorf("a NUL byte: %+v", fail)
	}
}

func TestFsyncDirRefusesAFIFOAtOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no FIFOs on Windows")
	}
	fifo := filepath.Join(t.TempDir(), "pipe")
	makeFIFO(t, fifo)
	// Opening the path without O_DIRECTORY would block on a FIFO.
	_, fail := fsyncDirOp(fifo)
	if fail == nil || fail.code != "ENOTDIR" || !strings.HasSuffix(fail.message, ", open '"+fifo+"'") {
		t.Fatalf("a FIFO: %+v", fail)
	}
}
