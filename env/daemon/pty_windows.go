package daemon

// Terminals are not supported on Windows yet.

// terminal is never made on Windows: it runs no pty (runPty answers
// ENOTSUP) and keeps no terminals (kept_windows.go), so ptyWrite, ptyResize
// and ptyForeground find no terminal and fail with EBADF. The type and its
// methods exist for the code the systems share.
type terminal struct {
	input *queue[input]
	pid   int
	kept  *attachment
}

func (t *terminal) setSize(uint16, uint16) error { return nil }

func (t *terminal) foreground() (int, bool, error) { return 0, false, nil }

func runPty(uint32, ptyRequest, *output, *control, *groups, *terminals) (object, *failure) {
	return nil, newFailure("ENOTSUP", "Terminals are not supported on this system yet")
}
