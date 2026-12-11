package env

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Upstream's test/file-search.test.ts.

func searchTree(t *testing.T, files ...string) string {
	t.Helper()
	root := tempDir(t, "pi-env-search-")
	for _, file := range files {
		full := filepath.Join(root, filepath.FromSlash(file))
		mustDo(t, os.MkdirAll(filepath.Dir(full), 0o755))
		mustDo(t, os.WriteFile(full, nil, 0o644))
	}
	return root
}

// settledSearch queries search until its walk completed, then once more for
// text: the paths found, directories with a trailing "/".
func settledSearch(t *testing.T, search FileSearch, text string) []string {
	t.Helper()
	limit := int64(5)
	deadline := time.Now().Add(10 * time.Second)
	for {
		result, err := search.Query(background(), text, &FileSearchQueryOptions{Limit: &limit})
		mustDo(t, err)
		if result.Complete {
			paths := []string{}
			for _, match := range result.Matches {
				path := match.Path
				if match.Dir {
					path += "/"
				}
				paths = append(paths, path)
			}
			return paths
		}
		if time.Now().After(deadline) {
			t.Fatalf("the search of %q never completed", text)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestOpenFileSearchSearchesThroughTheDaemonOfARemoteEnvironmentAndOfThisMachine(t *testing.T) {
	root := searchTree(t, "Development/pi/README.md", "Development/notes.txt", ".cache/x/development.log")
	remote := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: newConnection(t), ID: "pi-env:test", Cwd: root})
	local := NewLocalExecutionEnv(LocalExecutionEnvOptions{Cwd: root, Connection: newConnection(t)})
	for _, env := range []interface {
		OpenFileSearch(ctx context.Context, path string, options *FileSearchOptions) (FileSearch, error)
	}{remote, local} {
		search, err := env.OpenFileSearch(background(), ".", nil)
		mustDo(t, err)
		if got, want := settledSearch(t, search, "Development"), []string{"Development/", ".cache/x/development.log"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Development: %q, want %q", got, want)
		}
		if got, want := settledSearch(t, search, "Development/"), []string{"Development/pi/", "Development/notes.txt"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Development/: %q, want %q", got, want)
		}
		mustDo(t, search.Close())
		// A closed search's handle is gone.
		if _, err := search.Query(background(), "x", nil); err == nil {
			t.Error("a closed search answered a query")
		}
	}
}

func TestOpenFileSearchFailsWithNotFoundForAMissingDirectoryAndInvalidForABadBound(t *testing.T) {
	root := searchTree(t, "file")
	env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: newConnection(t), ID: "pi-env:test", Cwd: root})
	_, err := env.OpenFileSearch(background(), "missing", nil)
	if code := errorCode(err); code != "not_found" {
		t.Errorf("missing: %q", code)
	}
	_, err = env.OpenFileSearch(background(), ".", &FileSearchOptions{MaxEntries: new(int64(0))})
	if code := errorCode(err); code != "invalid" {
		t.Errorf("maxEntries 0: %q", code)
	}
}

func TestOpenFileSearchReportsNotSupportedWithDaemonsReleasedBeforeIt(t *testing.T) {
	root := searchTree(t, "file")
	old := NewConnection(ConnectionOptions{Command: []string{os.Args[0], oldDaemonArg}})
	t.Cleanup(old.Close)
	env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: old, ID: "pi-env:old", Cwd: root})
	_, err := env.OpenFileSearch(background(), ".", nil)
	if code := errorCode(err); code != "not_supported" {
		t.Errorf("an old daemon: %q", code)
	}
}

func TestOpenFileSearchPassesTheMarksOn(t *testing.T) {
	root := searchTree(t, "Développement/pi/x.md", "docs/a")
	env := NewRemoteExecutionEnv(RemoteExecutionEnvOptions{Connection: newConnection(t), ID: "pi-env:test", Cwd: root})
	search, err := env.OpenFileSearch(background(), ".", nil)
	mustDo(t, err)
	defer search.Close()
	settledSearch(t, search, "")
	result, err := search.Query(background(), "dpx", nil)
	mustDo(t, err)
	if want := []FileSearchMatch{{Path: "Développement/pi/x.md", Marks: []int{0, 14, 17}}}; !reflect.DeepEqual(result.Matches, want) {
		t.Errorf("dpx: %+v, want %+v", result.Matches, want)
	}
	// A listing marks only the named directory; the root's has none.
	result, err = search.Query(background(), "", nil)
	mustDo(t, err)
	if want := []FileSearchMatch{{Path: "docs", Dir: true}, {Path: "Développement", Dir: true}}; !reflect.DeepEqual(result.Matches, want) {
		t.Errorf("the root: %+v, want %+v", result.Matches, want)
	}
}
