package daemon

import "golang.org/x/sys/unix"

// unixSocket is a new Unix stream socket, closed on exec.
func unixSocket() (int, error) {
	return unix.Socket(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
}

// acceptSocket accepts a connection on a listening socket, closed on exec.
func acceptSocket(fd int) (int, error) {
	accepted, _, err := unix.Accept4(fd, unix.SOCK_CLOEXEC)
	return accepted, err
}

// peerUID is the user of the process at the other end of a Unix socket.
func peerUID(fd int) (int, error) {
	credentials, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil {
		return 0, err
	}
	return int(credentials.Uid), nil
}

// userTemp is macOS's per-user temporary folder; Linux has none.
func userTemp() (string, bool) { return "", false }
