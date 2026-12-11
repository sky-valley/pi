package daemon

import (
	"fmt"
	"os"
)

// Kept terminals need Unix: hello does not list keptPty, and pty with keep,
// ptyAttach, ptyList and ptyClose fail with ENOTSUP.

// keptFeatures: none on Windows.
var keptFeatures []string

func keptUnsupported() *failure {
	return newFailure("ENOTSUP", "Kept terminals are not supported on this system")
}

// keptStart is pty with keep.
func keptStart(uint32, any, *output, *control, *terminals) (object, *failure) {
	return nil, keptUnsupported()
}

// keptAttach is ptyAttach.
func keptAttach(uint32, any, *output, *control, *terminals) (object, *failure) {
	return nil, keptUnsupported()
}

// keptList is ptyList.
func keptList(any) (object, *failure) { return nil, keptUnsupported() }

// keptClose is ptyClose.
func keptClose(any) (object, *failure) { return nil, keptUnsupported() }

// hold: Windows has no holders, so `pi-env hold` is no command there.
func hold([]string) int {
	fmt.Fprintln(os.Stderr, usage)
	return 2
}

// attachment is an attachment to a kept terminal, which Windows never makes.
type attachment struct{}

func (*attachment) write([]byte) (object, *failure)          { return nil, keptUnsupported() }
func (*attachment) resize(uint16, uint16) (object, *failure) { return nil, keptUnsupported() }
func (*attachment) foreground(uint32) *failure               { return keptUnsupported() }
