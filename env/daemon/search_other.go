//go:build !darwin

package daemon

// flaggedHidden: only macOS hides directories by a flag.
func flaggedHidden(string) bool { return false }
