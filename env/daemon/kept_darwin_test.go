package daemon

import (
	"strings"
	"testing"
)

func TestThePerUserTemporaryFolderIsAShortPrivatePath(t *testing.T) {
	folder, ok := userTemp()
	if !ok {
		t.Fatal("macOS did not say its per-user temporary folder")
	}
	if !strings.HasPrefix(folder, "/") || strings.HasSuffix(folder, "/") {
		t.Fatalf("not a bare absolute path: %q", folder)
	}
	if ok, fail := privateFolder(folder, false); !ok || fail != nil {
		t.Fatalf("%s: private %v, %v", folder, ok, fail)
	}
}
