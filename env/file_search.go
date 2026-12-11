package env

import (
	"context"
	"encoding/json"
)

// OpenFileSearch through the daemon (searchOpen, searchQuery,
// docs/protocol.md): the walk and the ranking run in the daemon, next to the
// files; only the best matches of each query cross the connection.

// FileSearchOptions say what OpenFileSearch searches (Durable's
// FileSearchOptions). Nil fields take the daemon's defaults.
type FileSearchOptions struct {
	// Gitignore is as ListFilesOptions.Gitignore; nil is true. Hidden
	// entries are always searched.
	Gitignore *bool
	// Exclude names entries to skip with everything below them.
	Exclude []string
	// Defer names directories that are listed but read only once a query
	// names them (node_modules/), such as dependencies and caches; "*.ext"
	// matches a suffix (*.app). Directories the system hides by a flag
	// (macOS's ~/Library) are deferred too.
	Defer []string
	// MaxEntries is the most entries the search holds; nil is 500 000. The
	// walk reads shallow and visible directories first.
	MaxEntries *int64
}

// FileSearchMatch is one match of a FileSearch query.
type FileSearchMatch struct {
	// Path is relative to the searched directory, with / separators on
	// every system.
	Path string `json:"path"`
	// Dir reports a directory; a symbolic link is not followed and counts
	// as a file.
	Dir bool `json:"dir"`
	// Marks are the UTF-16 offsets into Path of the characters the query
	// matched, ascending, for highlighting; nil for none.
	Marks []int `json:"marks,omitempty"`
}

// FileSearchResult is the answer to a FileSearch query.
type FileSearchResult struct {
	// Matches are best first.
	Matches []FileSearchMatch
	// Scanned is the entries the search holds so far.
	Scanned int64
	// Complete reports that the walk is over: later queries see no more
	// entries.
	Complete bool
	// Truncated reports that MaxEntries ended the walk.
	Truncated bool
}

// FileSearchQueryOptions are the optional parts of a query.
type FileSearchQueryOptions struct {
	// Limit is the most matches; nil is 20.
	Limit *int64
}

// FileSearch is a fuzzy search below a directory (Durable's FileSearch): its
// walk runs in the background until it completes or the search is closed;
// each query ranks what it found so far.
type FileSearch interface {
	// Query returns the best entries for text: fzf-like matching of the
	// path, files whose name matches first, then the best directory named
	// exactly text above them. A text naming a directory before its last
	// "/" (src/ma) is matched below that directory, whose part of the tree
	// the walk then reads first; an empty rest lists the directory's own
	// entries, directories first. Space-separated words and fzf's ', ^, $
	// and ! apply.
	Query(ctx context.Context, text string, options *FileSearchQueryOptions) (FileSearchResult, error)
	// Close ends the search; it is best-effort.
	Close() error
}

// openFileSearchOver opens a search of the absolute directory path through
// the daemon: it fails with not_supported if the daemon cannot search (a
// release before searchOpen).
func openFileSearchOver(ctx context.Context, connection *Connection, path string, options *FileSearchOptions) (FileSearch, error) {
	if options == nil {
		options = &FileSearchOptions{}
	}
	if options.MaxEntries != nil && (*options.MaxEntries < 1 || *options.MaxEntries > maxSafeInteger) {
		return nil, &FileError{Code: FileInvalid, Message: "maxEntries must be a positive safe integer", Path: path}
	}
	if failure := abortResult(ctx, path); failure != nil {
		return nil, failure
	}
	info, err := connection.Info(ctx)
	if err != nil {
		return nil, toFileError(err, path)
	}
	if !info.hasFeature("search") {
		return nil, &FileError{Code: FileNotSupported, Message: "The pi-env daemon cannot search files; update it", Path: path}
	}
	// Fields left out are not sent; the daemon applies the defaults.
	fields := object{}.with("path", path)
	if options.Gitignore != nil {
		fields = fields.with("gitignore", *options.Gitignore)
	}
	if options.Exclude != nil {
		fields = fields.with("exclude", options.Exclude)
	}
	if options.Defer != nil {
		fields = fields.with("defer", options.Defer)
	}
	if options.MaxEntries != nil {
		fields = fields.with("maxEntries", *options.MaxEntries)
	}
	reply, err := connection.Request(ctx, "searchOpen", fields, nil)
	if err != nil {
		return nil, toFileError(err, path)
	}
	var opened struct {
		Handle int64 `json:"handle"`
	}
	_ = json.Unmarshal(reply.JSON, &opened)
	return &remoteFileSearch{connection: connection, handle: opened.Handle, session: reply.Session, path: path}, nil
}

// remoteFileSearch is a search open in one daemon session: a lost connection
// ends it (queries then fail; open a new one).
type remoteFileSearch struct {
	connection *Connection
	handle     int64
	session    int
	path       string
}

func (s *remoteFileSearch) Query(ctx context.Context, text string, options *FileSearchQueryOptions) (FileSearchResult, error) {
	if failure := abortResult(ctx, s.path); failure != nil {
		return FileSearchResult{}, failure
	}
	fields := object{}.with("handle", s.handle).with("query", text)
	if options != nil && options.Limit != nil {
		fields = fields.with("limit", *options.Limit)
	}
	reply, err := s.connection.Request(ctx, "searchQuery", fields, &RequestOptions{Session: s.session})
	if err != nil {
		return FileSearchResult{}, toFileError(err, s.path)
	}
	// The daemon's reply (docs/protocol.md searchQuery).
	var result struct {
		Matches   []FileSearchMatch `json:"matches"`
		Scanned   int64             `json:"scanned"`
		Complete  bool              `json:"complete"`
		Truncated bool              `json:"truncated"`
	}
	_ = json.Unmarshal(reply.JSON, &result)
	return FileSearchResult{Matches: result.Matches, Scanned: result.Scanned, Complete: result.Complete, Truncated: result.Truncated}, nil
}

func (s *remoteFileSearch) Close() error {
	_, _ = s.connection.Request(context.Background(), "close", object{}.with("handle", s.handle), &RequestOptions{Session: s.session})
	return nil
}
