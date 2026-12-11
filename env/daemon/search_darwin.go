package daemon

import "golang.org/x/sys/unix"

// flaggedHidden reports whether macOS hides a directory by a flag instead of
// a name (~/Library).
func flaggedHidden(path string) bool {
	const ufHidden = 0x8000
	var st unix.Stat_t
	return unix.Lstat(path, &st) == nil && st.Flags&ufHidden != 0
}
