//go:build darwin || linux

package daemon

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// Where kept terminals live: the user's private runtime folder, a folder per
// scope in it, and each holder's socket and metadata file there; and the
// checks around them (folder ownership, socket path length, the peer's user).

const (
	// idAlphabet are the characters of a terminal id: lowercase base32 (256
	// is a multiple of 32, so every character is equally likely).
	idAlphabet = "abcdefghijklmnopqrstuvwxyz234567"
	idLength   = 12
	// scopeNameLength is the hex characters of a scope folder's name: short,
	// since a socket path is at most 103 bytes on macOS, whose TMPDIR takes
	// about 49 of them. The scope itself is checked by the holder, so a
	// collision does not mix scopes.
	scopeNameLength = 12
)

// longestBelow is the longest path a holder binds below the runtime folder:
// "/<scope name>/<id>.bind" (its socket's ".sock" is as long).
const longestBelow = 1 + scopeNameLength + 1 + idLength + len(".bind")

// runtimeFolder is pi-env-<uid> in the temporary folder (tempFolder: TMPDIR,
// or on macOS the per-user one when that is too long), never XDG_RUNTIME_DIR:
// systemd-logind removes that folder when the user's last session ends (an
// SSH connection dropping), and the next connection would not find the
// holders.
func runtimeFolder() string {
	name := "pi-env-" + strconv.Itoa(os.Getuid())
	return joinPath(tempFolder(1+len(name)+longestBelow), name)
}

// tempFolder is the temporary folder the runtime folder is in, whose socket
// paths take at most longest more bytes: TMPDIR's when they fit a socket
// address; on macOS, where TMPDIR may name a long folder (a Nix shell's), else
// the per-user temporary folder, short and private whatever the environment
// says. Elsewhere TMPDIR's also when too long: checkSocketPath then refuses,
// naming the path.
func tempFolder(longest int) string { return fittingFolder(tmpdir(), longest, userTemp) }

// fittingFolder is usual when paths longest bytes below it fit a socket
// address, else short's folder (usual without one).
func fittingFolder(usual string, longest int, short func() (string, bool)) string {
	if len(usual)+longest < socketPathLimit {
		return usual
	}
	if folder, ok := short(); ok {
		return folder
	}
	return usual
}

// scopePath is the path alone, for the holder's arguments; check both
// folders before using them (scopeFolder).
func scopePath(scope string) string { return joinPath(runtimeFolder(), scopeName(scope)) }

// scopeFolder is the private folder of scope's kept terminals; ok is false
// when it is missing. A holder creates it and the runtime folder (mode 0700,
// create) just before binding; another holder may remove the empty folder
// before it is seen. Either folder existing but not a directory of this user
// closed to others fails with EACCES.
func scopeFolder(scope string, create bool) (folder string, ok bool, fail *failure) {
	root := runtimeFolder()
	if ok, fail := privateFolder(root, create); !ok || fail != nil {
		return "", false, fail
	}
	folder = joinPath(root, scopeName(scope))
	ok, fail = privateFolder(folder, create)
	if !ok || fail != nil {
		return "", false, fail
	}
	return folder, true, nil
}

// scopeName is the scope folder's name: the start of the scope's SHA-256 in
// hex.
func scopeName(scope string) string {
	digest := sha256.Sum256([]byte(scope))
	return hex.EncodeToString(digest[:])[:scopeNameLength]
}

// privateFolder reports whether the folder exists (created first with
// create); EACCES unless it is a directory (not a link) of this user that
// nobody else may enter.
func privateFolder(path string, create bool) (bool, *failure) {
	if create {
		err := retry(func() error { return unix.Mkdir(path, 0o700) })
		if err != nil && err != unix.EEXIST {
			return false, ioFailure(err, "mkdir", path)
		}
	}
	var st unix.Stat_t
	if err := retry(func() error { return unix.Lstat(path, &st) }); err != nil {
		if err == unix.ENOENT {
			return false, nil
		}
		return false, ioFailure(err, "lstat", path)
	}
	if uint32(st.Mode)&unix.S_IFMT != unix.S_IFDIR || int(st.Uid) != os.Getuid() || st.Mode&0o077 != 0 {
		return false, newFailure("EACCES", "Refusing the kept terminals' folder "+path+": it must be a directory owned by this user with mode 0700").withPath(path)
	}
	return true, nil
}

// newTerminalID is a new random terminal id.
func newTerminalID() string {
	random := make([]byte, idLength)
	rand.Read(random) // never fails (crypto/rand)
	id := make([]byte, idLength)
	for i, b := range random {
		id[i] = idAlphabet[int(b)%len(idAlphabet)]
	}
	return string(id)
}

// validTerminalID reports whether id can name a terminal (and so no path
// outside its folder).
func validTerminalID(id string) bool {
	if len(id) != idLength {
		return false
	}
	for i := range len(id) {
		if strings.IndexByte(idAlphabet, id[i]) < 0 {
			return false
		}
	}
	return true
}

// socketPath is the holder's socket.
func socketPath(folder, id string) string { return joinPath(folder, id+".sock") }

// metadataPath is the holder's metadata file (docs/protocol.md).
func metadataPath(folder, id string) string { return joinPath(folder, id+".json") }

// socketDraft is where the holder binds its socket before renaming it into
// place, so a socket at socketPath always listens.
func socketDraft(folder, id string) string { return joinPath(folder, id+".bind") }

// metadataDraft is where the metadata is written before it is renamed into
// place.
func metadataDraft(folder, id string) string { return joinPath(folder, id+".temp") }

// removeTerminalFiles removes a terminal's files, then its folder: only the
// last holder's removal succeeds, and a new holder whose bind loses the race
// with it retries (listenHolder).
func removeTerminalFiles(folder, id string) {
	for _, path := range []string{socketPath(folder, id), metadataPath(folder, id), socketDraft(folder, id), metadataDraft(folder, id)} {
		_ = removeFile(path)
	}
	_ = retry(func() error { return unix.Rmdir(folder) })
}

// terminalIDs are the ids of the terminals with files in folder, sorted.
func terminalIDs(folder string) []string {
	dir, err := os.Open(folder)
	if err != nil {
		return nil
	}
	defer dir.Close()
	names, _ := dir.Readdirnames(-1)
	var ids []string
	for _, name := range names {
		id, extension, ok := strings.Cut(name, ".")
		if ok && (extension == "sock" || extension == "json") && validTerminalID(id) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// socketPathLimit is the size of a socket address's path (sun_path), its
// terminating NUL included.
const socketPathLimit = len(unix.RawSockaddrUnix{}.Path)

// checkSocketPath fails with ENAMETOOLONG when path does not fit a socket
// address (sun_path with its terminating NUL).
func checkSocketPath(path string) *failure {
	if len(path) >= socketPathLimit {
		return newFailure("ENAMETOOLONG", "The socket path "+path+" is longer than this system allows ("+strconv.Itoa(socketPathLimit-1)+" bytes); set a shorter TMPDIR").withPath(path)
	}
	return nil
}

// dialHolder connects to the holder's socket at path: a blocking stream.
func dialHolder(path string) (*os.File, error) {
	fd, err := unixSocket()
	if err != nil {
		return nil, err
	}
	if err := unix.Connect(fd, &unix.SockaddrUnix{Name: path}); err != nil {
		unix.Close(fd)
		return nil, err
	}
	return os.NewFile(uintptr(fd), path), nil
}

// shutdownSocket shuts a socket down (unix.SHUT_RD, SHUT_WR or SHUT_RDWR),
// which ends reads in progress on it.
func shutdownSocket(f *os.File, how int) {
	if conn, err := f.SyscallConn(); err == nil {
		_ = conn.Control(func(fd uintptr) { _ = unix.Shutdown(int(fd), how) })
	}
}

// setReadTimeout makes reads from the socket fail with EAGAIN after limit
// without data (SO_RCVTIMEO).
func setReadTimeout(f *os.File, limit time.Duration) error {
	conn, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var setErr error
	if err := conn.Control(func(fd uintptr) {
		tv := unix.NsecToTimeval(limit.Nanoseconds())
		setErr = unix.SetsockoptTimeval(int(fd), unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv)
	}); err != nil {
		return err
	}
	return setErr
}
