package coding

import (
	"errors"
	"io/fs"
	"path/filepath"
	"sync"
	"syscall"
)

// The file mutation queue serializes mutating operations that target the same
// file, keyed by resolved (symlink-followed) path, in registration order, while
// operations on different files run in parallel. Port of pi's
// file-mutation-queue.ts: each key's tail is a channel closed when the last
// mutation registered on it has finished, where pi chains promises. A
// registration waits on the tails of all its keys and becomes their new tail;
// entries are deleted once drained so the map does not grow without bound.
var (
	// mutationRegistration serializes key computation and registration, pi's
	// registrationQueue. It orders mutations by arrival at this lock, which for
	// parallel tool calls is not the order the model issued them: pi registers
	// synchronously in request order (K-gap in docs/UPSTREAM.md).
	mutationRegistration sync.Mutex
	mutationMu           sync.Mutex
	mutationQueues       = map[string]chan struct{}{}
)

// isMissingPathError mirrors pi's isMissingPathError (ENOENT or ENOTDIR). A
// key, not a lookup (isAbsence): a path under a file (ENOTDIR) has no real
// path either.
func isMissingPathError(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

func mutationQueueKey(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	// Follow symlinks so two paths to the same file share a queue. Missing
	// paths (file not created yet) fall back to the absolute path; any other
	// realpath error propagates like pi's getMutationQueueKey. Both fold
	// platform casing: a missing file has no real path, so on Windows `a.txt`
	// and `A.txt` would otherwise get separate queues for one file (upstream
	// ef78485a9).
	real, err := filepath.EvalSymlinks(abs)
	if err == nil {
		return pathComparisonKey(real), nil
	}
	if isMissingPathError(err) {
		return pathComparisonKey(abs), nil
	}
	return "", err
}

// withFileMutationQueue runs fn after every mutation of path requested before
// it.
func withFileMutationQueue[T any](path string, fn func() (T, error)) (T, error) {
	return withFileMutationQueues([]string{path}, fn)
}

// withFileMutationQueues runs fn after every mutation of any of paths
// registered before it, in registration order: for a tool that picks its file among
// a path's spellings (readCandidates) inside fn. The first is the path as
// written; the others are places the lookup may pick, and one that doesn't
// resolve (a link loop, a name too long) is queued by its lexical place, so it
// never fails the mutation: the lookup reports what is wrong with the place it
// picks. Operations whose files share none of these still run in parallel.
func withFileMutationQueues[T any](paths []string, fn func() (T, error)) (T, error) {
	mutationRegistration.Lock()
	keys, err := mutationQueueKeys(paths)
	if err != nil {
		mutationRegistration.Unlock()
		var zero T
		return zero, err
	}
	done := make(chan struct{})
	waits := make([]chan struct{}, 0, len(keys))

	mutationMu.Lock()
	for _, key := range keys {
		if tail, ok := mutationQueues[key]; ok {
			waits = append(waits, tail)
		}
		mutationQueues[key] = done
	}
	mutationMu.Unlock()
	mutationRegistration.Unlock()

	for _, wait := range waits {
		<-wait
	}
	defer func() {
		mutationMu.Lock()
		for _, key := range keys {
			if mutationQueues[key] == done {
				delete(mutationQueues, key)
			}
		}
		mutationMu.Unlock()
		close(done)
	}()
	return fn()
}

// mutationQueueKeys is paths' queue keys, deduplicated. Only the first path's
// (the path as written) can fail; another that doesn't resolve is keyed by its
// lexical place.
func mutationQueueKeys(paths []string) ([]string, error) {
	keys := make([]string, 0, len(paths))
	seen := map[string]bool{}
	for i, path := range paths {
		key, err := mutationQueueKey(path)
		if err != nil {
			if i == 0 {
				return nil, err
			}
			key = pathComparisonKey(path)
		}
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys, nil
}
