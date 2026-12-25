package daemon

import (
	"math"
	"slices"
	"sync"
)

// stagedWrite is one staged writeFile (write with stage): the daemon keeps its
// chunks in memory and writes the target only when the client commits, so a
// connection lost or a write aborted midway leaves the target as it was.
type stagedWrite struct {
	path    string
	parents bool

	mu sync.Mutex
	// content is reserved outside Go's heap (reserveMemory) and freed by
	// close, once no request uses the handle.
	content []byte
	// filled holds the ranges received so far, by start; they never overlap,
	// so received tells whether everything arrived.
	filled   []span
	received int
}

// span is the half-open range [start, end) of a staged write's content.
type span struct{ start, end int }

// newStagedWrite is a staged write of size bytes with first at its start;
// nothing on disk changes yet. The caller closes it.
func newStagedWrite(path string, parents bool, size uint64, first []byte) (*stagedWrite, *failure) {
	w := &stagedWrite{path: path, parents: parents}
	// size comes from the wire: a size this machine cannot hold fails the
	// request. make would end the daemon instead: Go cannot recover from an
	// allocation the system refuses.
	content, ok := reserve(size)
	if !ok {
		return nil, newFailure("ENOMEM", "ENOMEM: staged write too large for this machine").withPath(path)
	}
	w.content = content
	if fail := w.put(0, first); fail != nil {
		w.close()
		return nil, fail
	}
	return w, nil
}

// reserve is size zeroed bytes outside Go's heap, nil for none, or false when
// this machine cannot hold them.
func reserve(size uint64) ([]byte, bool) {
	if size == 0 {
		return nil, true
	}
	if size > math.MaxInt {
		return nil, false
	}
	content, err := reserveMemory(int(size))
	return content, err == nil
}

// close frees the content. The handle table calls it when the last request
// using the handle is done.
func (w *stagedWrite) close() {
	if w.content != nil {
		freeMemory(w.content)
		w.content = nil
	}
}

// put copies chunk to offset. Chunks carry their offset, so they need no
// ordering on the worker pool; a chunk outside the size or over one already
// placed fails with EINVAL.
func (w *stagedWrite) put(offset uint64, chunk []byte) *failure {
	w.mu.Lock()
	defer w.mu.Unlock()
	size := uint64(len(w.content))
	if offset > size || uint64(len(chunk)) > size-offset {
		return w.misplaced()
	}
	placed := span{int(offset), int(offset) + len(chunk)}
	// next is the first range starting after placed does, so the one before
	// it is the last starting no later.
	next, _ := slices.BinarySearchFunc(w.filled, placed.start, func(s span, start int) int {
		if s.start <= start {
			return -1
		}
		return 1
	})
	if next > 0 && w.filled[next-1].end > placed.start || next < len(w.filled) && w.filled[next].start < placed.end {
		return w.misplaced()
	}
	if len(chunk) == 0 {
		return nil
	}
	copy(w.content[placed.start:], chunk)
	w.filled = slices.Insert(w.filled, next, placed)
	w.received += len(chunk)
	return nil
}

func (w *stagedWrite) misplaced() *failure {
	return newFailure("EINVAL", "chunk outside the staged size or over another").withPath(w.path)
}

// commit writes the whole content to the target as write does; it refuses
// before touching the target if bytes are missing.
func (w *stagedWrite) commit() *failure {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.received != len(w.content) {
		return newFailure("EINVAL", "staged write is incomplete").withPath(w.path)
	}
	f, fail := writeOp(w.path, false, w.parents, w.content)
	if fail != nil {
		return fail
	}
	f.Close()
	return nil
}

// stageChunk places a chunk of a staged write.
func (s *server) stageChunk(json any, payload []byte) (object, *failure) {
	id, fail := number(json, "handle")
	if fail != nil {
		return nil, fail
	}
	s.mu.Lock()
	e := s.handles[id]
	staged, fail := stagedIn(e)
	if fail != nil {
		s.mu.Unlock()
		return nil, fail
	}
	e.users++
	s.mu.Unlock()
	defer s.release(e)
	offset, fail := number(json, "offset")
	if fail != nil {
		return nil, fail
	}
	if fail := staged.put(offset, payload); fail != nil {
		return nil, fail
	}
	return object{}, nil
}

// commit writes a staged write's content to its target and drops the handle.
// It is taken out of the table first, so a second commit cannot write again; a
// failed commit leaves nothing to retry, as a failed write would.
func (s *server) commit(json any) (object, *failure) {
	id, fail := number(json, "handle")
	if fail != nil {
		return nil, fail
	}
	s.mu.Lock()
	e := s.handles[id]
	staged, fail := stagedIn(e)
	if fail != nil {
		s.mu.Unlock()
		return nil, fail
	}
	delete(s.handles, id)
	s.mu.Unlock()
	defer s.release(e)
	if fail := staged.commit(); fail != nil {
		return nil, fail
	}
	return object{}, nil
}

// stagedIn is the staged write of a handle table entry, nil for an unknown
// handle.
func stagedIn(e *entry) (*stagedWrite, *failure) {
	if e == nil {
		return nil, newFailure("EBADF", "unknown handle")
	}
	staged, ok := e.handle.(*stagedWrite)
	if !ok {
		return nil, newFailure("EBADF", "not a staged write handle")
	}
	return staged, nil
}
