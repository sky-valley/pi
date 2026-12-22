package daemon

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// Upstream's tests of the search (packages/env/daemon/src/search.rs).

// searchTree is a directory of files (a path ending in "/" is a directory).
func searchTree(t *testing.T, files ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, file := range files {
		writeSearchFile(t, root, file, "")
	}
	return root
}

func writeSearchFile(t *testing.T, root, path, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(path))
	if strings.HasSuffix(path, "/") {
		if err := os.MkdirAll(full, 0o755); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// openSettled opens a search of root with one walker, so the order of reads
// is the queue's, and waits for its walk.
func openSettled(t *testing.T, root string, options object) *fileSearch {
	t.Helper()
	parsed, fail := searchOptionsFromJSON(parseJSON(marshal(options)))
	if fail != nil {
		t.Fatal(fail.message)
	}
	s := startSearch(root, parsed, 1)
	t.Cleanup(s.close)
	settle(t, s)
	return s
}

func settle(t *testing.T, s *fileSearch) {
	t.Helper()
	started := time.Now()
	for {
		s.queueMu.Lock()
		walkers := s.queue.walkers
		s.queueMu.Unlock()
		if walkers == 0 {
			return
		}
		if time.Since(started) > 10*time.Second {
			t.Fatal("the walk did not end")
		}
		time.Sleep(time.Millisecond)
	}
}

func queryResult(t *testing.T, s *fileSearch, query string, limit int) object {
	t.Helper()
	result, fail := s.query(parseJSON(marshal(object{"query": query, "limit": limit})))
	if fail != nil {
		t.Fatalf("query %q: %s", query, fail.message)
	}
	return result
}

// searchPaths are the paths a query finds, directories with a trailing "/".
func searchPaths(t *testing.T, s *fileSearch, query string, limit int) []string {
	t.Helper()
	out := []string{}
	for _, match := range queryResult(t, s, query, limit)["matches"].([]any) {
		m := match.(object)
		path := m["path"].(string)
		if m["dir"].(bool) {
			path += "/"
		}
		out = append(out, path)
	}
	return out
}

func expectPaths(t *testing.T, s *fileSearch, query string, limit int, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := searchPaths(t, s, query, limit); !reflect.DeepEqual(got, want) {
		t.Errorf("query %q: %q, want %q", query, got, want)
	}
}

func TestSearchAnExactFolderNameComesFirstThenFileNames(t *testing.T) {
	root := searchTree(t,
		".cache/x/Development-notes/a",
		"Development/pi/README.md",
		"Development/pi/DEVELOPMENT.md",
		"Documents/devel.txt",
	)
	s := openSettled(t, root, object{})
	found := searchPaths(t, s, "Development", 3)
	if len(found) < 2 || found[0] != "Development/" || found[1] != "Development/pi/DEVELOPMENT.md" {
		t.Errorf("Development: %q", found)
	}
}

func TestSearchAShallowNameStartingWithTheQueryComesBeforeDeeperOnesNamedSo(t *testing.T) {
	s := openSettled(t, searchTree(t,
		"Development/pi/apps/p2/DEV.md",
		"Development/other/src/dev.js",
		"Documents/notes.txt",
	), object{})
	expectPaths(t, s, "Dev", 3, "Development/", "Development/other/src/dev.js", "Development/pi/apps/p2/DEV.md")
}

func TestSearchAtTheSameDepthANameThatIsTheQueryComesBeforeOneStartingWithIt(t *testing.T) {
	s := openSettled(t, searchTree(t, "src/indexer.ts", "src/index.ts", "src/zindex.ts"), object{})
	expectPaths(t, s, "index", 2, "src/index.ts", "src/indexer.ts")
}

func TestSearchFileNamesOutrankManyFoldersOfTheSameName(t *testing.T) {
	files := []string{"feature/src/ChatViewModel.kt", "viewmodel/build.gradle"}
	for i := range 40 {
		files = append(files, "parent-"+itoa(i)+"/viewmodel/")
	}
	s := openSettled(t, searchTree(t, files...), object{})
	expectPaths(t, s, "ViewModel", 2, "viewmodel/", "feature/src/ChatViewModel.kt")
	expectPaths(t, s, "VM", 1, "feature/src/ChatViewModel.kt")
}

func itoa(i int) string { return string(marshal(i)) }

func TestSearchNamesTheQueryIsScatteredOverRankByTheirPath(t *testing.T) {
	s := openSettled(t, searchTree(t, "Photos/database/DataModelVersion.plist", "Development/pi/x"), object{})
	expectPaths(t, s, "devpi", 1, "Development/pi/")
}

func TestSearchDescendantsOfAMatchingFolderRankByTheirOwnName(t *testing.T) {
	s := openSettled(t, searchTree(t,
		"Development/a/b/c.txt",
		"Development/a/notes.md",
		"deep/x/y/README",
		"docs/README.md",
		"Development/a/development-notes.md",
	), object{})
	expectPaths(t, s, "Development", 10, "Development/", "Development/a/development-notes.md")
	expectPaths(t, s, "readme", 10, "docs/README.md", "deep/x/y/README")
}

func TestSearchAFolderWhoseNameMatchesWellRanksWithSuchFiles(t *testing.T) {
	s := openSettled(t, searchTree(t, "p2/docs/plugin-hooks.md", "p2/plugins/x/worker.ts"), object{})
	expectPaths(t, s, "p2/plug", 1, "p2/plugins/")
}

func TestSearchANamedDirectoryScopesTheQueryAndListsItsEntries(t *testing.T) {
	s := openSettled(t, searchTree(t,
		"Development/pi/packages/tui/src/index.ts",
		"Development/pi/README.md",
		"Development/other/packages/x.ts",
		"packages/root.ts",
		"Development/.hidden",
	), object{})
	expectPaths(t, s, "Development/", 10, "Development/other/", "Development/pi/", "Development/.hidden")
	expectPaths(t, s, "development/pi/pack", 1, "Development/pi/packages/")
	// No directory of that name: the whole path is matched.
	expectPaths(t, s, "dev/pi/readme", 1, "Development/pi/README.md")
	// A directory found, the next segment not: the rest is matched below the
	// one found.
	expectPaths(t, s, "Development/pi/pkgs/tui", 1, "Development/pi/packages/tui/")
	expectPaths(t, s, "", 2, "Development/", "packages/")
}

func TestSearchDeferredDirectoriesAreReadOnceAQueryNamesThem(t *testing.T) {
	s := openSettled(t, searchTree(t, "node_modules/left-pad/index.js", "App.app/Contents/x", "src/a.ts"),
		object{"defer": []any{"node_modules", "*.app"}})
	expectPaths(t, s, "index", 5)
	expectPaths(t, s, "node", 5, "node_modules/")
	// Naming it reads it; the walk was over, so a walker starts again.
	searchPaths(t, s, "node_modules/", 5)
	settle(t, s)
	expectPaths(t, s, "node_modules/", 5, "node_modules/left-pad/")
	expectPaths(t, s, "index", 5, "node_modules/left-pad/index.js")
	expectPaths(t, s, "Contents", 5)
}

func TestSearchHiddenDirectoriesAreReadAfterDeeperVisibleOnes(t *testing.T) {
	s := openSettled(t, searchTree(t, ".cache/a/b/c", "x/y/z/w"), object{"maxEntries": 5})
	s.corpusMu.RLock()
	defer s.corpusMu.RUnlock()
	var listed []string
	for index := range s.corpus.entries {
		listed = append(listed, s.corpus.path(uint32(index)))
	}
	if !s.corpus.truncated {
		t.Error("not truncated")
	}
	if !slices.Contains(listed, "x/y/z") || slices.Contains(listed, ".cache/a/b") {
		t.Errorf("listed %q", listed)
	}
}

func TestSearchSkipsWhatGitIgnoresOnlyInWorkTrees(t *testing.T) {
	root := searchTree(t, "keep.txt", "out/x.js", "sub/drop.log", "sub/keep.log")
	writeSearchFile(t, root, ".gitignore", "out/\n*.log\n")
	writeSearchFile(t, root, "sub/.gitignore", "!keep.log\n")
	s := openSettled(t, root, object{})
	expectPaths(t, s, "x.js", 5, "out/x.js")
	writeSearchFile(t, root, ".git/HEAD", "ref: refs/heads/main\n")
	s = openSettled(t, root, object{})
	expectPaths(t, s, "x.js", 5)
	expectPaths(t, s, "log", 5, "sub/keep.log")
	expectPaths(t, s, "HEAD", 5)
	// A subdirectory of a work tree applies the rules of its parents.
	sub := openSettled(t, filepath.Join(root, "sub"), object{})
	expectPaths(t, sub, "log", 5, "keep.log")
}

func TestSearchFailsOnMissingRootsAndFiles(t *testing.T) {
	root := searchTree(t, "file")
	if _, fail := openSearch(object{"path": filepath.Join(root, "missing")}); fail == nil || fail.code != "ENOENT" {
		t.Errorf("missing: %v", fail)
	}
	if _, fail := openSearch(object{"path": filepath.Join(root, "file")}); fail == nil || fail.code != "ENOTDIR" {
		t.Errorf("file: %v", fail)
	}
}

// searchMarked are the paths a query finds, each matched character in
// brackets.
func searchMarked(t *testing.T, s *fileSearch, query string, limit int) []string {
	t.Helper()
	out := []string{}
	for _, match := range queryResult(t, s, query, limit)["matches"].([]any) {
		m := parseJSON(marshal(match)).(object)
		var marks []uint64
		if list, ok := asArray(m["marks"]); ok {
			for _, mark := range list {
				n, _ := asU64(mark)
				marks = append(marks, n)
			}
		}
		var text strings.Builder
		offset := uint64(0)
		for _, r := range m["path"].(string) {
			if slices.Contains(marks, offset) {
				text.WriteString("[" + string(r) + "]")
			} else {
				text.WriteRune(r)
			}
			offset += uint64(len(utf16.Encode([]rune{r})))
		}
		out = append(out, text.String())
	}
	return out
}

func expectMarked(t *testing.T, s *fileSearch, query string, limit int, want ...string) {
	t.Helper()
	if got := searchMarked(t, s, query, limit); !reflect.DeepEqual(got, want) {
		t.Errorf("query %q: %q, want %q", query, got, want)
	}
}

func TestSearchMarksTheMatchedCharactersInUTF16Offsets(t *testing.T) {
	s := openSettled(t, searchTree(t,
		"src/ChatViewModel.kt",
		"Développement/pi/x.md",
		"docs/a/notes.md",
		"a😀b/y.md",
	), object{})
	// Ranked by its name: the name's characters.
	expectMarked(t, s, "vm", 1, "src/Chat[V]iew[M]odel.kt")
	// A path query: the path's characters; the named folder is matched whole.
	expectMarked(t, s, "dpx", 1, "[D]éveloppement/[p]i/[x].md")
	// Offsets count UTF-16 units: the emoji takes two.
	expectMarked(t, s, "by", 1, "a😀[b]/[y].md")
	expectMarked(t, s, "docs/nts", 1, "[d][o][c][s][/]a/[n]o[t]e[s].md")
	expectMarked(t, s, "docs/", 1, "[d][o][c][s][/]a")
}

// batchedDir answers ReadDir with its batches in turn, each with its error.
type batchedDir struct {
	batches [][]os.DirEntry
	errs    []error
}

func (d *batchedDir) ReadDir(int) ([]os.DirEntry, error) {
	if len(d.batches) == 0 {
		return nil, nil
	}
	batch, err := d.batches[0], d.errs[0]
	d.batches, d.errs = d.batches[1:], d.errs[1:]
	return batch, err
}

func TestSearchListingSkipsOnlyAnEntryWhoseKindIsUnreadable(t *testing.T) {
	listed, err := os.ReadDir(searchTree(t, "a", "b", "c", "d"))
	if err != nil {
		t.Fatal(err)
	}
	// os.File.ReadDir stops at an entry it cannot lstat; Rust lists the rest.
	lstat := &os.PathError{Op: "lstat", Path: "x", Err: os.ErrPermission}
	read := &os.PathError{Op: "readdirent", Path: "x", Err: os.ErrPermission}
	dir := &batchedDir{
		batches: [][]os.DirEntry{listed[:1], listed[1:3], listed[3:], listed[:1]},
		errs:    []error{lstat, read, nil, nil},
	}
	var got []string
	for _, entry := range readDirAll(dir) {
		got = append(got, entry.Name())
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("listed %q, want %q (on past an lstat error, not past another)", got, want)
	}
}

func TestSearchStartsFoldedLowersTheNameAsRustDoes(t *testing.T) {
	// Characterization: İ lowers to i and a combining dot, either of which
	// the folded query may end within.
	for _, c := range []struct {
		name, folded string
		want         bool
	}{
		{"README.md", "read", true},
		{"README.md", "readme.md", true},
		{"RE", "rea", false},
		{"İx", "i", true},
		{"İx", "i̇x", true},
		{"İx", "ix", false},
		{"x", "", true},
	} {
		if got := startsFolded([]byte(c.name), []rune(c.folded)); got != c.want {
			t.Errorf("startsFolded(%q, %q) = %v, want %v", c.name, c.folded, got, c.want)
		}
	}
	name, folded := []byte("SearchResults.tsx"), []rune("searchres")
	if allocs := testing.AllocsPerRun(100, func() { startsFolded(name, folded) }); allocs != 0 {
		t.Errorf("startsFolded allocates %v times", allocs)
	}
}

func TestSearchListsADirectoryInRustsLowerCaseOrder(t *testing.T) {
	// Ɤ (U+A7CB, Unicode 16) lowers to ɤ (U+0264) in Rust 1.100.1, so Ɤa
	// sorts before ɥ (U+0265), and U+A7DD (Unicode 18) to ɷ (U+0277), before
	// Ᲊ; Go's Unicode 15 tables leave both as they are, last.
	s := openSettled(t, searchTree(t, "Ɤa", "ɥ", "\uA7DDb", "Ᲊx", "ᲊy"), object{})
	expectPaths(t, s, "", 10, "Ɤa", "ɥ", "\uA7DDb", "Ᲊx", "ᲊy")
}
