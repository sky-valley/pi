package daemon

import (
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

// unixSocket is a new Unix stream socket, closed on exec: macOS has no
// SOCK_CLOEXEC, so it is marked under the fork lock, as Go's own sockets are.
func unixSocket() (int, error) {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err == nil {
		unix.CloseOnExec(fd)
	}
	return fd, err
}

// acceptSocket accepts a connection on a listening socket, closed on exec.
func acceptSocket(fd int) (int, error) {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	accepted, _, err := unix.Accept(fd)
	if err == nil {
		unix.CloseOnExec(accepted)
	}
	return accepted, err
}

// peerUID is the user of the process at the other end of a Unix socket
// (getpeereid(3), which reads LOCAL_PEERCRED).
func peerUID(fd int) (int, error) {
	credentials, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	if err != nil {
		return 0, err
	}
	return int(credentials.Uid), nil
}

// knownUserTemp is userTemp's answer once getconf gave one; a failure is not
// kept, so the next call asks again.
var knownUserTemp struct {
	sync.Mutex
	path string
}

// userTemp is macOS's per-user temporary folder (_CS_DARWIN_USER_TEMP_DIR),
// private to the user and short whatever TMPDIR says; ok is false when the
// system can't say it. The Rust daemon calls confstr(3), which only libSystem
// has (it asks opendirectoryd and creates the folder); getconf(1) makes the
// same call without cgo.
func userTemp() (path string, ok bool) {
	knownUserTemp.Lock()
	defer knownUserTemp.Unlock()
	if knownUserTemp.path != "" {
		return knownUserTemp.path, true
	}
	output, err := exec.Command("/usr/bin/getconf", "DARWIN_USER_TEMP_DIR").Output()
	if err != nil || !utf8.Valid(output) {
		return "", false
	}
	path = strings.TrimSuffix(string(output), "\n")
	if len(path) > 1 {
		path = strings.TrimSuffix(path, "/")
	}
	if !strings.HasPrefix(path, "/") {
		return "", false
	}
	knownUserTemp.path = path
	return path, true
}
