package daemon

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/sky-valley/pi/env/internal/frame"
)

// Ported from the tests of upstream's packages/env/daemon/src/staged.rs
// (011a543e56).

func stage(t *testing.T, path string, size uint64, first string) *stagedWrite {
	t.Helper()
	w, fail := newStagedWrite(path, true, size, []byte(first))
	if fail != nil {
		t.Fatal(fail)
	}
	t.Cleanup(w.close)
	return w
}

func expectCode(t *testing.T, what string, fail *failure, want string) {
	t.Helper()
	got := ""
	if fail != nil {
		got = fail.code
	}
	if got != want {
		t.Errorf("%s: code %q, want %q", what, got, want)
	}
}

func expectFile(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Errorf("%s holds %q (%v), want %q", path, got, err, want)
	}
}

func target(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStagedWriteWritesChunksInAnyOrderAtCommit(t *testing.T) {
	path := target(t, "before")
	w := stage(t, path, 9, "abc")
	expectCode(t, "last", w.put(6, []byte("ghi")), "")
	expectCode(t, "middle", w.put(3, []byte("def")), "")
	expectFile(t, path, "before")
	expectCode(t, "commit", w.commit(), "")
	expectFile(t, path, "abcdefghi")
}

func TestStagedWriteRefusesChunksOutsideTheSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.txt")
	w := stage(t, path, 6, "abc")
	expectCode(t, "past the end", w.put(4, []byte("def")), "EINVAL")
	expectCode(t, "largest offset", w.put(1<<64-1, []byte("x")), "EINVAL")
	_, fail := newStagedWrite(path, true, 2, []byte("abc"))
	expectCode(t, "first chunk above the size", fail, "EINVAL")
}

func TestStagedWriteRefusesAChunkOverAnother(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.txt")
	w := stage(t, path, 9, "abc")
	expectCode(t, "second", w.put(3, []byte("def")), "")
	expectCode(t, "same again", w.put(3, []byte("def")), "EINVAL")
	expectCode(t, "into it", w.put(5, []byte("xyz")), "EINVAL")
	expectCode(t, "over the first", w.put(0, []byte("ab")), "EINVAL")
	// Otherwise a gap could pass as complete.
	expectCode(t, "commit", w.commit(), "EINVAL")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the refused commit made the file (%v)", err)
	}
}

func TestStagedWriteRefusesToCommitIncomplete(t *testing.T) {
	path := target(t, "before")
	w := stage(t, path, 6, "abc")
	expectCode(t, "commit", w.commit(), "EINVAL")
	expectFile(t, path, "before")
}

// TestStagedWriteTakesManyChunksAtOnce: the worker pool places chunks
// concurrently and in any order.
func TestStagedWriteTakesManyChunksAtOnce(t *testing.T) {
	const chunk, chunks = 1000, 200
	content := make([]byte, chunk*chunks)
	for i := range content {
		content[i] = byte(rand.Uint32())
	}
	path := target(t, "before")
	w := stage(t, path, uint64(len(content)), "")
	var wg sync.WaitGroup
	for _, i := range rand.Perm(chunks) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			expectCode(t, "chunk", w.put(uint64(i*chunk), content[i*chunk:(i+1)*chunk]), "")
		}()
	}
	wg.Wait()
	expectCode(t, "commit", w.commit(), "")
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, content) {
		t.Errorf("the file differs from the chunks (%v)", err)
	}
}

// TestStagedWriteTooLargeForThisMachineKeepsTheDaemon: a size from the wire
// that cannot be reserved fails its request, and the daemon goes on.
func TestStagedWriteTooLargeForThisMachineKeepsTheDaemon(t *testing.T) {
	d := startDaemon(t, testedDaemon())
	path := jsonEscape(filepath.Join(t.TempDir(), "file"))
	refused := `3 {"code":"ENOMEM","message":"ENOMEM: staged write too large for this machine","path":"` + path + `"}` + "\n"
	// The second fits Go's int but no address space.
	for _, size := range []string{"18446744073709551615", "9223372036854775807"} {
		expectFrames(t, size, d.request(`{"op":"write","path":"`+path+`","stage":true,"size":`+size+`}`, nil), refused)
	}
	// 64 TiB passes make's own limit, so make would end the daemon; a system
	// that promises more memory than it has may grant it.
	reply := d.request(`{"op":"write","path":"`+path+`","stage":true,"size":70368744177664}`, nil)
	if reply[0].Kind != frame.Result {
		expectFrames(t, "64 TiB", reply, refused)
	}
	if reply := d.request(`{"op":"hello","protocol":1}`, nil); len(reply) != 1 || reply[0].Kind != frame.Result {
		t.Errorf("the daemon stopped answering: %v", reply)
	}
}

// TestStageChunkKeepsTheContentThroughAClose: a chunk being placed when its
// handle is closed finishes on the content, which is freed only after it.
func TestStageChunkKeepsTheContentThroughAClose(t *testing.T) {
	w, fail := newStagedWrite("unused", true, 6, []byte("abc"))
	if fail != nil {
		t.Fatal(fail)
	}
	s := &server{handles: map[uint64]*entry{}}
	s.nextHandle.Store(1)
	id, fail := s.insert(w)
	if fail != nil {
		t.Fatal(fail)
	}
	e := s.handles[id]
	users := func() int {
		s.mu.Lock()
		defer s.mu.Unlock()
		return e.users
	}
	w.mu.Lock() // holds the chunk in put
	placed := make(chan *failure, 1)
	go func() {
		_, fail := s.stageChunk(map[string]any{"handle": json.Number("1"), "offset": json.Number("3")}, []byte("def"))
		placed <- fail
	}()
	for deadline := time.Now().Add(5 * time.Second); users() != 2; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			w.mu.Unlock()
			t.Fatal("the chunk does not hold its handle")
		}
	}
	s.closeHandles()
	if w.content == nil {
		t.Error("the content was freed under the chunk")
	}
	w.mu.Unlock()
	expectCode(t, "chunk", <-placed, "")
	if w.content != nil {
		t.Error("the content was not freed after the last chunk")
	}
}
