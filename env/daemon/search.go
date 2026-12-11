package daemon

// searchOpen and searchQuery: fuzzy search for files and directories below a
// directory, for @ completion. A search walks its directory once, in the
// background, into memory; queries rank what it holds so far, so the first
// results come while the walk goes on and typing never walks again.
//
// The tree is held as a tree: each entry its parent's index and its name in
// one shared buffer, 12 bytes plus the name (a home folder's 500 000 entries
// in about 20 MB). The walk goes level by level, cheapest directory first:
// hidden directories (a leading ".") count hiddenCost levels deeper. Deferred
// directories (the client's defer names, such as node_modules and caches, and
// on macOS those with the hidden flag, which ~/Library has) are listed but
// read only once a query names them. A bound on the entries then cuts the
// deepest parts of a large tree, never its top. A query naming a directory
// before its last "/" is answered below it, and the walk reads that part
// first.
//
// Ranking follows Codex's file search: nucleo's fzf-like score of the path;
// above it entries whose name matches well; above those files named as the
// query (README for readme, also README.md) or starting with it (Development
// for dev), and the shallowest folder named so (more folders of that name
// would crowd out the files). In that top tier the shallower entry comes
// first, then a name that is the query before one that only starts with it:
// a person typing @dev means Development/ sooner than a DEV.md five folders
// down. Other ties go to the entry the walk found cheapest. An entry whose
// parent's path matches already
// ranks by its own name only. A query passes the entries once, in walk order
// (parents first), carrying each directory's progress through the query's
// words to its entries; nucleo scores only the few entries whose own name
// completes the match.

import (
	"bytes"
	"container/heap"
	"errors"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/sky-valley/pi/env/internal/nucleo"
)

const (
	searchDefaultMaxEntries = 500_000
	// hiddenCost is how many levels deeper a hidden directory's entries
	// count.
	hiddenCost = 3
	// searchWalkers read directories; reads wait on the disk, so a few
	// overlap them well.
	searchWalkers      = 4
	searchDefaultLimit = 20
	searchMaxLimit     = 200
	// tier is above any score of one nucleo atom (a uint16): each tier of
	// name matches outranks the tiers below it.
	tier = math.MaxUint16 + 1
	// exactScore is the base of the top tier, entries named as the query or
	// starting with it (top): above every other tier, also less the most a
	// depth takes off.
	exactScore = 3 * tier
	// nameMatch is what a file name matching less well adds: one matched
	// character's worth (nucleo's SCORE_MATCH), so it wins ties with the
	// same match in a folder's name.
	nameMatch = 16
	// searchRoot is the parent of the root's own entries.
	searchRoot = math.MaxUint32
	// outside is the progress of an entry outside the scope.
	outside = math.MaxUint8
)

// goodName: a file's name matches well when it scores at least this share of
// the query matched against itself. Codex lifts every name match, but a name
// the query is scattered over (devpi in DataModelVersion.plist, 66%) then
// beats a path matching well (Development/pi); a word inside a name
// (viewmodel in ChatViewModel.kt) scores 83%.
var goodName = [2]uint32{3, 4}

// goodFolderName is the same for folders, stricter: the query nearly whole
// in the name (plug in plugins). A folder named loosely (vm in viewmodel,
// 76%) would push out the files the query names (ChatViewModel.kt).
var goodFolderName = [2]uint32{9, 10}

type searchOptions struct {
	// gitignore skips what git ignores inside git work trees.
	gitignore bool
	// exclude names are skipped with everything below them, as is ".git".
	exclude []string
	// deferNames are directories listed but read only when a query names
	// them; "*.ext" matches a suffix.
	deferNames []string
	maxEntries int
}

// corpusEntry is one entry of the tree.
type corpusEntry struct {
	// parent is the directory's index, searchRoot for the root's own
	// entries.
	parent uint32
	// name and length place the name in corpus.names.
	name   uint32
	length uint16
	// cost is the walk's cost of the entry: its depth, hidden names counting
	// hiddenCost more each.
	cost uint8
	dir  bool
}

type corpus struct {
	// names are every entry's name, back to back.
	names []byte
	// entries are in walk order: a directory comes before its entries.
	entries []corpusEntry
	// truncated: maxEntries ended the walk.
	truncated bool
}

// name is entry index's name (UTF-8: names enter decoded).
func (c *corpus) name(index uint32) []byte {
	e := &c.entries[index]
	return c.names[e.name : e.name+uint32(e.length)]
}

// pathInto appends the path of entry index below directory from
// (searchRoot: the searched directory) to path[:0].
func (c *corpus) pathInto(index, from uint32, path []byte) []byte {
	path = path[:0]
	var chain []uint32
	for at := index; at != from && at != searchRoot; at = c.entries[at].parent {
		chain = append(chain, at)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if i < len(chain)-1 {
			path = append(path, '/')
		}
		path = append(path, c.name(chain[i])...)
	}
	return path
}

func (c *corpus) path(index uint32) string { return string(c.pathInto(index, searchRoot, nil)) }

// below reports whether entry index is directory dir or below it.
func (c *corpus) below(index, dir uint32) bool {
	for at := index; at != searchRoot; at = c.entries[at].parent {
		if at == dir {
			return true
		}
	}
	return dir == searchRoot
}

// pendingDir is a directory waiting to be read, with the ignore rules that
// apply to its entries.
type pendingDir struct {
	focused bool
	cost    uint32
	seq     uint64
	// dir is its entry, searchRoot for the searched directory.
	dir     uint32
	ignores *searchIgnores
}

// before orders the queue: the focused, then cheapest, then earliest
// directory first.
func (p *pendingDir) before(q *pendingDir) bool {
	if p.focused != q.focused {
		return p.focused
	}
	if p.cost != q.cost {
		return p.cost < q.cost
	}
	return p.seq < q.seq
}

type pendingHeap []*pendingDir

func (h pendingHeap) Len() int           { return len(h) }
func (h pendingHeap) Less(i, j int) bool { return h[i].before(h[j]) }
func (h pendingHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *pendingHeap) Push(x any)        { *h = append(*h, x.(*pendingDir)) }
func (h *pendingHeap) Pop() any {
	old := *h
	p := old[len(old)-1]
	*h = old[:len(old)-1]
	return p
}

type searchQueue struct {
	pending pendingHeap
	// deferred are directories not read yet, with the ignore rules for
	// their entries.
	deferred map[uint32]*searchIgnores
	// busy counts walkers reading a directory now.
	busy int
	// walkers alive: none once the walk is over, until a query names a
	// deferred directory.
	walkers int
	// focus is the directory queries name now: its part of the tree is read
	// first.
	focus    uint32
	hasFocus bool
	next     uint64
}

func (q *searchQueue) push(c *corpus, dir, cost uint32, ignores *searchIgnores) {
	focused := q.hasFocus && c.below(dir, q.focus)
	heap.Push(&q.pending, &pendingDir{focused: focused, cost: cost, seq: q.next, dir: dir, ignores: ignores})
	q.next++
}

// searchIgnores are gitignore rules in git's precedence: a directory's own
// .gitignore, then its parents' up to the work tree's root, then
// .git/info/exclude, then the global excludes file. The first that matches
// decides.
type searchIgnores struct {
	rules  *gitignore
	parent *searchIgnores
}

func (ig *searchIgnores) ignored(path string, isDir bool) bool {
	for at := ig; at != nil; at = at.parent {
		switch at.rules.matched(path, isDir) {
		case matchIgnore:
			return true
		case matchWhitelist:
			return false
		}
	}
	return false
}

// fileSearch is an open search; closing its handle (or the end of the
// session) stops its walk.
type fileSearch struct {
	root     string
	options  searchOptions
	corpusMu sync.RWMutex
	corpus   corpus
	// queueMu guards queue and stopped; the corpus is never locked inside
	// it: a query holds the corpus while it locks the queue.
	queueMu sync.Mutex
	queue   searchQueue
	wake    *sync.Cond
	stopped bool
}

func (s *fileSearch) close() {
	// Under the queue's lock, so no walker checks the flag and then misses
	// the wake-up.
	s.queueMu.Lock()
	s.stopped = true
	s.wake.Broadcast()
	s.queueMu.Unlock()
}

// openSearch is searchOpen { path, gitignore?, exclude?, defer?, maxEntries? }:
// it starts the walk of path and returns at once.
func openSearch(json any) (*fileSearch, *failure) {
	root, ok := asString(get(json, "path"))
	if !ok {
		return nil, newFailure("EINVAL", "missing field path")
	}
	if hasNul(root) {
		return nil, ioFailure(nulError, "scandir", root)
	}
	st, err := statPath(root)
	if err != nil {
		return nil, ioFailure(err, "scandir", root)
	}
	if !st.isDir() {
		return nil, newFailure("ENOTDIR", "ENOTDIR: not a directory, scandir '"+root+"'").withPath(root)
	}
	options, fail := searchOptionsFromJSON(json)
	if fail != nil {
		return nil, fail
	}
	return startSearch(root, options, min(runtime.GOMAXPROCS(0), searchWalkers)), nil
}

// startSearch is the search of root, walked by walkers goroutines.
func startSearch(root string, options searchOptions, walkers int) *fileSearch {
	var ignores *searchIgnores
	if options.gitignore {
		ignores = inheritedIgnores(root)
	}
	s := &fileSearch{root: root, options: options}
	s.wake = sync.NewCond(&s.queueMu)
	s.queue.deferred = map[uint32]*searchIgnores{}
	s.queue.push(&corpus{}, searchRoot, 0, ignores)
	s.queueMu.Lock()
	s.spawnWalkers(walkers)
	s.queueMu.Unlock()
	return s
}

// spawnWalkers starts count walkers, counted in the queue (whose lock the
// caller holds).
func (s *fileSearch) spawnWalkers(count int) {
	for range count {
		s.queue.walkers++
		go s.walk()
	}
}

func searchOptionsFromJSON(json any) (searchOptions, *failure) {
	names := func(key string) ([]string, *failure) {
		value := get(json, key)
		if value == nil {
			return nil, nil
		}
		list, ok := asStrings(value)
		if !ok {
			return nil, newFailure("EINVAL", "invalid field "+key)
		}
		return list, nil
	}
	maxEntries := uint64(searchDefaultMaxEntries)
	if value := get(json, "maxEntries"); value != nil {
		n, ok := asU64(value)
		if !ok {
			return searchOptions{}, newFailure("EINVAL", "invalid field maxEntries")
		}
		maxEntries = n
	}
	gitignore := true
	if value, ok := asBool(get(json, "gitignore")); ok {
		gitignore = value
	}
	exclude, fail := names("exclude")
	if fail != nil {
		return searchOptions{}, fail
	}
	deferNames, fail := names("defer")
	if fail != nil {
		return searchOptions{}, fail
	}
	// Entry indices are uint32, searchRoot reserved.
	return searchOptions{
		gitignore:  gitignore,
		exclude:    exclude,
		deferNames: deferNames,
		maxEntries: int(min(maxEntries, uint64(searchRoot-1))),
	}, nil
}

// inheritedIgnores are the rules that apply to root's entries from above it:
// those of the work tree it is inside, down to its parent. Nil outside work
// trees, and at a work tree's root (its read starts the rules).
func inheritedIgnores(root string) *searchIgnores {
	above := ancestors(root)
	top := -1
	for i, dir := range above {
		if pathExists(joinPath(dir, ".git")) {
			top = i
			break
		}
	}
	if top < 0 {
		return nil
	}
	ignores := workTreeIgnores(above[top])
	for i := top; i >= 0; i-- {
		ignores = withGitignore(ignores, above[i])
	}
	return ignores
}

// workTreeIgnores are the rules of a work tree rooted at top before any
// .gitignore: the global excludes file and info/exclude.
func workTreeIgnores(top string) *searchIgnores {
	global := &gitignore{}
	if path, ok := globalExcludesPath(); ok {
		if st, err := statPath(path); err == nil && st.isFile() {
			global = newGitignore(top, path)
		}
	}
	return &searchIgnores{
		rules:  newGitignore(top, joinPath(top, ".git/info/exclude")),
		parent: &searchIgnores{rules: global},
	}
}

// withGitignore is ignores with dir's .gitignore in front, when it has one
// with rules.
func withGitignore(ignores *searchIgnores, dir string) *searchIgnores {
	file := joinPath(dir, ".gitignore")
	if st, err := statPath(file); err != nil || !st.isFile() {
		return ignores
	}
	if rules := newGitignore(dir, file); len(rules.rules) > 0 {
		return &searchIgnores{rules: rules, parent: ignores}
	}
	return ignores
}

type foundKind uint8

const (
	foundFile foundKind = iota
	foundDir
	// foundDeferred is a directory read only once a query names it.
	foundDeferred
)

// found is an entry as a walker found it, before the corpus holds it.
type found struct {
	name string
	kind foundKind
	// extra is what it adds to its directory's cost.
	extra uint32
}

// walk is one walker: it takes the next directory, reads it, records its
// entries and queues its directories, until nothing is left, the bound is
// reached, or the search is closed.
func (s *fileSearch) walk() {
	for {
		pending := s.nextDir()
		if pending == nil {
			return
		}
		entries, ignores := s.read(pending)
		first, recorded := s.record(pending, entries)
		s.corpusMu.RLock()
		s.queueMu.Lock()
		s.queue.busy--
		if recorded == len(entries) {
			for offset, entry := range entries {
				index := first + uint32(offset)
				switch entry.kind {
				case foundDir:
					s.queue.push(&s.corpus, index, pending.cost+1+entry.extra, ignores)
				case foundDeferred:
					s.queue.deferred[index] = ignores
				}
			}
		} else {
			s.queue.pending = nil
			s.queue.deferred = map[uint32]*searchIgnores{}
		}
		s.queueMu.Unlock()
		s.corpusMu.RUnlock()
		s.wake.Broadcast()
	}
}

// nextDir is the next directory to read, waiting while others are being
// read (they may queue more); nil once nothing is left (the walker then
// ends).
func (s *fileSearch) nextDir() *pendingDir {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	for {
		if s.stopped {
			s.queue.walkers--
			return nil
		}
		if len(s.queue.pending) > 0 {
			s.queue.busy++
			return heap.Pop(&s.queue.pending).(*pendingDir)
		}
		if s.queue.busy == 0 {
			s.queue.walkers--
			// Nothing can queue more now; the waiting walkers see the same
			// and end too.
			s.wake.Broadcast()
			return nil
		}
		s.wake.Wait()
	}
}

// read is pending's entries in name order, without ignored and excluded
// ones, and the ignore rules for their entries.
func (s *fileSearch) read(pending *pendingDir) ([]found, *searchIgnores) {
	dir := s.root
	if pending.dir != searchRoot {
		s.corpusMu.RLock()
		relative := s.corpus.path(pending.dir)
		s.corpusMu.RUnlock()
		dir = joinPath(s.root, relative)
	}
	f, err := openDir(dir)
	if err != nil {
		return nil, nil
	}
	listing := readDirAll(f)
	f.Close()
	// Names and kinds only, as the Rust daemon keeps them.
	type child struct {
		name  string
		isDir bool
	}
	children := make([]child, 0, len(listing))
	for _, entry := range listing {
		children = append(children, child{entry.Name(), entry.Type().IsDir()})
	}
	listing = nil
	ignores := pending.ignores
	if s.options.gitignore {
		if slices.ContainsFunc(children, func(c child) bool { return c.name == ".git" }) {
			ignores = workTreeIgnores(dir)
		}
		if ignores != nil {
			ignores = withGitignore(ignores, dir)
		}
	}
	entries := make([]found, 0, len(children))
	for _, c := range children {
		if c.name == ".git" || slices.Contains(s.options.exclude, c.name) {
			continue
		}
		full := joinPath(dir, c.name)
		if ignores != nil && ignores.ignored(full, c.isDir) {
			continue
		}
		name := decodeUTF8([]byte(c.name))
		kind := foundFile
		if c.isDir {
			kind = foundDir
			if deferredName(s.options.deferNames, name) || flaggedHidden(full) {
				kind = foundDeferred
			}
		}
		var extra uint32
		if strings.HasPrefix(name, ".") {
			extra = hiddenCost
		}
		entries = append(entries, found{name, kind, extra})
	}
	slices.SortFunc(entries, func(a, b found) int { return strings.Compare(a.name, b.name) })
	return entries, ignores
}

// dirReader is the os.File method readDirAll reads with.
type dirReader interface {
	ReadDir(n int) ([]os.DirEntry, error)
}

// readDirAll is every entry of dir whose kind is known. The Rust daemon skips
// an entry whose kind it cannot read (it lstats one the directory listing
// does not type) and lists the rest; os.File.ReadDir instead stops there,
// returning the entries before it and the lstat's error, and a further call
// carries on after it. Any other error ends the listing, as it ends Rust's.
func readDirAll(dir dirReader) []os.DirEntry {
	var listing []os.DirEntry
	for {
		entries, err := dir.ReadDir(-1)
		listing = append(listing, entries...)
		var pathErr *os.PathError
		if !errors.As(err, &pathErr) || pathErr.Op != "lstat" {
			return listing
		}
	}
}

// deferredName reports whether a directory named name is deferred by
// deferNames (names, "*.ext" suffixes).
func deferredName(deferNames []string, name string) bool {
	for _, pattern := range deferNames {
		if suffix, ok := strings.CutPrefix(pattern, "*"); ok {
			if strings.HasSuffix(name, suffix) {
				return true
			}
		} else if pattern == name {
			return true
		}
	}
	return false
}

// record adds pending's entries to the corpus: the index of the first and
// how many fit (fewer than all once the bound is reached; the walk then
// ends).
func (s *fileSearch) record(pending *pendingDir, entries []found) (uint32, int) {
	s.corpusMu.Lock()
	defer s.corpusMu.Unlock()
	c := &s.corpus
	first := uint32(len(c.entries))
	room := max(s.options.maxEntries-len(c.entries), 0)
	var parentCost uint32
	if pending.dir != searchRoot {
		parentCost = uint32(c.entries[pending.dir].cost)
	}
	recorded := 0
	for _, entry := range entries[:min(room, len(entries))] {
		// Names are at most 255 bytes on every file system.
		length := min(len(entry.name), math.MaxUint16)
		name := uint32(len(c.names))
		c.names = append(c.names, entry.name...)
		c.entries = append(c.entries, corpusEntry{
			parent: pending.dir,
			name:   name,
			length: uint16(length),
			cost:   uint8(min(parentCost+1+entry.extra, math.MaxUint8)),
			dir:    entry.kind != foundFile,
		})
		recorded++
	}
	if recorded < len(entries) {
		c.truncated = true
	}
	return first, recorded
}

// query is searchQuery { handle, query, limit? }: the best matches of what
// the walk found so far.
func (s *fileSearch) query(json any) (object, *failure) {
	text, ok := asString(get(json, "query"))
	if !ok {
		return nil, newFailure("EINVAL", "missing field query")
	}
	limit := uint64(searchDefaultLimit)
	if value := get(json, "limit"); value != nil {
		n, ok := asU64(value)
		if !ok {
			return nil, newFailure("EINVAL", "invalid field limit")
		}
		limit = n
	}
	limit = min(max(limit, 1), searchMaxLimit)
	text = strings.TrimPrefix(text, "./")
	s.corpusMu.RLock()
	defer s.corpusMu.RUnlock()
	c := &s.corpus
	scope, rest := searchScope(c, text)
	s.focus(c, scope)
	s.queueMu.Lock()
	complete := len(s.queue.pending) == 0 && s.queue.busy == 0
	s.queueMu.Unlock()
	var found []rankedIndex
	if rest == "" {
		for _, index := range children(c, scope, int(limit)) {
			found = append(found, rankedIndex{index, false})
		}
	} else {
		found = rank(c, scope, rest, int(limit))
	}
	pattern := nucleo.ParsePattern(rest, nucleo.CaseIgnore, nucleo.NormalizeSmart)
	matcher := nucleo.NewMatcher(nucleo.DefaultConfig().MatchPaths())
	matches := make([]any, 0, len(found))
	for _, f := range found {
		path := c.path(f.index)
		match := object{"path": path, "dir": c.entries[f.index].dir}
		if marks := searchMarks(c, path, scope, pattern, f.byName, matcher); len(marks) > 0 {
			list := make([]any, len(marks))
			for i, mark := range marks {
				list[i] = mark
			}
			match["marks"] = list
		}
		matches = append(matches, match)
	}
	return object{
		"matches":   matches,
		"scanned":   uint64(len(c.entries)),
		"complete":  complete,
		"truncated": c.truncated,
	}, nil
}

// focus reads scope's part of the tree before the rest, and a deferred scope
// at all (starting a walker when the walk was over); searchRoot leaves the
// walk in its own order.
func (s *fileSearch) focus(c *corpus, scope uint32) {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	q := &s.queue
	hasFocus := scope != searchRoot
	if q.hasFocus != hasFocus || hasFocus && q.focus != scope {
		q.focus, q.hasFocus = scope, hasFocus
		for _, p := range q.pending {
			p.focused = hasFocus && c.below(p.dir, scope)
		}
		heap.Init(&q.pending)
	}
	if ignores, ok := q.deferred[scope]; ok {
		delete(q.deferred, scope)
		q.push(c, scope, uint32(c.entries[scope].cost), ignores)
		if q.walkers == 0 {
			s.spawnWalkers(1)
		}
		s.wake.Broadcast()
	}
}

// searchMarks are the UTF-16 offsets into path of the characters the query
// matched, for highlighting: the folder it named (scope, with its "/"), then
// the rest's match, in the entry's name when its name ranked it (byName),
// else in its path below the folder.
func searchMarks(c *corpus, path string, scope uint32, pattern *nucleo.Pattern, byName bool, matcher *nucleo.Matcher) []uint32 {
	chars := []rune(path)
	below := 0
	if scope != searchRoot {
		below = utf8.RuneCountInString(c.path(scope)) + 1
	}
	var found []uint32
	for i := range below {
		found = append(found, uint32(i))
	}
	name := 0
	for i := len(chars) - 1; i >= 0; i-- {
		if chars[i] == '/' {
			name = i + 1
			break
		}
	}
	start := below
	// Positions only: an entry that does not match (the query changed
	// meanwhile) has none.
	var matched []uint32
	if len(pattern.Atoms) == 1 && byName {
		start = max(name, below)
		pattern.Atoms[0].Indices(nucleo.Unicode(chars[start:]), matcher, &matched)
	} else {
		pattern.Indices(nucleo.Unicode(chars[start:]), matcher, &matched)
	}
	for _, index := range matched {
		found = append(found, index+uint32(start))
	}
	slices.Sort(found)
	found = slices.Compact(found)
	// Character positions to UTF-16 offsets, as the client's strings count.
	offsets := make([]uint32, len(chars))
	offset := uint32(0)
	for i, r := range chars {
		offsets[i] = offset
		offset += uint32(utf16.RuneLen(r))
	}
	marks := make([]uint32, 0, len(found))
	for _, index := range found {
		if int(index) < len(offsets) {
			marks = append(marks, offsets[index])
		}
	}
	return marks
}

// searchScope is the directory a query names before its last "/", segment by
// segment (each exactly, else in any case), and the rest of the query below
// it. Segments not found yet stay in the rest (searchRoot and the whole query
// when none is found).
func searchScope(c *corpus, text string) (uint32, string) {
	slash := strings.LastIndexByte(text, '/')
	if slash < 0 {
		return searchRoot, text
	}
	at := uint32(searchRoot)
	rest := text
	for _, segment := range strings.Split(text[:slash], "/") {
		if segment == "" {
			break
		}
		found, exact, folded := false, uint32(0), uint32(0)
		hasFolded := false
		for index := range c.entries {
			e := &c.entries[index]
			if e.parent != at || !e.dir {
				continue
			}
			name := c.name(uint32(index))
			if string(name) == segment {
				exact, found = uint32(index), true
				break
			}
			if !hasFolded && equalFoldASCII(name, segment) {
				folded, hasFolded = uint32(index), true
			}
		}
		switch {
		case found:
			at = exact
		case hasFolded:
			at = folded
		default:
			return at, rest
		}
		rest = strings.TrimLeft(rest[len(segment):], "/")
	}
	return at, rest
}

// equalFoldASCII is str::eq_ignore_ascii_case.
func equalFoldASCII(a []byte, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if lowerASCII(a[i]) != lowerASCII(b[i]) {
			return false
		}
	}
	return true
}

func lowerASCII(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + 32
	}
	return b
}

// children are the entries of directory scope: directories first, hidden
// names last, then by name in lower case.
func children(c *corpus, scope uint32, limit int) []uint32 {
	type keyed struct {
		index  uint32
		file   bool
		hidden bool
		lower  string
	}
	var found []keyed
	for index := range c.entries {
		if c.entries[index].parent == scope {
			name := c.name(uint32(index))
			found = append(found, keyed{uint32(index), !c.entries[index].dir, bytes.HasPrefix(name, []byte(".")), rustToLowercase(string(name))})
		}
	}
	slices.SortStableFunc(found, func(a, b keyed) int {
		if a.file != b.file {
			return boolOrder(a.file)
		}
		if a.hidden != b.hidden {
			return boolOrder(a.hidden)
		}
		return strings.Compare(a.lower, b.lower)
	})
	out := make([]uint32, 0, min(limit, len(found)))
	for _, k := range found[:min(limit, len(found))] {
		out = append(out, k.index)
	}
	return out
}

// boolOrder orders false before true: the order of a that differs from b.
func boolOrder(a bool) int {
	if a {
		return 1
	}
	return -1
}

// rustToLowercase is Rust's str::to_lowercase: İ lowers to "i̇" and a
// capital sigma ending a word to ς.
func rustToLowercase(s string) string {
	if isASCIIString(s) {
		return strings.ToLower(s)
	}
	runes := []rune(s)
	var out strings.Builder
	for i, r := range runes {
		switch r {
		case 'İ':
			out.WriteString("i̇")
		case 'Σ':
			if casedBefore(runes[:i]) && !casedAfter(runes[i+1:]) {
				out.WriteRune('ς')
			} else {
				out.WriteRune('σ')
			}
		default:
			out.WriteRune(unicode.ToLower(r))
		}
	}
	return out.String()
}

func isASCIIString(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// casedBefore and casedAfter are the Final_Sigma context: a cased letter
// before the sigma, across case-ignorable characters, and none after it.
func casedBefore(before []rune) bool {
	for i := len(before) - 1; i >= 0; i-- {
		if !caseIgnorable(before[i]) {
			return cased(before[i])
		}
	}
	return false
}

func casedAfter(after []rune) bool {
	for _, r := range after {
		if !caseIgnorable(r) {
			return cased(r)
		}
	}
	return false
}

func cased(r rune) bool {
	return unicode.IsLower(r) || unicode.IsUpper(r) || unicode.IsTitle(r) ||
		unicode.Is(unicode.Other_Lowercase, r) || unicode.Is(unicode.Other_Uppercase, r)
}

func caseIgnorable(r rune) bool {
	switch r {
	case '\'', '.', ':', '^', '`', 0xB7, 0x387, 0x55F, 0x5F4, 0x2018, 0x2019, 0x2024, 0x2027, 0xFE13, 0xFE52, 0xFE55, 0xFF07, 0xFF0E, 0xFF1A:
		return true
	}
	return unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk)
}

// ranked is a ranked candidate; the smallest is the best: the highest score,
// then the cheapest, then by name and walk order.
type ranked struct {
	score uint32
	cost  uint8
	name  []byte
	index uint32
}

func (a *ranked) compare(b *ranked) int {
	switch {
	case a.score != b.score:
		if a.score > b.score {
			return -1
		}
		return 1
	case a.cost != b.cost:
		return int(a.cost) - int(b.cost)
	}
	if c := bytes.Compare(a.name, b.name); c != 0 {
		return c
	}
	switch {
	case a.index < b.index:
		return -1
	case a.index > b.index:
		return 1
	}
	return 0
}

// worstFirst is a heap of candidates with the worst on top.
type worstFirst []ranked

func (h worstFirst) Len() int           { return len(h) }
func (h worstFirst) Less(i, j int) bool { return h[i].compare(&h[j]) > 0 }
func (h worstFirst) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *worstFirst) Push(x any)        { *h = append(*h, x.(ranked)) }
func (h *worstFirst) Pop() any {
	old := *h
	r := old[len(old)-1]
	*h = old[:len(old)-1]
	return r
}

// best keeps the best limit candidates, and the cheapest folder named as the
// query.
type best struct {
	top       worstFirst
	folder    ranked
	hasFolder bool
	limit     int
}

func (b *best) offer(candidate ranked) {
	if len(b.top) < b.limit {
		heap.Push(&b.top, candidate)
	} else if candidate.compare(&b.top[0]) < 0 {
		b.top[0] = candidate
		heap.Fix(&b.top, 0)
	}
}

// offerFolder takes a top-tier folder (top), so the best such folder is
// kept: the shallowest.
func (b *best) offerFolder(candidate ranked) {
	if !b.hasFolder || candidate.compare(&b.folder) < 0 {
		b.folder, b.hasFolder = candidate, true
	}
}

// rankedIndex is a ranked entry and whether its own name ranked it (a tier
// above the path's score).
type rankedIndex struct {
	index  uint32
	byName bool
}

// sorted is the best first, each with whether its own name ranked it.
func (b *best) sorted() []rankedIndex {
	if b.hasFolder {
		b.top = slices.DeleteFunc(b.top, func(c ranked) bool { return c.index == b.folder.index })
		heap.Init(&b.top)
		b.offer(b.folder)
	}
	slices.SortFunc(b.top, func(x, y ranked) int { return x.compare(&y) })
	out := make([]rankedIndex, len(b.top))
	for i, c := range b.top {
		out[i] = rankedIndex{c.index, c.score >= tier}
	}
	return out
}

// searchQuery is a query prepared for ranking.
type searchQuery struct {
	pattern *nucleo.Pattern
	// name: names count for one plain fuzzy word; a query with a "/" is
	// about paths.
	name *queryName
	// words are the words as lower-case ASCII bytes when all are plain fuzzy
	// ASCII words: the walk-order pass then decides which entries match,
	// else nucleo scores every entry.
	words [][]byte
}

// queryName is the word names are matched against.
type queryName struct {
	atom *nucleo.Atom
	// folded is the word in lower case, for the names that start with it.
	folded []rune
	// length: a name (or a name's stem) of this length that matches is the
	// word itself.
	length int
	// good is the score of a name that matches well: goodName (a folder's
	// goodFolderName) of the word matched against itself.
	good       uint32
	goodFolder uint32
}

func plainAtom(atom *nucleo.Atom) bool { return atom.Kind == nucleo.Fuzzy && !atom.Negative }

func newSearchQuery(pattern *nucleo.Pattern, text string, matcher *nucleo.Matcher) *searchQuery {
	q := &searchQuery{pattern: pattern}
	if len(pattern.Atoms) == 1 && plainAtom(&pattern.Atoms[0]) && !strings.Contains(text, "/") {
		atom := &pattern.Atoms[0]
		perfect, _ := atom.Score(atom.NeedleText(), matcher)
		var folded []rune
		for _, c := range atom.NeedleText().Chars() {
			folded = appendLowercase(folded, c)
		}
		q.name = &queryName{
			atom:       atom,
			folded:     folded,
			length:     atom.NeedleText().Len(),
			good:       uint32(perfect) * goodName[0] / goodName[1],
			goodFolder: uint32(perfect) * goodFolderName[0] / goodFolderName[1],
		}
	}
	// No words (only spaces): nucleo matches every entry.
	if len(pattern.Atoms) == 0 {
		return q
	}
	words := make([][]byte, 0, len(pattern.Atoms))
	for i := range pattern.Atoms {
		atom := &pattern.Atoms[i]
		needle := atom.NeedleText()
		if !plainAtom(atom) || !needle.IsASCII() || needle.Len() >= outside {
			return q
		}
		word := make([]byte, needle.Len())
		for j, c := range needle.Chars() {
			word[j] = lowerASCII(byte(c))
		}
		words = append(words, word)
	}
	q.words = words
	return q
}

// named is how an entry's own name matches the query's word.
type named uint8

const (
	namedNo named = iota
	// namedExact: the name, or its stem before the extension, is the word.
	namedExact
	// namedStarts: the name starts with the word, in any case.
	namedStarts
	// namedGood: at least queryName.good.
	namedGood
	namedWeak
)

func (n *queryName) of(name []byte, buffer *[]rune, dir bool, matcher *nucleo.Matcher) (named, uint32) {
	text := nucleo.NewStr(string(name), buffer)
	score16, ok := n.atom.Score(text, matcher)
	if !ok {
		return namedNo, 0
	}
	score := uint32(score16)
	stem := stemOf(text)
	if text.Len() == n.length || stem.Len() == n.length && scores(n.atom, stem, matcher) {
		return namedExact, score
	}
	if startsFolded(name, n.folded) {
		return namedStarts, score
	}
	good := n.good
	if dir {
		good = n.goodFolder
	}
	if score >= good {
		return namedGood, score
	}
	return namedWeak, score
}

// startsFolded reports whether name starts with folded (lower case) in any
// case.
func startsFolded(name []byte, folded []rune) bool {
	var lowered []rune
	for _, r := range string(name) {
		lowered = appendLowercase(lowered, r)
		if len(lowered) >= len(folded) {
			break
		}
	}
	if len(lowered) < len(folded) {
		return false
	}
	return slices.Equal(lowered[:len(folded)], folded)
}

// appendLowercase appends Rust's char::to_lowercase of r: İ lowers to i and
// a combining dot.
func appendLowercase(out []rune, r rune) []rune {
	if r == 'İ' {
		return append(out, 'i', 0x307)
	}
	return append(out, unicode.ToLower(r))
}

// top is the score of a top-tier entry at cost: the shallower first, then a
// name that is the word (exact) before one that starts with it.
func top(cost uint8, exact bool) uint32 {
	score := exactScore - 2*uint32(cost)
	if exact {
		score++
	}
	return score
}

func scores(atom *nucleo.Atom, haystack nucleo.Str, matcher *nucleo.Matcher) bool {
	_, ok := atom.Score(haystack, matcher)
	return ok
}

// stemOf is name before its extension (README.md: README); a leading dot
// starts no extension.
func stemOf(name nucleo.Str) nucleo.Str {
	chars := name.Chars()
	for i := 1; i < len(chars); i++ {
		if chars[i] == '.' {
			return name.Slice(0, i)
		}
	}
	return name
}

// rank is the best limit entries below scope for text, best first, each
// with whether its own name ranked it.
func rank(c *corpus, scope uint32, text string, limit int) []rankedIndex {
	pattern := nucleo.ParsePattern(text, nucleo.CaseIgnore, nucleo.NormalizeSmart)
	matcher := nucleo.NewMatcher(nucleo.DefaultConfig().MatchPaths())
	query := newSearchQuery(pattern, text, matcher)
	b := &best{limit: limit}
	var path []byte
	var buffer, nameBuffer []rune
	count := len(query.words)
	// Per entry and word: how many of the word's characters its path (below
	// the scope) holds in order, outside the scope outside.
	progress := make([]uint8, len(c.entries)*count)
	for i := range progress {
		progress[i] = outside
	}
	for index := range c.entries {
		entry := &c.entries[index]
		name := c.name(uint32(index))
		inherited := false
		if query.words != nil {
			at := index * count
			from := int(entry.parent) * count
			slots := progress[at : at+count]
			switch {
			case entry.parent == scope:
				for w, word := range query.words {
					slots[w] = advance(0, name, word)
				}
			case entry.parent == searchRoot || progress[from] == outside:
				continue
			default:
				parent := progress[from : from+count]
				inherited = true
				for w, word := range query.words {
					slots[w] = advance(advance(parent[w], []byte("/"), word), name, word)
					inherited = inherited && int(parent[w]) == len(word)
				}
			}
			matched := true
			for w, word := range query.words {
				matched = matched && int(slots[w]) == len(word)
			}
			if !matched {
				continue
			}
		} else if !(scope == searchRoot || c.below(entry.parent, scope)) {
			continue
		}
		candidate := ranked{cost: entry.cost, name: name, index: uint32(index)}
		if !inherited {
			path = c.pathInto(uint32(index), scope, path)
			score, ok := query.pattern.Score(nucleo.NewStr(string(path), &buffer), matcher)
			if !ok {
				continue
			}
			candidate.score = score
		}
		kind, score := namedNo, uint32(0)
		if query.name != nil {
			kind, score = query.name.of(name, &nameBuffer, entry.dir, matcher)
		}
		switch {
		case (kind == namedExact || kind == namedStarts) && entry.dir:
			// One folder of the word's name rises (the cheapest): more of
			// them would push out the files named so. The others keep their
			// path's score.
			folder := candidate
			folder.score = top(entry.cost, kind == namedExact)
			b.offerFolder(folder)
		case kind == namedExact:
			candidate.score = top(entry.cost, true)
		case kind == namedStarts:
			candidate.score = top(entry.cost, false)
		case kind == namedGood:
			candidate.score = tier + score
		case kind == namedWeak && !entry.dir && !inherited:
			candidate.score = max(candidate.score, score+nameMatch)
		}
		if !inherited || candidate.score >= tier {
			b.offer(candidate)
		}
	}
	return b.sorted()
}

// advance moves done characters of the lower-case ASCII word matched in
// order on over text, in any case.
func advance(done uint8, text []byte, word []byte) uint8 {
	d := int(done)
	for _, c := range text {
		if d == len(word) {
			break
		}
		if lowerASCII(c) == word[d] {
			d++
		}
	}
	return uint8(d)
}
