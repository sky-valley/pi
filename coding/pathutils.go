package coding

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Tool path resolution, ported from pi's core/tools/path-utils.ts (upstream
// ERNDL-1783: 74be1a014, 0eff2eb14, b6ec42098, 53128d97f, ef38d6842).

// normalizePath ports pi's normalizePath as path-utils.ts expandPath calls it:
// `~` expanded, a file:// URL turned into its path, otherwise as written. It
// does not trim, keeps Unicode spaces (a name may really hold U+3000), and a
// leading "@" is part of the path (e.g. a project's @types/).
func normalizePath(input string) string {
	// expandTilde (default true).
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if input == "~" {
			return home
		}
		if strings.HasPrefix(input, "~/") || (runtime.GOOS == "windows" && strings.HasPrefix(input, "~\\")) {
			return filepath.Join(home, input[2:])
		}
	}
	if strings.HasPrefix(input, "file://") {
		if u, err := url.Parse(input); err == nil {
			return u.Path
		}
	}
	return input
}

// resolveToCwd resolves a possibly-relative path against cwd as written: what
// `write` creates (pi's resolveToCwd over resolvePath: tilde and file://
// expansion).
func resolveToCwd(path, cwd string) string {
	normalized := normalizePath(path)
	if filepath.IsAbs(normalized) {
		return filepath.Clean(normalized)
	}
	base := cwd
	// pi normalizes baseDir too (no unicode opts beyond the defaults).
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if base == "~" {
			base = home
		} else if strings.HasPrefix(base, "~/") {
			base = filepath.Join(home, base[2:])
		}
	}
	return filepath.Clean(filepath.Join(base, normalized))
}

// pathCandidate is one spelling of a path a tool was given, and where it
// places.
type pathCandidate struct {
	// spelling is relative or absolute as given: the path as written, or one
	// varied from it.
	spelling     string
	absolutePath string
}

// readCandidates lists where a path given to a tool that needs an existing
// entry may name one, in the order tried: the path as written, then its
// variants, then the path with its Unicode spaces as plain ones and that
// path's variants. Only the given spelling is varied, never the cwd or home
// folder it is placed in; a file:// URL's decoded path is varied, each spelling
// written back as a URL. Deduplicated by place; the first is the path as
// written. A name that really holds U+3000 or U+00A0 is found as written; a
// model that typed a plain space where the name has U+202F, or the reverse,
// still finds the file.
func readCandidates(filePath, cwd string) []pathCandidate {
	var candidates []pathCandidate
	seen := map[string]bool{}
	for _, spelling := range spellings(filePath) {
		absolutePath := resolveToCwd(spelling, cwd)
		if !seen[absolutePath] {
			seen[absolutePath] = true
			candidates = append(candidates, pathCandidate{spelling: spelling, absolutePath: absolutePath})
		}
	}
	return candidates
}

// spellings is filePath's spellings in the order tried, the path as written
// first; a file URL as given, then its forms.
func spellings(filePath string) []string {
	if strings.HasPrefix(filePath, "file://") {
		return append([]string{filePath}, urlForms(filePath)...)
	}
	return forms(filePath)
}

// urlForms is the changed spellings of file URL href: the forms of its decoded
// path, name by name, each name written back percent-encoded, so its `%`, `\`,
// `?`, `#`, tab or an encoded `/` stays part of it, and the host and a drive
// (`C:`) stay as they are. None for a malformed URL, which placing reports as
// before.
func urlForms(href string) []string {
	u, err := url.Parse(href)
	if err != nil {
		return nil
	}
	parts := strings.Split(u.EscapedPath(), "/")
	names := make([][]string, len(parts))
	for i, part := range parts {
		// pi's decodeURIComponent, which also refuses bytes that are not UTF-8.
		name, err := url.PathUnescape(part)
		if err != nil || !utf8.ValidString(name) {
			return nil
		}
		names[i] = forms(name)
	}
	var changed []string
	seen := map[string]bool{}
	for form := 1; form < len(names[0]); form++ {
		if allUnchanged(names, form) {
			continue
		}
		encoded := make([]string, len(names))
		for i, name := range names {
			encoded[i] = strings.ReplaceAll(encodeURIComponent(name[form]), "%3A", ":")
		}
		varied := *u
		varied.RawPath = strings.Join(encoded, "/")
		// RawPath was just built by encodeURIComponent, so it always unescapes;
		// Path must match it for EscapedPath to keep RawPath.
		varied.Path, _ = url.PathUnescape(varied.RawPath)
		if href := varied.String(); !seen[href] {
			seen[href] = true
			changed = append(changed, href)
		}
	}
	return changed
}

func allUnchanged(names [][]string, form int) bool {
	for _, name := range names {
		if name[form] != name[0] {
			return false
		}
	}
	return true
}

// encodeURIComponent is JavaScript's: every byte of s's UTF-8 percent-encoded
// (upper-case hex) except A–Z a–z 0–9 and - _ . ! ~ * ' ( ).
func encodeURIComponent(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || strings.IndexByte("-_.!~*'()", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0xF])
	}
	return b.String()
}

// unicodeSpaces matches the Unicode spaces a model may type for a plain one, or
// the reverse (pi UNICODE_SPACES: U+00A0, U+2000–U+200A, U+202F, U+205F,
// U+3000).
var unicodeSpaces = regexp.MustCompile(`[\x{00A0}\x{2000}-\x{200A}\x{202F}\x{205F}\x{3000}]`)

// forms is path's variants, then those of path with its Unicode spaces as
// plain ones: as many for every path, in that order (repeats included), so a
// file URL's names are varied alike, form by form. Callers drop the repeats.
func forms(path string) []string {
	return append(variants(path), variants(unicodeSpaces.ReplaceAllString(path, " "))...)
}

const narrowNoBreakSpace = "\u202F"

var macAMPMRe = regexp.MustCompile(`(?i) (AM|PM)\.`)

// variants is filePath and the spellings macOS gives names a model types
// otherwise: a narrow no-break space before AM/PM in screenshot names,
// decomposed (NFD) accents, and a curly apostrophe (`Capture d’écran`). NFD is
// only looked up, never written.
func variants(filePath string) []string {
	decomposed := norm.NFD.String(filePath)
	return []string{
		filePath,
		macAMPMRe.ReplaceAllString(filePath, narrowNoBreakSpace+"$1."),
		decomposed,
		strings.ReplaceAll(filePath, "'", "’"),
		strings.ReplaceAll(decomposed, "'", "’"),
	}
}

// pathProbe asks whether a place names an entry: found if so. An error that
// is fs.ErrNotExist (ENOENT) says it names nothing, as found false does; any
// other error (ENOTDIR, denied, offline) ends the lookup.
type pathProbe func(ctx context.Context, absolutePath string) (found bool, err error)

// pathLookupKind is what findExisting found.
type pathLookupKind int

const (
	// lookupUnchecked: a path with one spelling, which nothing was asked
	// about (the tool's own check answers).
	lookupUnchecked pathLookupKind = iota
	// lookupFound: the probe said the candidate names an entry.
	lookupFound
	// lookupMissing: no spelling names an entry; the candidate is the path as
	// written and err the first absence the probe returned, if it did.
	lookupMissing
	// lookupFailed: the probe failed on the candidate with err.
	lookupFailed
)

// pathLookup is findExisting's answer.
type pathLookup struct {
	kind      pathLookupKind
	candidate pathCandidate
	err       error
}

// errLookupAborted is a lookup's error once its context has ended (pi:
// "Operation aborted").
var errLookupAborted = errors.New("Operation aborted")

// findExisting finds the first of candidates (from readCandidates) that probe
// says names an entry, asked one at a time in order. It returns
// errLookupAborted once ctx ends, checked before and after every probe.
// A single candidate is returned unchecked without consulting ctx (pi's
// shortcut), so callers check ctx themselves then.
func findExisting(ctx context.Context, candidates []pathCandidate, probe pathProbe) (pathLookup, error) {
	written := candidates[0]
	if len(candidates) == 1 {
		return pathLookup{kind: lookupUnchecked, candidate: written}, nil
	}
	var absence error
	for _, candidate := range candidates {
		if ctx.Err() != nil {
			return pathLookup{}, errLookupAborted
		}
		found, err := probe(ctx, candidate.absolutePath)
		if ctx.Err() != nil {
			return pathLookup{}, errLookupAborted
		}
		if err != nil {
			if !isAbsence(err) {
				return pathLookup{kind: lookupFailed, candidate: candidate, err: err}, nil
			}
			if absence == nil {
				absence = err
			}
			continue
		}
		if found {
			return pathLookup{kind: lookupFound, candidate: candidate}, nil
		}
	}
	return pathLookup{kind: lookupMissing, candidate: written, err: absence}, nil
}

// isAbsence reports whether err says a path names nothing: ENOENT (custom
// operations return an error that is fs.ErrNotExist). ENOTDIR is not: a file
// where a folder was expected is an entry, and the lookup stops there.
func isAbsence(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
}

// localEntry probes the local file system: whether an entry is there by
// lstat, so a folder or a dangling link named as written wins over another
// spelling and the tool then reports why it can't use it.
func localEntry(_ context.Context, absolutePath string) (bool, error) {
	_, err := os.Lstat(absolutePath)
	return err == nil, err
}

// accessible probes through custom operations' access check: absence is its
// fs.ErrNotExist error. Found says the check passed, so the tool need not ask
// again.
func accessible(check func(ctx context.Context, absolutePath string) error) pathProbe {
	return func(ctx context.Context, absolutePath string) (bool, error) {
		err := check(ctx, absolutePath)
		return err == nil, err
	}
}

// existing probes through custom operations' exists check: absence is its
// false. Found says the check passed, so the tool need not ask again.
func existing(check func(ctx context.Context, absolutePath string) (bool, error)) pathProbe {
	return pathProbe(check)
}

// findFile finds the file read, edit (and pi's edit preview) work on: the
// first of candidates that names an entry, asked of the local file system by
// lstat (local) or of custom operations through access, then checked with
// access unless that was the probe. It returns the candidate with nil, or
// with what failed on it: the path as written when no spelling names an
// entry. errLookupAborted once ctx ends.
func findFile(ctx context.Context, candidates []pathCandidate, access func(ctx context.Context, absolutePath string) error, local bool) (pathCandidate, error) {
	probe := accessible(access)
	if local {
		probe = localEntry
	}
	lookup, err := findExisting(ctx, candidates, probe)
	if err != nil {
		return candidates[0], err
	}
	if ctx.Err() != nil {
		return lookup.candidate, errLookupAborted
	}
	switch {
	case lookup.kind == lookupFailed:
		return lookup.candidate, lookup.err
	case lookup.kind == lookupMissing:
		if lookup.err == nil {
			// Every probe here reports absence as an error; kept total.
			return lookup.candidate, &fs.PathError{Op: "lstat", Path: lookup.candidate.absolutePath, Err: fs.ErrNotExist}
		}
		return lookup.candidate, lookup.err
	case lookup.kind == lookupFound && !local:
		return lookup.candidate, nil
	}
	return lookup.candidate, access(ctx, lookup.candidate.absolutePath)
}

// lookupFailure is the error a tool reports when asking about candidate failed
// for another reason than its absence.
func lookupFailure(candidate pathCandidate, err error) error {
	return fmt.Errorf("Could not check %s: %w", candidate.absolutePath, err)
}
