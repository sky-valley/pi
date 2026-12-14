package coding

import (
	"context"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/sky-valley/pi/agent"
)

// Tool paths with Unicode spaces (upstream ERNDL-1783, tools.test.ts "tool
// paths with Unicode spaces"): a name holding a Unicode space is read, edited
// and written as written; a plain space typed for a macOS screenshot's U+202F
// still finds the file.

const (
	cjkName        = "会議　メモ.md"
	screenshotName = "Screenshot 2024-01-01 at 10.00.00 AM.txt"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func editArgs(path, oldText, newText string) map[string]any {
	return map[string]any{"path": path, "edits": []any{map[string]any{"oldText": oldText, "newText": newText}}}
}

// enoent is what custom operations return for a path that names nothing.
func enoent(path string) error {
	return &fs.PathError{Op: "access", Path: path, Err: syscall.ENOENT}
}

// codedError is a custom operations' failure with its own message and an
// errno, as pi's tests reject with `Object.assign(new Error(msg), { code })`.
type codedError struct {
	msg   string
	errno syscall.Errno
}

func (e *codedError) Error() string { return e.msg }
func (e *codedError) Unwrap() error { return e.errno }

func TestToolPathsReadAndEditUnicodeSpaceNameNotItsSibling(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, cjkName), "before: real")
	writeTestFile(t, filepath.Join(dir, "会議 メモ.md"), "before: sibling")
	r, err := run(t, readTool(dir), map[string]any{"path": cjkName})
	if err != nil {
		t.Fatal(err)
	}
	if got := resultText(r); got != "before: real" {
		t.Fatalf("read: got %q want %q", got, "before: real")
	}
	if _, err := run(t, editTool(dir), editArgs(cjkName, "before", "after")); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, filepath.Join(dir, cjkName)); got != "after: real" {
		t.Fatalf("edited: got %q", got)
	}
	if got := readTestFile(t, filepath.Join(dir, "会議 メモ.md")); got != "before: sibling" {
		t.Fatalf("sibling: got %q", got)
	}
}

func TestToolPathsWriteUnicodeSpaceNameExactly(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{cjkName, "my notes.md"} {
		if _, err := run(t, writeTool(dir), map[string]any{"path": name, "content": "written"}); err != nil {
			t.Fatal(err)
		}
		if got := readTestFile(t, filepath.Join(dir, name)); got != "written" {
			t.Fatalf("%q: got %q", name, got)
		}
	}
	for _, plain := range []string{"会議 メモ.md", "my notes.md"} {
		if _, err := os.Lstat(filepath.Join(dir, plain)); err == nil {
			t.Fatalf("write created the plain-space name %q", plain)
		}
	}
}

func TestToolPathsEditScreenshotTypedWithPlainSpaceWriteCreatesIt(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, screenshotName), "before: shot")
	plain := strings.Replace(screenshotName, " ", " ", 1)
	if _, err := run(t, editTool(dir), editArgs(plain, "before", "after")); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, filepath.Join(dir, screenshotName)); got != "after: shot" {
		t.Fatalf("screenshot: got %q", got)
	}
	if _, err := run(t, writeTool(dir), map[string]any{"path": plain, "content": "new"}); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, filepath.Join(dir, screenshotName)); got != "after: shot" {
		t.Fatalf("screenshot after write: got %q", got)
	}
	if got := readTestFile(t, filepath.Join(dir, plain)); got != "new" {
		t.Fatalf("plain: got %q", got)
	}
}

func TestToolPathsLsUnicodeSpaceFolder(t *testing.T) {
	dir := t.TempDir()
	folder := filepath.Join(dir, "会議　資料")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(folder, "a.txt"), "a")
	r, err := run(t, lsTool(dir), map[string]any{"path": "会議　資料"})
	if err != nil {
		t.Fatal(err)
	}
	if got := resultText(r); got != "a.txt" {
		t.Fatalf("ls: got %q", got)
	}
}

func TestToolPathsGrepAndFindPlainSpaceFolderNamedWithNoBreakSpace(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "my dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "my dir", "a.txt"), "needle")
	r, err := run(t, grepTool(dir), map[string]any{"pattern": "needle", "path": "my dir"})
	if err != nil {
		t.Fatal(err)
	}
	if got := resultText(r); !strings.Contains(got, "a.txt:1: needle") {
		t.Fatalf("grep: got %q", got)
	}
	r, err = run(t, findTool(dir), map[string]any{"pattern": "*.txt", "path": "my dir"})
	if err != nil {
		t.Fatal(err)
	}
	if got := resultText(r); got != "a.txt" {
		t.Fatalf("find: got %q", got)
	}
}

func TestToolPathsReadAsksCustomOperationsAboutEachSpelling(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "my notes.md")
	var asked []string
	read := readToolOps(dir, &ReadOperations{
		Access: func(_ context.Context, p string) error {
			asked = append(asked, p)
			if p != plain {
				return enoent(p)
			}
			return nil
		},
		ReadFile: func(_ context.Context, p string) ([]byte, error) {
			if p == plain {
				return []byte("read plain"), nil
			}
			return []byte("read " + p), nil
		},
	}, nil)
	r, err := run(t, read, map[string]any{"path": "my notes.md"})
	if err != nil {
		t.Fatal(err)
	}
	if got := resultText(r); got != "read plain" {
		t.Fatalf("read: got %q", got)
	}
	if want := []string{filepath.Join(dir, "my notes.md"), plain}; !reflect.DeepEqual(asked, want) {
		t.Fatalf("asked %q, want %q", asked, want)
	}
}

// An entry named as written wins even when it can't be opened: the tool
// reports why and never touches a sibling.
func TestToolPathsEntryNamedAsWrittenWins(t *testing.T) {
	const written = "my 10.00 AM.md"
	const sibling = "my 10.00 AM.md"

	t.Run("a dangling link, for edit", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks")
		}
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, sibling), "before: sibling")
		if err := os.Symlink("missing", filepath.Join(dir, written)); err != nil {
			t.Fatal(err)
		}
		_, err := run(t, editTool(dir), editArgs(written, "before", "after"))
		if err == nil || !strings.Contains(err.Error(), "Could not edit file: "+written+".") {
			t.Fatalf("err = %v", err)
		}
		if got := readTestFile(t, filepath.Join(dir, sibling)); got != "before: sibling" {
			t.Fatalf("sibling: got %q", got)
		}
	})

	t.Run("a read-only file, for edit", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("needs file modes that bind")
		}
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, sibling), "before: sibling")
		writeTestFile(t, filepath.Join(dir, written), "before: written")
		if err := os.Chmod(filepath.Join(dir, written), 0o444); err != nil {
			t.Fatal(err)
		}
		_, err := run(t, editTool(dir), editArgs(written, "before", "after"))
		if err == nil || !strings.Contains(err.Error(), "Could not edit file: "+written+".") {
			t.Fatalf("err = %v", err)
		}
		if got := readTestFile(t, filepath.Join(dir, sibling)); got != "before: sibling" {
			t.Fatalf("sibling: got %q", got)
		}
	})

	t.Run("an unreadable file, for read", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("needs file modes that bind")
		}
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, sibling), "before: sibling")
		writeTestFile(t, filepath.Join(dir, written), "before: written")
		if err := os.Chmod(filepath.Join(dir, written), 0o200); err != nil {
			t.Fatal(err)
		}
		_, err := run(t, readTool(dir), map[string]any{"path": written})
		if !errors.Is(err, fs.ErrPermission) {
			t.Fatalf("err = %v, want a permission error", err)
		}
	})

	t.Run("a file custom operations can't reach, for edit", func(t *testing.T) {
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, sibling), "before: sibling")
		edit := editToolOps(dir, &EditOperations{
			Access: func(_ context.Context, p string) error {
				if p == filepath.Join(dir, written) {
					return errors.New("disk offline")
				}
				return nil
			},
			ReadFile: func(_ context.Context, p string) ([]byte, error) { return os.ReadFile(p) },
			WriteFile: func(_ context.Context, p, content string) error {
				return os.WriteFile(p, []byte(content), 0o644)
			},
		})
		_, err := run(t, edit, editArgs(written, "before", "after"))
		if err == nil || !strings.Contains(err.Error(), "disk offline") {
			t.Fatalf("err = %v", err)
		}
		if got := readTestFile(t, filepath.Join(dir, sibling)); got != "before: sibling" {
			t.Fatalf("sibling: got %q", got)
		}
	})

	t.Run("a folder, for edit", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, written), 0o755); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(dir, sibling), "before: sibling")
		if _, err := run(t, editTool(dir), editArgs(written, "before", "after")); err == nil {
			t.Fatal("expected an error")
		}
		if got := readTestFile(t, filepath.Join(dir, sibling)); got != "before: sibling" {
			t.Fatalf("sibling: got %q", got)
		}
	})
}

// ls, find and grep find their path by the same rule: a dangling link or a
// path that can't be checked, named as written, wins.
func TestToolPathsSearchPathNamedAsWrittenWins(t *testing.T) {
	searches := []struct {
		name string
		run  func(t *testing.T, dir, path string) error
	}{
		{"ls", func(t *testing.T, dir, path string) error {
			_, err := run(t, lsTool(dir), map[string]any{"path": path})
			return err
		}},
		{"find", func(t *testing.T, dir, path string) error {
			_, err := run(t, findTool(dir), map[string]any{"pattern": "*.txt", "path": path})
			return err
		}},
		{"grep", func(t *testing.T, dir, path string) error {
			_, err := run(t, grepTool(dir), map[string]any{"pattern": "needle", "path": path})
			return err
		}},
	}
	for _, s := range searches {
		t.Run("a dangling link, for "+s.name, func(t *testing.T) {
			if runtime.GOOS == "windows" {
				t.Skip("symlinks")
			}
			dir := t.TempDir()
			if err := os.Symlink("missing", filepath.Join(dir, "my　dir")); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(dir, "my dir"), 0o755); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(dir, "my dir", "needle.txt"), "needle")
			if err := s.run(t, dir, "my　dir"); err == nil {
				t.Fatal("expected an error: the link named as written wins")
			}
		})
	}
	for _, s := range searches[:2] {
		t.Run("a path under a folder it may not enter, for "+s.name, func(t *testing.T) {
			if runtime.GOOS == "windows" || os.Geteuid() == 0 {
				t.Skip("needs file modes that bind")
			}
			dir := t.TempDir()
			locked := filepath.Join(dir, "my　dir")
			if err := os.Mkdir(locked, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(dir, "my dir", "sub"), 0o755); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(dir, "my dir", "sub", "needle.txt"), "needle")
			if err := os.Chmod(locked, 0); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(locked, 0o700)
			err := s.run(t, dir, "my　dir/sub")
			want := "Could not check " + filepath.Join(locked, "sub") + ": "
			if !errors.Is(err, fs.ErrPermission) || !strings.HasPrefix(err.Error(), want) {
				t.Fatalf("err = %v, want %q… wrapping a permission error", err, want)
			}
		})
	}
}

// The same rule through custom operations: a check that fails for another
// reason than absence is reported on its spelling, as "Could not check".
func TestToolPathsSearchReportsAFailedCustomCheck(t *testing.T) {
	dir := t.TempDir()
	written := filepath.Join(dir, "my　dir")
	exists := func(_ context.Context, p string) (bool, error) {
		if p == written {
			return false, &fs.PathError{Op: "stat", Path: p, Err: syscall.EACCES}
		}
		return true, nil
	}
	want := "Could not check " + written + ": stat " + written + ": permission denied"
	ls := lsToolOps(dir, &LsOperations{
		Exists:  exists,
		Stat:    func(context.Context, string) (bool, error) { return true, nil },
		Readdir: func(context.Context, string) ([]string, error) { return nil, nil },
	})
	if _, err := run(t, ls, map[string]any{"path": "my　dir"}); err == nil || err.Error() != want {
		t.Fatalf("ls: err = %v, want %q", err, want)
	}
	find := findToolOps(dir, &FindOperations{
		Exists: exists,
		Glob: func(context.Context, string, string, []string, int) ([]string, error) {
			return []string{"x.txt"}, nil
		},
	})
	if _, err := run(t, find, map[string]any{"pattern": "*.txt", "path": "my　dir"}); err == nil || err.Error() != want {
		t.Fatalf("find: err = %v, want %q", err, want)
	}
}

func TestToolPathsMovesOnOnlyForAbsenceNotENOTDIR(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ENOTDIR is a Unix answer")
	}
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "my　dir"), "a file")
	if err := os.Mkdir(filepath.Join(dir, "my dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "my dir", "file.md"), "before")
	_, err := run(t, editTool(dir), editArgs("my　dir/file.md", "before", "after"))
	if want := "Could not edit file: my　dir/file.md. Error code: ENOTDIR."; err == nil || err.Error() != want {
		t.Fatalf("local: err = %v, want %q", err, want)
	}
	var writes []string
	custom := editToolOps(dir, &EditOperations{
		Access: func(_ context.Context, p string) error {
			if p == filepath.Join(dir, "meeting　notes.md") {
				return &codedError{"not a directory", syscall.ENOTDIR}
			}
			return nil
		},
		ReadFile: func(context.Context, string) ([]byte, error) { return []byte("before"), nil },
		WriteFile: func(_ context.Context, p, _ string) error {
			writes = append(writes, p)
			return nil
		},
	})
	_, err = run(t, custom, editArgs("meeting　notes.md", "before", "after"))
	if err == nil || !strings.Contains(err.Error(), "ENOTDIR") {
		t.Fatalf("custom: err = %v", err)
	}
	if len(writes) != 0 {
		t.Fatalf("custom: wrote %q", writes)
	}
	if got := readTestFile(t, filepath.Join(dir, "my dir", "file.md")); got != "before" {
		t.Fatalf("plain-space file changed: %q", got)
	}
}

func TestToolPathsFailedProbeReportedOnItsSpelling(t *testing.T) {
	dir := t.TempDir()
	check := func(p string) error {
		if p == filepath.Join(dir, "meeting　notes.md") {
			return enoent(p)
		}
		return &codedError{"disk offline", syscall.EIO}
	}
	edit := editToolOps(dir, &EditOperations{
		Access:    func(_ context.Context, p string) error { return check(p) },
		ReadFile:  func(context.Context, string) ([]byte, error) { return nil, nil },
		WriteFile: func(context.Context, string, string) error { return nil },
	})
	_, err := run(t, edit, editArgs("meeting　notes.md", "a", "b"))
	if want := "Could not edit file: meeting notes.md. Error code: EIO."; err == nil || err.Error() != want {
		t.Fatalf("edit: err = %v, want %q", err, want)
	}
	grep := grepToolOps(dir, &GrepOperations{
		IsDirectory: func(_ context.Context, p string) (bool, error) { return false, check(p) },
	})
	_, err = run(t, grep, map[string]any{"pattern": "a", "path": "meeting　notes.md"})
	if want := "Could not check " + filepath.Join(dir, "meeting notes.md") + ": disk offline"; err == nil || err.Error() != want {
		t.Fatalf("grep: err = %v, want %q", err, want)
	}
}

// A file URL's forms are written back name by name, percent-encoded: a `%`,
// `\`, tab or `#` in a name stays in it.
func TestToolPathsFileURLSpellingsRoundTrip(t *testing.T) {
	fileURL := func(p string) string { return (&url.URL{Scheme: "file", Path: filepath.ToSlash(p)}).String() }
	for _, c := range []struct{ given, wrong string }{
		{"Q%20A　B.md", "Q A　B.md"},
		{"Q\\A　B.md", "Q/A　B.md"},
		{"Q\tA　B.md", "QA　B.md"},
		{"Q#A　B.md", "Q/A　B.md"},
	} {
		t.Run(c.given, func(t *testing.T) {
			if runtime.GOOS == "windows" {
				t.Skip("names Windows can't hold")
			}
			dir := t.TempDir()
			expected := filepath.Join(dir, strings.Replace(c.given, "　", " ", 1))
			sibling := filepath.Join(dir, c.wrong)
			if err := os.MkdirAll(filepath.Dir(sibling), 0o755); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, expected, "before")
			writeTestFile(t, sibling, "before")
			if _, err := run(t, editTool(dir), editArgs(fileURL(filepath.Join(dir, c.given)), "before", "after")); err != nil {
				t.Fatal(err)
			}
			if got := []string{readTestFile(t, expected), readTestFile(t, sibling)}; !reflect.DeepEqual(got, []string{"after", "before"}) {
				t.Fatalf("got %q", got)
			}
		})
	}
	for _, name := range []string{"100%.md", "100%　done.md"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeTestFile(t, filepath.Join(dir, name), "before")
			if _, err := run(t, editTool(dir), editArgs(fileURL(filepath.Join(dir, name)), "before", "after")); err != nil {
				t.Fatal(err)
			}
			if got := readTestFile(t, filepath.Join(dir, name)); got != "after" {
				t.Fatalf("got %q", got)
			}
		})
	}
}

func TestToolPathsReadScreenshotThroughFileURLWithPlainSpace(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "10 AM.txt"), "needle")
	u := (&url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(dir, "10 AM.txt"))}).String()
	r, err := run(t, readTool(dir), map[string]any{"path": u})
	if err != nil {
		t.Fatal(err)
	}
	if got := resultText(r); got != "needle" {
		t.Fatalf("got %q", got)
	}
}

// Tools asked with an already-ended context ask their operations nothing
// about a path with a single spelling (read, ls, find, grep).
func TestToolPathsAskNothingOnceAborted(t *testing.T) {
	dir := t.TempDir()
	var asked []string
	check := func(p string) { asked = append(asked, p) }
	exists := func(_ context.Context, p string) (bool, error) { check(p); return true, nil }
	tools := []agent.AgentTool{
		readToolOps(dir, &ReadOperations{
			Access:   func(_ context.Context, p string) error { check(p); return nil },
			ReadFile: func(context.Context, string) ([]byte, error) { return nil, nil },
		}, nil),
		lsToolOps(dir, &LsOperations{
			Exists:  exists,
			Stat:    func(_ context.Context, p string) (bool, error) { check(p); return true, nil },
			Readdir: func(_ context.Context, p string) ([]string, error) { check(p); return nil, nil },
		}),
		findToolOps(dir, &FindOperations{
			Exists: exists,
			Glob:   func(context.Context, string, string, []string, int) ([]string, error) { return nil, nil },
		}),
		grepToolOps(dir, &GrepOperations{
			IsDirectory: func(_ context.Context, p string) (bool, error) { check(p); return true, nil },
		}),
	}
	args := []map[string]any{
		{"path": "file.md"},
		{"path": "."},
		{"pattern": "*.txt", "path": "."},
		{"pattern": "needle", "path": "."},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for i, tool := range tools {
		asked = nil
		_, err := tool.Execute(ctx, "x", args[i], nil)
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "aborted") {
			t.Errorf("%s: err = %v, want an abort", tool.Name, err)
		}
		if len(asked) != 0 {
			t.Errorf("%s: asked %q after the abort", tool.Name, asked)
		}
	}
}

func TestToolPathsVaryOnlyTheGivenSpellingNeverTheCwd(t *testing.T) {
	dir := t.TempDir()
	cwd := filepath.Join(dir, "O'Brien")
	other := filepath.Join(dir, "O’Brien")
	for _, d := range []string{cwd, other} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeTestFile(t, filepath.Join(other, "plan.md"), "before")
	_, err := run(t, editTool(cwd), editArgs("plan.md", "before", "after"))
	if err == nil || !strings.Contains(err.Error(), "ENOENT") {
		t.Fatalf("edit: err = %v, want ENOENT", err)
	}
	if _, err := run(t, readTool(cwd), map[string]any{"path": "plan.md"}); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("read: err = %v, want a missing file", err)
	}
	if got := readTestFile(t, filepath.Join(other, "plan.md")); got != "before" {
		t.Fatalf("other folder's file changed: %q", got)
	}
}

func TestToolPathsFallbackEditNamesTheFileItChanged(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "meeting notes.md"), "before")
	r, err := run(t, editTool(dir), editArgs("meeting　notes.md", "before", "after"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := resultText(r), "Successfully replaced 1 block(s) in meeting notes.md."; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestToolPathsAskOnceAboutASingleSpelling(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a"), "before")
	var checks []string
	check := func(p string) { checks = append(checks, p) }
	exists := func(_ context.Context, p string) (bool, error) { check(p); return true, nil }
	runs := []struct {
		path string
		tool agent.AgentTool
		args map[string]any
	}{
		{"a", readToolOps(dir, &ReadOperations{
			Access:   func(_ context.Context, p string) error { check(p); return nil },
			ReadFile: func(context.Context, string) ([]byte, error) { return []byte("before"), nil },
		}, nil), map[string]any{"path": "a"}},
		{"a", editToolOps(dir, &EditOperations{
			Access:    func(_ context.Context, p string) error { check(p); return nil },
			ReadFile:  func(context.Context, string) ([]byte, error) { return []byte("before"), nil },
			WriteFile: func(context.Context, string, string) error { return nil },
		}), editArgs("a", "before", "after")},
		{".", lsToolOps(dir, &LsOperations{
			Exists:  exists,
			Stat:    func(context.Context, string) (bool, error) { return true, nil },
			Readdir: func(context.Context, string) ([]string, error) { return nil, nil },
		}), map[string]any{"path": "."}},
		{".", findToolOps(dir, &FindOperations{
			Exists: exists,
			Glob:   func(context.Context, string, string, []string, int) ([]string, error) { return nil, nil },
		}), map[string]any{"pattern": "*", "path": "."}},
		{".", grepToolOps(dir, &GrepOperations{
			IsDirectory: func(_ context.Context, p string) (bool, error) { check(p); return true, nil },
			ReadFile:    func(context.Context, string) ([]byte, error) { return nil, nil },
		}), map[string]any{"pattern": "before", "path": "."}},
	}
	for _, r := range runs {
		checks = nil
		if _, err := run(t, r.tool, r.args); err != nil {
			t.Fatalf("%s: %v", r.tool.Name, err)
		}
		if want := []string{filepath.Join(dir, r.path)}; !reflect.DeepEqual(checks, want) {
			t.Fatalf("%s: checks %q, want %q", r.tool.Name, checks, want)
		}
	}
}

func TestToolPathsFoundSpellingsProbeAnswersForTheTool(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "my notes.md")
	var asked []string
	edit := editToolOps(dir, &EditOperations{
		Access: func(_ context.Context, p string) error {
			asked = append(asked, p)
			if p != plain {
				return enoent(p)
			}
			return nil
		},
		ReadFile:  func(context.Context, string) ([]byte, error) { return []byte("before"), nil },
		WriteFile: func(context.Context, string, string) error { return nil },
	})
	if _, err := run(t, edit, editArgs("my notes.md", "before", "after")); err != nil {
		t.Fatal(err)
	}
	if want := []string{filepath.Join(dir, "my notes.md"), plain}; !reflect.DeepEqual(asked, want) {
		t.Fatalf("asked %q, want %q", asked, want)
	}
}

func TestToolPathsAbortedLookup(t *testing.T) {
	newEdit := func(dir string, access func(p string) error) agent.AgentTool {
		return editToolOps(dir, &EditOperations{
			Access:    func(_ context.Context, p string) error { return access(p) },
			ReadFile:  func(context.Context, string) ([]byte, error) { return nil, nil },
			WriteFile: func(context.Context, string, string) error { return nil },
		})
	}
	t.Run("asks nothing once aborted", func(t *testing.T) {
		dir := t.TempDir()
		var asked []string
		edit := newEdit(dir, func(p string) error { asked = append(asked, p); return enoent(p) })
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := edit.Execute(ctx, "x", editArgs("meeting　notes.md", "a", "b"), nil)
		if err == nil || err.Error() != "Operation aborted" {
			t.Fatalf("err = %v", err)
		}
		if len(asked) != 0 {
			t.Fatalf("asked %q", asked)
		}
	})
	t.Run("asks about no further spelling after an abort", func(t *testing.T) {
		dir := t.TempDir()
		var asked []string
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		edit := newEdit(dir, func(p string) error { asked = append(asked, p); cancel(); return enoent(p) })
		_, err := edit.Execute(ctx, "x", editArgs("meeting　notes.md", "a", "b"), nil)
		if err == nil || err.Error() != "Operation aborted" {
			t.Fatalf("err = %v", err)
		}
		if want := []string{filepath.Join(dir, "meeting　notes.md")}; !reflect.DeepEqual(asked, want) {
			t.Fatalf("asked %q, want %q", asked, want)
		}
	})
}

// grep-abort-before-spawn.test.ts: grep does not search after an abort while
// it looks up the path's spellings.
func TestGrepAbortWhileLookingUpPath(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var read sync.Once
	searched := false
	grep := grepToolOps(dir, &GrepOperations{
		IsDirectory: func(_ context.Context, p string) (bool, error) { cancel(); return false, enoent(p) },
		ReadFile: func(context.Context, string) ([]byte, error) {
			read.Do(func() { searched = true })
			return nil, nil
		},
	})
	_, err := grep.Execute(ctx, "x", map[string]any{"pattern": "a", "path": "meeting　notes"}, nil)
	if err == nil || err.Error() != "Operation aborted" {
		t.Fatalf("err = %v, want Operation aborted", err)
	}
	if searched {
		t.Fatal("searched after the abort")
	}
}

// file-mutation-queue.test.ts: a spelling the queue can't resolve never fails
// the edit, which the lookup doesn't pick.
func TestEditNeverFailsOnAnUnresolvableSpelling(t *testing.T) {
	cases := []struct {
		kind, name string
		prepare    func(t *testing.T, dir string)
	}{
		{"a link loop", "meeting　notes.md", func(t *testing.T, dir string) {
			if runtime.GOOS == "windows" {
				t.Skip("symlinks")
			}
			if err := os.Symlink("meeting notes.md", filepath.Join(dir, "meeting notes.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{"a name too long", strings.Repeat("a", 250) + " AM.x", func(*testing.T, string) {}},
	}
	for _, c := range cases {
		t.Run(c.kind, func(t *testing.T) {
			dir := t.TempDir()
			writeTestFile(t, filepath.Join(dir, c.name), "before")
			c.prepare(t, dir)
			if _, err := run(t, editTool(dir), editArgs(c.name, "before", "after")); err != nil {
				t.Fatal(err)
			}
			if got := readTestFile(t, filepath.Join(dir, c.name)); got != "after" {
				t.Fatalf("got %q", got)
			}
		})
	}
}

// The path as written resolves as written: what `write` creates.
func TestResolveToCwdKeepsUnicodeSpaces(t *testing.T) {
	cwd := filepath.Join(os.TempDir(), "pi-path-utils-cwd")
	for _, name := range []string{"会議　メモ.md", "my notes.md"} {
		if got, want := resolveToCwd(name, cwd), filepath.Join(cwd, name); got != want {
			t.Fatalf("resolveToCwd(%q) = %q want %q", name, got, want)
		}
	}
}
