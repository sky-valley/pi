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
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/text/unicode/norm"
)

// Ports of path-utils.test.ts (upstream ERNDL-1783).

// lookUp is where the read tools find name in cwd on the local file system.
func lookUp(t *testing.T, name, cwd string) string {
	t.Helper()
	lookup, err := findExisting(context.Background(), readCandidates(name, cwd), localEntry)
	if err != nil {
		t.Fatal(err)
	}
	return lookup.candidate.absolutePath
}

// A name may really hold a Unicode space (U+3000 in Japanese and Chinese names).
func TestNormalizePathKeepsUnicodeSpaces(t *testing.T) {
	for _, name := range []string{"file\u00A0name.txt", "会議\u3000メモ.md"} {
		if got := normalizePath(name); got != name {
			t.Fatalf("normalizePath(%q) = %q", name, got)
		}
	}
}

func TestLookupMacOSVariants(t *testing.T) {
	for _, c := range []struct{ onDisk, typed string }{
		{"test-file.txt", "test-file.txt"},
		{"Capture d\u2019cran.txt", "Capture d'cran.txt"},
		{"Capture d\u2019\u00e9cran.txt", "Capture d'\u00e9cran.txt"},
		{"Screenshot 2024-01-01 at 10.00.00\u202FAM.png", "Screenshot 2024-01-01 at 10.00.00 AM.png"},
		// The AM/PM variant matches case-insensitively.
		{"Screenshot 2024-01-01 at 10.00.00\u202Fam.png", "Screenshot 2024-01-01 at 10.00.00 am.png"},
		{"file\u0065\u0301.txt", "file\u00e9.txt"},
	} {
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, c.onDisk), "content")
		if got, want := lookUp(t, c.typed, dir), filepath.Join(dir, c.onDisk); got != want {
			t.Fatalf("%q: got %q want %q", c.typed, got, want)
		}
	}
}

// The path as written comes first, the space-normalized one only as a fallback.
func TestLookupFindsUnicodeSpaceNameAsWrittenNotItsPlainSibling(t *testing.T) {
	for _, c := range []struct{ name, plain string }{
		{"会議\u3000メモ.md", "会議 メモ.md"},
		{"my\u00A0notes.md", "my notes.md"},
		{"Screenshot 2024-01-01 at 10.00.00\u202FAM.png", "Screenshot 2024-01-01 at 10.00.00 AM.png"},
	} {
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, c.name), "real")
		writeTestFile(t, filepath.Join(dir, c.plain), "sibling")
		if got, want := lookUp(t, c.name, dir), filepath.Join(dir, c.name); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

func TestLookupFindsPlainSpaceNameFromNoBreakOrIdeographicSpace(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "my notes.md"), "notes")
	writeTestFile(t, filepath.Join(dir, "会議 メモ.md"), "memo")
	if got, want := lookUp(t, "my\u00A0notes.md", dir), filepath.Join(dir, "my notes.md"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := lookUp(t, "会議\u3000メモ.md", dir), filepath.Join(dir, "会議 メモ.md"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	curly := "Capture d\u2019\u00e9cran 2024-01-01.png"
	writeTestFile(t, filepath.Join(dir, curly), "capture")
	if got, want := lookUp(t, "Capture d'\u00e9cran\u00A02024-01-01.png", dir), filepath.Join(dir, curly); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLookupReturnsPathAsWrittenWhenNothingMatches(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"会議\u3000メモ.md", "my\u00A0notes.md"} {
		if got, want := lookUp(t, name, dir), filepath.Join(dir, name); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

func TestFindExistingAsksTheGivenCheck(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "my notes.md")
	var asked []string
	lookup, err := findExisting(context.Background(), readCandidates("my\u00A0notes.md", dir), func(_ context.Context, p string) (bool, error) {
		asked = append(asked, p)
		return p == plain, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := (pathLookup{kind: lookupFound, candidate: pathCandidate{"my notes.md", plain}}); !reflect.DeepEqual(lookup, want) {
		t.Fatalf("lookup %+v, want %+v", lookup, want)
	}
	if want := []string{filepath.Join(dir, "my\u00A0notes.md"), plain}; !reflect.DeepEqual(asked, want) {
		t.Fatalf("asked %q, want %q", asked, want)
	}
}

// testForms is the spellings of path the read tools try, in order (the
// test's own spelling of pi's, as upstream's test has).
func testForms(path string) []string {
	decomposed := norm.NFD.String(path)
	return []string{
		path,
		strings.Replace(path, " AM.", "\u202FAM.", 1),
		decomposed,
		strings.Replace(path, "'", "\u2019", 1),
		strings.Replace(decomposed, "'", "\u2019", 1),
	}
}

func uniqueStrings(in []string) []string {
	var out []string
	for _, s := range in {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

func TestFindExistingTriesEverySpellingInOrder(t *testing.T) {
	dir := t.TempDir()
	path := "d'\u00e9\u3000 AM.txt"
	var expected []string
	for _, name := range uniqueStrings(append(testForms(path), testForms("d'\u00e9  AM.txt")...)) {
		expected = append(expected, filepath.Join(dir, name))
	}
	for hit := 0; hit <= len(expected); hit++ {
		var asked []string
		lookup, err := findExisting(context.Background(), readCandidates(path, dir), func(_ context.Context, p string) (bool, error) {
			asked = append(asked, p)
			return len(asked) == hit+1, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		want, kind := expected[0], lookupMissing
		if hit < len(expected) {
			want, kind = expected[hit], lookupFound
		}
		if lookup.candidate.absolutePath != want || lookup.kind != kind {
			t.Fatalf("hit %d: got %+v, want %q kind %d", hit, lookup, want, kind)
		}
		if wantAsked := expected[:min(hit+1, len(expected))]; !reflect.DeepEqual(asked, wantAsked) {
			t.Fatalf("hit %d: asked %q, want %q", hit, asked, wantAsked)
		}
	}
}

// On a store that treats NFC and NFD as one name (APFS) removing one removes
// both: each step expects the first spelling still there.
func TestLookupFindsFirstSpellingStillOnDiskForEveryUnicodeSpace(t *testing.T) {
	spaces := []rune{0xa0, 0x202f, 0x205f, 0x3000}
	for c := rune(0x2000); c <= 0x200a; c++ {
		spaces = append(spaces, c)
	}
	dir := t.TempDir()
	onDisk := func(name string) bool {
		_, err := os.Lstat(filepath.Join(dir, name))
		return err == nil
	}
	for _, space := range spaces {
		path := "10 AM.d'\u00e9" + string(space) + "memo"
		names := uniqueStrings(append(testForms(path), testForms(strings.Replace(path, string(space), " ", 1))...))
		for _, name := range names {
			writeTestFile(t, filepath.Join(dir, name), "x")
		}
		for i := slices.IndexFunc(names, onDisk); i >= 0; i = slices.IndexFunc(names, onDisk) {
			if got, want := lookUp(t, path, dir), filepath.Join(dir, names[i]); got != want {
				t.Fatalf("U+%04X: got %q want %q", space, got, want)
			}
			if err := os.Remove(filepath.Join(dir, names[i])); err != nil {
				t.Fatal(err)
			}
		}
		if got, want := lookUp(t, path, dir), filepath.Join(dir, path); got != want {
			t.Fatalf("U+%04X: got %q want %q", space, got, want)
		}
	}
}

func TestLookupFindsFirstSpellingANormalizationInsensitiveStoreHolds(t *testing.T) {
	dir := t.TempDir()
	files := map[string]bool{}
	key := norm.NFD.String
	path := "10 AM.d'\u00e9\u2000memo"
	names := uniqueStrings(append(testForms(path), testForms(strings.Replace(path, "\u2000", " ", 1))...))
	for _, name := range names {
		files[key(filepath.Join(dir, name))] = true
	}
	held := func(name string) bool { return files[key(filepath.Join(dir, name))] }
	for i := slices.IndexFunc(names, held); i >= 0; i = slices.IndexFunc(names, held) {
		lookup, err := findExisting(context.Background(), readCandidates(path, dir), func(_ context.Context, p string) (bool, error) {
			return files[key(p)], nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(dir, names[i]); lookup.candidate.absolutePath != want {
			t.Fatalf("got %q want %q", lookup.candidate.absolutePath, want)
		}
		delete(files, key(filepath.Join(dir, names[i])))
	}
}

func TestReadCandidatesVaryOnlyTheGivenSpelling(t *testing.T) {
	cwd := filepath.Join(t.TempDir(), "O'Brien caf\u00e9 10 AM.d")
	var places []string
	for _, c := range readCandidates("plan.md", cwd) {
		places = append(places, c.absolutePath)
	}
	if want := []string{filepath.Join(cwd, "plan.md")}; !reflect.DeepEqual(places, want) {
		t.Fatalf("places %q, want %q", places, want)
	}
	var home []string
	for _, c := range readCandidates("~/plan\u00A0b.md", cwd) {
		home = append(home, c.spelling)
	}
	if want := []string{"~/plan\u00A0b.md", "~/plan b.md"}; !reflect.DeepEqual(home, want) {
		t.Fatalf("spellings %q, want %q", home, want)
	}
}

func TestFindExistingAsksNothingAboutASingleSpelling(t *testing.T) {
	dir := t.TempDir()
	lookup, err := findExisting(context.Background(), readCandidates("plan.md", dir), func(context.Context, string) (bool, error) {
		t.Fatal("asked")
		return false, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := (pathLookup{kind: lookupUnchecked, candidate: pathCandidate{"plan.md", filepath.Join(dir, "plan.md")}}); !reflect.DeepEqual(lookup, want) {
		t.Fatalf("lookup %+v, want %+v", lookup, want)
	}
}

func TestLookupTakesAFolderOrDanglingLinkNamedAsWritten(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "a\u00A0b"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(dir, "c\u00A0d")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "a b"), "x")
	writeTestFile(t, filepath.Join(dir, "c d"), "x")
	for _, name := range []string{"a\u00A0b", "c\u00A0d"} {
		if got, want := lookUp(t, name, dir), filepath.Join(dir, name); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

func TestFindExistingMovesOnOnlyForAbsence(t *testing.T) {
	dir := t.TempDir()
	for _, errno := range []syscall.Errno{syscall.EIO, syscall.ENOTDIR} {
		var asked []string
		failure := &codedError{"not here", errno}
		lookup, err := findExisting(context.Background(), readCandidates("a\u00A0b", dir), func(_ context.Context, p string) (bool, error) {
			asked = append(asked, p)
			if len(asked) == 1 {
				return false, enoent(p)
			}
			return false, failure
		})
		if err != nil {
			t.Fatal(err)
		}
		want := pathLookup{kind: lookupFailed, candidate: pathCandidate{"a b", filepath.Join(dir, "a b")}, err: failure}
		if !reflect.DeepEqual(lookup, want) {
			t.Fatalf("%v: lookup %+v, want %+v", errno, lookup, want)
		}
		if want := []string{filepath.Join(dir, "a\u00A0b"), filepath.Join(dir, "a b")}; !reflect.DeepEqual(asked, want) {
			t.Fatalf("%v: asked %q, want %q", errno, asked, want)
		}
	}
}

func TestReadCandidatesKeepAFileURLsDrive(t *testing.T) {
	var got []string
	for _, c := range readCandidates("file:///C:/notes/10%20AM.txt", t.TempDir()) {
		got = append(got, c.spelling)
	}
	if want := []string{"file:///C:/notes/10%20AM.txt", "file:///C:/notes/10%E2%80%AFAM.txt"}; len(got) < 2 || !reflect.DeepEqual(got[:2], want) {
		t.Fatalf("spellings %q, want first %q", got, want)
	}
}

func TestReadCandidatesVaryAFileURLsDecodedPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the port places file URLs by their URL path")
	}
	dir := t.TempDir()
	u := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "caf\u00e9 10 AM.txt")}).String()
	var places []string
	for _, c := range readCandidates(u, dir) {
		places = append(places, c.absolutePath)
	}
	if want := filepath.Join(dir, "caf\u00e9 10 AM.txt"); places[0] != want {
		t.Fatalf("first place %q, want %q", places[0], want)
	}
	for _, want := range []string{filepath.Join(dir, "caf\u00e9 10\u202FAM.txt"), filepath.Join(dir, "cafe\u0301 10 AM.txt")} {
		if !slices.Contains(places, want) {
			t.Fatalf("places %q lack %q", places, want)
		}
	}
}

func TestFindExistingKeepsTheFirstAbsence(t *testing.T) {
	dir := t.TempDir()
	lookup, err := findExisting(context.Background(), readCandidates("a\u00A0b", dir), localEntry)
	if err != nil {
		t.Fatal(err)
	}
	if lookup.kind != lookupMissing || lookup.candidate.spelling != "a\u00A0b" {
		t.Fatalf("lookup %+v", lookup)
	}
	if !errors.Is(lookup.err, fs.ErrNotExist) || !strings.Contains(lookup.err.Error(), "a\u00A0b") {
		t.Fatalf("absence %v", lookup.err)
	}
}

func TestFindExistingStopsOnceItsContextEnds(t *testing.T) {
	dir := t.TempDir()
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := findExisting(ended, readCandidates("a\u00A0b", dir), localEntry); err == nil || err.Error() != "Operation aborted" {
		t.Fatalf("err = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var asked []string
	_, err := findExisting(ctx, readCandidates("a\u00A0b", dir), func(_ context.Context, p string) (bool, error) {
		asked = append(asked, p)
		cancel()
		return false, nil
	})
	if err == nil || err.Error() != "Operation aborted" {
		t.Fatalf("err = %v", err)
	}
	if want := []string{filepath.Join(dir, "a\u00A0b")}; !reflect.DeepEqual(asked, want) {
		t.Fatalf("asked %q, want %q", asked, want)
	}
}

// file-mutation-queue.test.ts "withFileMutationQueues": mutations sharing any
// path run in request order, also after one fails, and disjoint ones at once.
func TestWithFileMutationQueuesOrder(t *testing.T) {
	dir := t.TempDir()
	a, b, c, d := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c"), filepath.Join(dir, "d")
	var (
		mu    sync.Mutex
		order []int
	)
	record := func(n int) {
		mu.Lock()
		order = append(order, n)
		mu.Unlock()
	}
	snapshot := func() []int {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(order)
	}
	// registered waits until a mutation has queued on path's key.
	registered := func(path string, holder chan struct{}) {
		key := pathComparisonKey(path)
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
			mutationMu.Lock()
			tail, ok := mutationQueues[key]
			mutationMu.Unlock()
			if ok && tail != holder {
				return
			}
		}
		t.Fatalf("nothing queued on %s", path)
	}
	tailOf := func(path string) chan struct{} {
		mutationMu.Lock()
		defer mutationMu.Unlock()
		return mutationQueues[pathComparisonKey(path)]
	}

	held := make(chan struct{})
	started := make(chan struct{})
	firstErr := make(chan error, 1)
	go func() {
		_, err := withFileMutationQueues([]string{a, b, a}, func() (int, error) {
			record(1)
			close(started)
			<-held
			return 0, errors.New("first failed")
		})
		firstErr <- err
	}()
	<-started
	first := tailOf(b)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		withFileMutationQueues([]string{c, b}, func() (int, error) { record(2); return 0, nil })
	}()
	registered(b, first)
	second := tailOf(c)
	wg.Add(1)
	go func() {
		defer wg.Done()
		withFileMutationQueues([]string{a, c}, func() (int, error) { record(3); return 0, nil })
	}()
	registered(c, second)
	withFileMutationQueues([]string{d}, func() (int, error) { record(4); return 0, nil })
	if got := snapshot(); !reflect.DeepEqual(got, []int{1, 4}) {
		t.Fatalf("order %v, want [1 4]", got)
	}
	close(held)
	if err := <-firstErr; err == nil || err.Error() != "first failed" {
		t.Fatalf("first: err = %v", err)
	}
	wg.Wait()
	if got := snapshot(); !reflect.DeepEqual(got, []int{1, 4, 2, 3}) {
		t.Fatalf("order %v, want [1 4 2 3]", got)
	}
}
