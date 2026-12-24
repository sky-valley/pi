//go:build darwin || linux

package daemon

import (
	"strings"
	"testing"
)

func TestTheRuntimeFolderStaysInATemporaryFolderWhosePathsFit(t *testing.T) {
	short := func() (string, bool) { return "/short", true }
	none := func() (string, bool) { return "", false }
	usual := "/var/folders/ab/cdefghijklmnopqrstuvwxyz0123/T"
	// A Nix shell's TMPDIR.
	long := usual + "/nix-shell.AbCdEf"
	longest := socketPathLimit - len(long)
	for _, test := range []struct {
		name    string
		usual   string
		longest int
		short   func() (string, bool)
		want    string
	}{
		{"the default TMPDIR", usual, 40, short, usual},
		{"paths that would not fit go to the short folder", long, longest, short, "/short"},
		{"one byte less fits", long, longest - 1, short, long},
		{"no short folder: the usual one", long, longest, none, long},
	} {
		if got := fittingFolder(test.usual, test.longest, test.short); got != test.want {
			t.Errorf("%s: %q, want %q", test.name, got, test.want)
		}
	}
}

// runtimeFolder must leave room for exactly the longest path a holder binds.
func TestTheRuntimeFolderLeavesRoomForAHoldersPaths(t *testing.T) {
	id := strings.Repeat("a", idLength)
	folder := "/" + scopeName("scope")
	for _, path := range []string{socketPath(folder, id), socketDraft(folder, id)} {
		if len(path) != longestBelow {
			t.Errorf("%s takes %d bytes, longestBelow is %d", path, len(path), longestBelow)
		}
	}
}
