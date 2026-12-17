package daemon

import (
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows, following libuv (src/win/error.c, src/win/process.c,
// src/win/fs.c) and Node's child_process, as the Rust daemon does.

const pathSeparator = `\`

// watchPerDirectory: Windows always polls.
const watchPerDirectory = false

// osErrorName is libuv's uv_translate_sys_error for the errors file and
// process operations produce.
func osErrorName(err error) string {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return "UNKNOWN"
	}
	switch errno {
	case 1: // ERROR_INVALID_FUNCTION
		return "EISDIR"
	case 2, 3, 15, 123, 161, 4392: // FILE_NOT_FOUND, PATH_NOT_FOUND, INVALID_DRIVE, INVALID_NAME, BAD_PATHNAME, INVALID_REPARSE_DATA
		return "ENOENT"
	case 4: // ERROR_TOO_MANY_OPEN_FILES
		return "EMFILE"
	case 5, 1314: // ACCESS_DENIED, PRIVILEGE_NOT_HELD
		return "EPERM"
	case 6: // ERROR_INVALID_HANDLE
		return "EBADF"
	case 8, 14: // NOT_ENOUGH_MEMORY, OUTOFMEMORY
		return "ENOMEM"
	case 17: // ERROR_NOT_SAME_DEVICE
		return "EXDEV"
	case 19: // ERROR_WRITE_PROTECT
		return "EROFS"
	case 32, 33: // SHARING_VIOLATION, LOCK_VIOLATION
		return "EBUSY"
	case 39, 82, 112: // HANDLE_DISK_FULL, CANNOT_MAKE, DISK_FULL
		return "ENOSPC"
	case 50: // ERROR_NOT_SUPPORTED
		return "ENOTSUP"
	case 80, 183: // FILE_EXISTS, ALREADY_EXISTS
		return "EEXIST"
	case 13, 87, 122, 131, 1464: // INVALID_DATA, INVALID_PARAMETER, INSUFFICIENT_BUFFER, NEGATIVE_SEEK, SYMLINK_NOT_SUPPORTED
		return "EINVAL"
	case 126: // ERROR_MOD_NOT_FOUND
		return "ENOENT"
	case 145: // ERROR_DIR_NOT_EMPTY
		return "ENOTEMPTY"
	case 206: // ERROR_FILENAME_EXCED_RANGE
		return "ENAMETOOLONG"
	case 267: // ERROR_DIRECTORY (libuv maps it to ENOENT)
		return "ENOENT"
	case 998: // ERROR_NOACCESS
		return "EFAULT"
	case 740, 1920: // ELEVATION_REQUIRED, CANT_ACCESS_FILE
		return "EACCES"
	case 1921: // ERROR_CANT_RESOLVE_FILENAME
		return "ELOOP"
	}
	return "UNKNOWN"
}

// systemText is the system's description of an error.
func systemText(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return strings.TrimRight(errno.Error(), "\r\n.")
	}
	return err.Error()
}

// fileStat is what the daemon reports of a file's metadata.
type fileStat struct {
	attributes uint32
	reparseTag uint32
	size       uint64
	mtimeSec   int64
	mtimeNsec  int64
	// creation is the creation time in 100 ns ticks since 1601, Rust's
	// creation_time().
	creation uint64
	volume   uint32
	index    uint64
	// hasIndex is whether volume and index came from a handle.
	hasIndex bool
}

// isSymlink is Rust's FileType::is_symlink on Windows: a reparse point whose
// tag is a name surrogate (symbolic links and junctions).
func (s fileStat) isSymlink() bool {
	return s.attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 && s.reparseTag&0x20000000 != 0
}

func (s fileStat) isDir() bool {
	return !s.isSymlink() && s.attributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0
}

func (s fileStat) isFile() bool {
	return !s.isSymlink() && s.attributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0
}

// identity is the dev and ino the daemon reports: file index numbers need a
// handle per file; the creation time tells a replaced file or directory apart
// instead.
func (s fileStat) identity() (uint64, uint64) { return 0, s.creation }

func filetimeTicks(t windows.Filetime) uint64 {
	return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime)
}

// unixTime is a FILETIME as seconds and nanoseconds since 1970; before 1970
// the seconds are negative.
func unixTime(t windows.Filetime) (int64, int64) {
	ticks := int64(filetimeTicks(t)) - 116444736000000000
	sec, rem := ticks/10_000_000, ticks%10_000_000
	if rem < 0 {
		sec--
		rem += 10_000_000
	}
	return sec, rem * 100
}

type fileAttributeTagInfo struct {
	attributes uint32
	reparseTag uint32
}

func statOfHandle(h windows.Handle) (fileStat, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return fileStat{}, err
	}
	sec, nsec := unixTime(info.LastWriteTime)
	st := fileStat{
		attributes: info.FileAttributes,
		size:       uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow),
		mtimeSec:   sec,
		mtimeNsec:  nsec,
		creation:   filetimeTicks(info.CreationTime),
		volume:     info.VolumeSerialNumber,
		index:      uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow),
		hasIndex:   true,
	}
	if st.attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		var tag fileAttributeTagInfo
		if err := windows.GetFileInformationByHandleEx(h, windows.FileAttributeTagInfo, (*byte)(unsafe.Pointer(&tag)), uint32(unsafe.Sizeof(tag))); err == nil {
			st.reparseTag = tag.reparseTag
		}
	}
	return st, nil
}

func wide(path string) (*uint16, error) {
	if hasNul(path) {
		return nil, nulError
	}
	return windows.UTF16PtrFromString(path)
}

const shareAll = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE

// metadata is Rust's std metadata on Windows: the handle's information,
// opened without access (following a final link unless lstat), with a
// FindFirstFileEx fallback for files that cannot be opened.
func metadata(path string, follow bool) (fileStat, error) {
	name, err := wide(path)
	if err != nil {
		return fileStat{}, err
	}
	flags := uint32(windows.FILE_FLAG_BACKUP_SEMANTICS)
	if !follow {
		flags |= windows.FILE_FLAG_OPEN_REPARSE_POINT
	}
	h, err := windows.CreateFile(name, 0, shareAll, nil, windows.OPEN_EXISTING, flags, 0)
	if err == nil {
		defer windows.CloseHandle(h)
		return statOfHandle(h)
	}
	if err == windows.ERROR_SHARING_VIOLATION || err == windows.ERROR_ACCESS_DENIED {
		var data windows.Win32finddata
		if find, findErr := windows.FindFirstFile(name, &data); findErr == nil {
			windows.FindClose(find)
			sec, nsec := unixTime(data.LastWriteTime)
			st := fileStat{
				attributes: data.FileAttributes,
				size:       uint64(data.FileSizeHigh)<<32 | uint64(data.FileSizeLow),
				mtimeSec:   sec,
				mtimeNsec:  nsec,
				creation:   filetimeTicks(data.CreationTime),
			}
			if st.attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
				st.reparseTag = data.Reserved0
			}
			return st, nil
		}
	}
	return fileStat{}, err
}

func lstatPath(path string) (fileStat, error) { return metadata(path, false) }
func statPath(path string) (fileStat, error)  { return metadata(path, true) }

func fstatFile(f *os.File) (fileStat, error) {
	conn, err := f.SyscallConn()
	if err != nil {
		return fileStat{}, err
	}
	var st fileStat
	var statErr error
	if err := conn.Control(func(fd uintptr) { st, statErr = statOfHandle(windows.Handle(fd)) }); err != nil {
		return fileStat{}, err
	}
	return st, statErr
}

// tmpdir is Node's os.tmpdir() on Windows.
func tmpdir() string {
	variable := func(key string) string { return os.Getenv(key) }
	path := variable("TEMP")
	if path == "" {
		path = variable("TMP")
	}
	if path == "" {
		root := variable("SystemRoot")
		if root == "" {
			root = variable("windir")
		}
		path = root + `\temp`
	}
	if len(path) > 1 && strings.HasSuffix(path, `\`) && !strings.HasSuffix(path, `:\`) {
		path = path[:len(path)-1]
	}
	return path
}

// home is libuv's uv_os_homedir: USERPROFILE first.
func home() string { return os.Getenv("USERPROFILE") }

func cwd() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

const tempCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// mkdtemp is libuv's fs__mkdtemp: prefix plus six characters from
// [a-zA-Z0-9], retried while the name exists.
func mkdtemp(prefix string) (string, error) {
	for range 1000 {
		random := randomBytes()
		name := []byte(prefix)
		for i := 0; i < 6; i++ {
			name = append(name, tempCharacters[int(random[i])%len(tempCharacters)])
		}
		path := string(name)
		err := createDir(path)
		if err == nil {
			return path, nil
		}
		if isExist(err) {
			continue
		}
		return "", err
	}
	return "", windows.ERROR_FILE_EXISTS
}

func createDir(path string) error {
	name, err := wide(path)
	if err != nil {
		return err
	}
	return windows.CreateDirectory(name, nil)
}

// openHandle is CreateFileW with every share mode, wrapped as a file.
func openHandle(path string, access, disposition, flags uint32) (*os.File, error) {
	name, err := wide(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, access, shareAll, nil, disposition, flags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

// openReader: Windows cannot open a directory as a file and has no
// O_NOFOLLOW, so the path is checked first, as NodeExecutionEnv does there
// (not race-free).
func openReader(path string, noFollow bool) (*os.File, *failure) {
	if noFollow {
		if st, err := lstatPath(path); err == nil && st.isSymlink() {
			return nil, newFailure("SYMLINK", "Refusing to follow a symbolic link").withPath(path)
		}
	}
	if st, err := statPath(path); err == nil && st.isDir() {
		return nil, newFailure("EISDIR", "EISDIR: illegal operation on a directory, read").withPath(path)
	}
	f, err := openHandle(path, windows.GENERIC_READ, windows.OPEN_EXISTING, 0)
	if err != nil {
		return nil, ioFailure(err, "open", path)
	}
	return f, nil
}

// openFile is libuv's fs__open for Node's modes: CreateFileW with its access,
// sharing and disposition, always with FILE_FLAG_BACKUP_SEMANTICS, so a
// directory opens and later calls on it fail as in Node; creating a file
// where a directory exists reports EISDIR.
func openFile(path string, mode openMode) (*os.File, error) {
	const (
		genericRead  = windows.STANDARD_RIGHTS_READ | windows.FILE_READ_DATA | windows.FILE_READ_ATTRIBUTES | windows.FILE_READ_EA | windows.SYNCHRONIZE
		genericWrite = windows.STANDARD_RIGHTS_WRITE | windows.FILE_WRITE_DATA | windows.FILE_WRITE_ATTRIBUTES | windows.FILE_WRITE_EA | windows.FILE_APPEND_DATA | windows.SYNCHRONIZE
	)
	var access, disposition uint32
	switch mode {
	case modeRead:
		access, disposition = genericRead, windows.OPEN_EXISTING
	case modeWrite:
		access, disposition = genericWrite, windows.CREATE_ALWAYS
	case modeAppend:
		access, disposition = (genericWrite&^windows.FILE_WRITE_DATA)|windows.FILE_APPEND_DATA, windows.OPEN_ALWAYS
	case modeReadWrite:
		access, disposition = genericRead|genericWrite, windows.OPEN_EXISTING
	}
	f, err := openHandle(path, access, disposition, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_BACKUP_SEMANTICS)
	if err == windows.ERROR_FILE_EXISTS && (mode == modeWrite || mode == modeAppend) {
		// ERROR_FILE_EXISTS while creating means the path is a directory.
		return nil, synthetic("EISDIR")
	}
	return f, err
}

// openDirectory opens a directory to flush its names: Windows flushes a
// handle only with write access, and opens a file that way too, so the kind
// is checked first (a read-only file answers ENOTDIR, as on POSIX, not
// EPERM) and again on the opened handle (the path may have changed in
// between).
func openDirectory(path string) (*os.File, error) {
	st, err := statPath(path)
	if err != nil {
		return nil, err
	}
	if !st.isDir() {
		return nil, synthetic("ENOTDIR")
	}
	f, err := openFile(path, modeReadWrite)
	if err != nil {
		return nil, err
	}
	st, err = fstatFile(f)
	if err == nil && !st.isDir() {
		err = synthetic("ENOTDIR")
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// realpath is libuv's uv_fs_realpath: the final path without the \\?\ prefix.
func realpath(path string) (string, error) {
	f, err := openHandle(path, 0, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS)
	if err != nil {
		return "", err
	}
	defer f.Close()
	conn, err := f.SyscallConn()
	if err != nil {
		return "", err
	}
	var resolved string
	var finalErr error
	if err := conn.Control(func(fd uintptr) {
		buf := make([]uint16, 512)
		for {
			n, err := windows.GetFinalPathNameByHandle(windows.Handle(fd), &buf[0], uint32(len(buf)), 0)
			if err != nil {
				finalErr = err
				return
			}
			if int(n) < len(buf) {
				resolved = string(utf16.Decode(buf[:n]))
				return
			}
			buf = make([]uint16, n+1)
		}
	}); err != nil {
		return "", err
	}
	if finalErr != nil {
		return "", finalErr
	}
	if unc, ok := strings.CutPrefix(resolved, `\\?\UNC\`); ok {
		return `\\` + unc, nil
	}
	return strings.TrimPrefix(resolved, `\\?\`), nil
}

// rename is libuv's fs__rename: MoveFileExW replacing an existing
// destination.
func rename(from, to string) error {
	f, err := wide(from)
	if err != nil {
		return err
	}
	t, err := wide(to)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(f, t, windows.MOVEFILE_REPLACE_EXISTING)
}

// removeFile is Node's rm on Windows: a symbolic link or junction to a
// directory is removed as a directory entry (libuv's fs__unlink), and a
// read-only file is retried after making it writable.
func removeFile(path string) error {
	name, err := wide(path)
	if err != nil {
		return err
	}
	if st, err := lstatPath(path); err == nil && st.isSymlink() && st.attributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
		return windows.RemoveDirectory(name)
	}
	err = windows.DeleteFile(name)
	if err == windows.ERROR_ACCESS_DENIED {
		attributes, attrErr := windows.GetFileAttributes(name)
		if attrErr != nil {
			return attrErr
		}
		if err := windows.SetFileAttributes(name, attributes&^windows.FILE_ATTRIBUTE_READONLY); err != nil {
			return err
		}
		return windows.DeleteFile(name)
	}
	return err
}

// removeAll removes a directory tree.
func removeAll(path string) error {
	return unwrapPathError(os.RemoveAll(path))
}

func syncFile(f *os.File) error { return f.Sync() }

// openDir opens a directory for reading its entries; libuv's scandir and
// opendir report a file as ENOTDIR.
func openDir(path string) (*os.File, error) {
	st, err := statPath(path)
	if err != nil {
		return nil, err
	}
	if !st.isDir() {
		return nil, synthetic("ENOTDIR")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, unwrapPathError(err)
	}
	return f, nil
}

// rawName: Windows listings keep the file system's order; nothing sorts by
// raw names.
func rawName(string) ([]byte, bool) { return nil, false }

// driveCwds are the per-drive working directories of the =C: variables, which
// Node's path.resolve uses for drive-relative paths.
func driveCwds() object {
	out := object{}
	for _, entry := range os.Environ() {
		if len(entry) < 4 || entry[0] != '=' || entry[2] != ':' || entry[3] != '=' {
			continue
		}
		drive := entry[1]
		if !('a' <= drive && drive <= 'z' || 'A' <= drive && drive <= 'Z') {
			continue
		}
		out[strings.ToUpper(entry[1:3])] = entry[4:]
	}
	return out
}

// pathIdentity is the volume serial number and file index of path, as libuv's
// stat reports dev and ino: the creation time is not enough, because NTFS
// gives a file created under a recently removed name the old one's creation
// time ("tunneling"). It falls back to the metadata when the path cannot be
// opened.
func pathIdentity(path string, st fileStat, follow bool) (uint64, uint64) {
	opened, err := metadata(path, follow)
	if err != nil || !opened.hasIndex {
		return st.identity()
	}
	return uint64(opened.volume), opened.index
}

// isHiddenEntry is whether a listed entry counts as hidden: the hidden
// attribute, or a name starting with a dot.
func isHiddenEntry(name, path string) bool {
	if st, err := lstatPath(path); err == nil && st.attributes&windows.FILE_ATTRIBUTE_HIDDEN != 0 {
		return true
	}
	return strings.HasPrefix(name, ".")
}

func whereBash() string {
	command := exec.Command("where", "bash.exe")
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	out, err := command.Output()
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	first = strings.TrimSpace(first)
	if first == "" || !pathExists(first) {
		return ""
	}
	return first
}

// resolveShell is Node's shell resolution on Windows: a configured shell, Git
// Bash, `where bash.exe`, or shell_unavailable.
func resolveShell(shellPath string, configured bool) (shellConfig, *failure) {
	if configured {
		if pathExists(shellPath) {
			return bashConfig(shellPath), nil
		}
		return shellConfig{}, newFailure("shell_unavailable", "Custom shell path not found: "+shellPath)
	}
	var candidates []string
	for _, variable := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if directory, ok := os.LookupEnv(variable); ok {
			candidates = append(candidates, directory+`\Git\bin\bash.exe`)
		}
	}
	for _, candidate := range candidates {
		if pathExists(candidate) {
			return bashConfig(candidate), nil
		}
	}
	if found := whereBash(); found != "" {
		return bashConfig(found), nil
	}
	var searched strings.Builder
	for _, candidate := range candidates {
		searched.WriteString("  " + candidate + "\n")
	}
	return shellConfig{}, newFailure("shell_unavailable",
		"No bash shell found. Options:\n  1. Install Git for Windows: https://git-scm.com/download/win\n  2. Add your bash to PATH (Cygwin, MSYS2, etc.)\n  3. Configure an explicit shellPath\n\nSearched Git Bash in:\n"+strings.TrimRight(searched.String(), " \t\r\n"))
}

// extension is Rust's Path::extension of a file name.
func hasExtension(path string) bool {
	name, ok := fileName(path)
	if !ok {
		return false
	}
	dot := strings.LastIndexByte(name, '.')
	return dot > 0
}

// splitPaths is Rust's std::env::split_paths on Windows: entries separated by
// ";", double quotes letting an entry contain one.
func splitPaths(list string) []string {
	var out []string
	var current strings.Builder
	quoted := false
	for _, c := range list {
		switch {
		case c == '"':
			quoted = !quoted
		case c == ';' && !quoted:
			out = append(out, current.String())
			current.Reset()
		default:
			current.WriteRune(c)
		}
	}
	return append(out, current.String())
}

func isFilePath(path string) bool {
	st, err := statPath(path)
	return err == nil && st.isFile()
}

// resolveArgvProgram is libuv's search_path for an argv command: a name with
// a directory is tried as given, otherwise the working directory and then
// each PATH entry; a name without an extension also tries .com and .exe.
// Node refuses batch files without a shell.
func resolveArgvProgram(program, cwd string, env object) (string, *failure) {
	notFound := newFailure("spawn_error", "spawn "+program+" ENOENT")
	withExtension := hasExtension(program)
	candidates := func(base string) []string {
		var names []string
		if withExtension {
			names = append(names, base)
		}
		return append(names, base+".com", base+".exe")
	}
	found := ""
	if strings.ContainsAny(program, `\/:`) {
		for _, candidate := range candidates(joinPath(cwd, program)) {
			if isFilePath(candidate) {
				found = candidate
				break
			}
		}
	} else {
		pathVariable, ok := "", false
		for key, value := range env {
			if strings.EqualFold(key, "PATH") {
				pathVariable, ok = asString(value)
				break
			}
		}
		if !ok {
			pathVariable = os.Getenv("PATH")
		}
	search:
		for _, directory := range append([]string{cwd}, splitPaths(pathVariable)...) {
			for _, candidate := range candidates(joinPath(directory, program)) {
				if isFilePath(candidate) {
					found = candidate
					break search
				}
			}
		}
	}
	if found == "" {
		return "", notFound
	}
	lower := strings.ToLower(found)
	if strings.HasSuffix(lower, ".bat") || strings.HasSuffix(lower, ".cmd") {
		return "", newFailure("spawn_error", "spawn "+program+" EINVAL")
	}
	return found, nil
}

// quoteArgument is libuv's quote_cmd_arg: how one argument is written into
// the command line the child splits again.
func quoteArgument(argument string) string {
	if argument == "" {
		return `""`
	}
	if !strings.ContainsAny(argument, " \t\"") {
		return argument
	}
	if !strings.ContainsAny(argument, `"\`) {
		return `"` + argument + `"`
	}
	// Walk backwards: backslashes before a quote (or the closing quote) are
	// doubled, and quotes are escaped.
	runes := []rune(argument)
	var reversed []rune
	quoteHit := true
	for i := len(runes) - 1; i >= 0; i-- {
		c := runes[i]
		reversed = append(reversed, c)
		switch {
		case quoteHit && c == '\\':
			reversed = append(reversed, '\\')
		case c == '"':
			quoteHit = true
			reversed = append(reversed, '\\')
		default:
			quoteHit = false
		}
	}
	slices.Reverse(reversed)
	return `"` + string(reversed) + `"`
}

// requiredVariables are copied by libuv from the parent into every child
// environment that lacks them.
var requiredVariables = []string{
	"HOMEDRIVE", "HOMEPATH", "LOGONSERVER", "PATH", "SYSTEMDRIVE", "SYSTEMROOT",
	"TEMP", "USERDOMAIN", "USERNAME", "USERPROFILE", "WINDIR",
}

func compareUTF16Units(a, b string) int {
	ua, ub := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	return slices.Compare(ua, ub)
}

// childEnvironment is the child environment as Node builds it on Windows: the
// variables in object order, sorted by UTF-16 code units, keeping the first
// of names that differ only in case; then libuv adds required variables the
// result lacks.
func childEnvironment(env object, inheritEnv bool) []string {
	type variable struct{ key, value string }
	var entries []variable
	set := func(key, value string) {
		for i := range entries {
			if entries[i].key == key {
				entries[i].value = value
				return
			}
		}
		entries = append(entries, variable{key, value})
	}
	if inheritEnv {
		for _, entry := range os.Environ() {
			// A leading "=" belongs to the name (=C:=C:\dir).
			split := strings.IndexByte(entry[min(1, len(entry)):], '=')
			if split < 0 {
				continue
			}
			split += min(1, len(entry))
			set(entry[:split], entry[split+1:])
		}
	}
	for key, value := range env {
		if s, ok := asString(value); ok {
			set(key, s)
		}
	}
	slices.SortStableFunc(entries, func(a, b variable) int { return compareUTF16Units(a.key, b.key) })
	seen := map[string]bool{}
	kept := entries[:0]
	for _, entry := range entries {
		upper := strings.ToUpper(entry.key)
		if !seen[upper] {
			seen[upper] = true
			kept = append(kept, entry)
		}
	}
	entries = kept
	for _, required := range requiredVariables {
		if seen[required] {
			continue
		}
		if value, ok := os.LookupEnv(required); ok {
			entries = append(entries, variable{required, value})
			seen[required] = true
		}
	}
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.key+"="+entry.value)
	}
	return out
}

// userOnly is a security descriptor whose access list grants this process's
// user full access and nobody else any. A named pipe's default one lets
// every user read, while a Unix pipe is the daemon's alone.
var userOnly struct {
	mu         sync.Mutex
	descriptor *windows.SECURITY_DESCRIPTOR
}

// userOnlyAttributes are security attributes with userOnly's descriptor, for
// a handle that is not inherited. The descriptor is made on first use; a
// failure is not kept, so the next call tries again.
func userOnlyAttributes() (*windows.SecurityAttributes, error) {
	userOnly.mu.Lock()
	defer userOnly.mu.Unlock()
	if userOnly.descriptor == nil {
		user, err := windows.GetCurrentProcessToken().GetTokenUser()
		if err != nil {
			return nil, os.NewSyscallError("GetTokenInformation", err)
		}
		descriptor, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;" + user.User.Sid.String() + ")")
		if err != nil {
			return nil, os.NewSyscallError("ConvertStringSecurityDescriptorToSecurityDescriptor", err)
		}
		userOnly.descriptor = descriptor
	}
	attributes := &windows.SecurityAttributes{SecurityDescriptor: userOnly.descriptor}
	attributes.Length = uint32(unsafe.Sizeof(*attributes))
	return attributes, nil
}

// pipeCount makes the names of childPipe's pipes unique in the daemon.
var pipeCount atomic.Uint64

// pipeBuffer is the size of a child pipe's buffers, that of one read of
// readPipe.
const pipeBuffer = 64 * 1024

// childPipe is a pipe for a child's stdin (daemonReads false) or for one of
// its outputs (daemonReads true): the daemon's end and the child's. As the
// Rust daemon makes them, the daemon's end is a named pipe opened for
// overlapped I/O and the child's end an ordinary synchronous handle,
// inheritable, with the access libuv gives it. The runtime poller runs the
// daemon's reads and writes as overlapped operations of their own, so
// closing the daemon's end cancels one in progress and waits for it
// (CancelIoEx), also while a descendant holds the child's end without
// reading or writing. (On a synchronous pipe, os.Pipe's, closing cancels
// only an operation already started: a read about to start stays blocked,
// and the close with it.)
func childPipe(daemonReads bool) (ours, theirs *os.File, err error) {
	access, theirAccess := uint32(windows.PIPE_ACCESS_OUTBOUND), uint32(windows.GENERIC_READ|windows.FILE_WRITE_ATTRIBUTES)
	if daemonReads {
		access, theirAccess = windows.PIPE_ACCESS_INBOUND, windows.GENERIC_WRITE|windows.FILE_READ_ATTRIBUTES
	}
	random := randomBytes()
	name, err := windows.UTF16PtrFromString(`\\.\pipe\pi-env-` + strconv.Itoa(os.Getpid()) + "-" +
		strconv.FormatUint(pipeCount.Add(1), 10) + "-" + hex.EncodeToString(random[:8]))
	if err != nil {
		return nil, nil, err
	}
	// Only this user may open it, as only the daemon may open a Unix pipe:
	// another user can't even race the daemon's own open of the other end
	// (upstream 4414d73c2).
	attributes, err := userOnlyAttributes()
	if err != nil {
		return nil, nil, err
	}
	// One instance, local clients only.
	h, err := windows.CreateNamedPipe(name, access|windows.FILE_FLAG_FIRST_PIPE_INSTANCE|windows.FILE_FLAG_OVERLAPPED,
		windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT|windows.PIPE_REJECT_REMOTE_CLIENTS, 1, pipeBuffer, pipeBuffer, 0, attributes)
	if err != nil {
		return nil, nil, os.NewSyscallError("CreateNamedPipe", err)
	}
	t, err := openInheritable(name, theirAccess, 0)
	if err != nil {
		windows.CloseHandle(h)
		return nil, nil, err
	}
	// os.NewFile sees that the daemon's end is overlapped and adds it to the
	// runtime poller.
	return os.NewFile(uintptr(h), "|pipe"), os.NewFile(uintptr(t), "|child"), nil
}

// openNullInput is the null device as a command's stdin, inheritable.
func openNullInput() (*os.File, error) {
	name, err := windows.UTF16PtrFromString("NUL")
	if err != nil {
		return nil, err
	}
	h, err := openInheritable(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), "NUL"), nil
}

// openInheritable opens the existing name with access and share as an
// inheritable handle. Only the commands spawnProcess starts get it: they get
// a list of the handles they inherit, as every process the runtime starts
// does.
func openInheritable(name *uint16, access, share uint32) (windows.Handle, error) {
	inheritable := windows.SecurityAttributes{InheritHandle: 1}
	inheritable.Length = uint32(unsafe.Sizeof(inheritable))
	h, err := windows.CreateFile(name, access, share, &inheritable, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, os.NewSyscallError("CreateFile", err)
	}
	return h, nil
}

// procThreadAttributeDesktopAppPolicy and
// processCreationDesktopAppBreakawayDisableProcessTree are
// PROC_THREAD_ATTRIBUTE_DESKTOP_APP_POLICY and
// PROCESS_CREATION_DESKTOP_APP_BREAKAWAY_DISABLE_PROCESS_TREE (WinBase.h),
// which x/sys/windows does not define.
const (
	procThreadAttributeDesktopAppPolicy                  = 0x00020012
	processCreationDesktopAppBreakawayDisableProcessTree = 0x02
)

// errNulEnvironment is how the Rust daemon refuses an environment variable
// with a NUL byte.
var errNulEnvironment = errors.New("environment variable contains a NUL byte")

// spawnProcess starts program (absolute, or a name the system finds) with
// args as libuv starts commands: its quoting, Node's environment, a hidden
// console, files as its standard streams; with its group. It starts
// suspended and runs once it is in its job, so nothing it starts misses the
// job. Done with CreateProcess itself rather than os.StartProcess, which
// cannot start a process suspended for the caller to resume nor pass the
// desktop app policy:
//   - Only files reach it (PROC_THREAD_ATTRIBUTE_HANDLE_LIST), not what else
//     the daemon holds inheritable.
//   - A packaged app that starts other programs keeps them in the job
//     (keepsChildrenInPackage).
func spawnProcess(program string, args []string, cwd string, env object, inheritEnv bool, files []*os.File) (child, *group, error) {
	commandLine := `"` + program + `"`
	for _, arg := range args {
		commandLine += " " + quoteArgument(arg)
	}
	line, err := wide(commandLine)
	if err != nil {
		return child{}, nil, err
	}
	environment, err := environmentBlock(childEnvironment(env, inheritEnv))
	if err != nil {
		return child{}, nil, err
	}
	dir, err := wide(cwd)
	if err != nil {
		return child{}, nil, err
	}
	handles := make([]windows.Handle, len(files))
	for i, f := range files {
		handles[i] = windows.Handle(f.Fd())
	}
	defer runtime.KeepAlive(files)
	attributes, err := windows.NewProcThreadAttributeList(2)
	if err != nil {
		return child{}, nil, os.NewSyscallError("InitializeProcThreadAttributeList", err)
	}
	defer attributes.Delete()
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST, unsafe.Pointer(&handles[0]), uintptr(len(handles))*unsafe.Sizeof(handles[0])); err != nil {
		return child{}, nil, os.NewSyscallError("UpdateProcThreadAttribute", err)
	}
	if keepsChildrenInPackage(program) {
		policy := uint32(processCreationDesktopAppBreakawayDisableProcessTree)
		if err := attributes.Update(procThreadAttributeDesktopAppPolicy, unsafe.Pointer(&policy), unsafe.Sizeof(policy)); err != nil {
			return child{}, nil, os.NewSyscallError("UpdateProcThreadAttribute", err)
		}
	}
	startup := windows.StartupInfoEx{ProcThreadAttributeList: attributes.List()}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	startup.Flags = windows.STARTF_USESTDHANDLES
	startup.StdInput, startup.StdOutput, startup.StdErr = handles[0], handles[1], handles[2]
	var information windows.ProcessInformation
	if err := windows.CreateProcess(nil, line, nil, nil, true,
		windows.CREATE_SUSPENDED|windows.CREATE_NO_WINDOW|windows.CREATE_UNICODE_ENVIRONMENT|windows.EXTENDED_STARTUPINFO_PRESENT,
		&environment[0], dir, &startup.StartupInfo, &information); err != nil {
		return child{}, nil, os.NewSyscallError("CreateProcess", err)
	}
	defer windows.CloseHandle(information.Thread)
	c := child{pid: int(information.ProcessId), handle: information.Process}
	fail := func(err error) (child, *group, error) {
		// The process never ran.
		_ = windows.TerminateProcess(c.handle, 1)
		windows.CloseHandle(c.handle)
		return child{}, nil, err
	}
	g, err := newGroup(c.handle)
	if err != nil {
		return fail(err)
	}
	if _, err := windows.ResumeThread(information.Thread); err != nil {
		g.close()
		return fail(os.NewSyscallError("ResumeThread", err))
	}
	return c, g, nil
}

// environmentBlock is a Unicode environment block of entries: NAME=value
// strings, each NUL-terminated, then a NUL.
func environmentBlock(entries []string) ([]uint16, error) {
	var block []uint16
	for _, entry := range entries {
		if hasNul(entry) {
			return nil, errNulEnvironment
		}
		block = append(block, utf16.Encode([]rune(entry))...)
		block = append(block, 0)
	}
	// An empty block is two NULs.
	if len(block) == 0 {
		block = append(block, 0)
	}
	return append(block, 0), nil
}

// jobLimits are the limits of a command's job besides KILL_ON_JOB_CLOSE,
// which it has until released. A crash ends the process instead of waiting
// for an error report nobody sees, as in libuv's job. No breakaway, not even
// on request: Git Bash's runtime starts every child with
// CREATE_BREAKAWAY_FROM_JOB where the job allows it, so nothing a bash
// command starts would stay in the job. A program that asks to break away
// fails to start that child (access denied).
const jobLimits = windows.JOB_OBJECT_LIMIT_DIE_ON_UNHANDLED_EXCEPTION

// setJobLimits sets a job's limit flags, clearing its other limits.
func setJobLimits(job windows.Handle, flags uint32) error {
	var information windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	information.BasicLimitInformation.LimitFlags = flags
	_, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&information)), uint32(unsafe.Sizeof(information)))
	return err
}

// group is what ends a command: the program and, where one could be set up,
// its job object, which holds everything it starts, also processes whose
// parent exited, since none may break away. Until released the job is killed
// with the daemon (the job is closed with it).
type group struct {
	// program is held so that its pid, which its children name as their
	// parent, names no other process meanwhile.
	program windows.Handle
	// job is 0 where no job could be set up (a parent job that forbids it,
	// say): the program then runs without one, ending the group reaches only
	// what the walk from the program finds, and the daemon's end does not
	// reach it.
	job windows.Handle
}

// newGroup is the group of a program just started (spawnProcess makes it
// before the program runs), in a job of its own where one can be set up.
func newGroup(program windows.Handle) (*group, error) {
	// Held before the job: a job closed on a later failure would kill the
	// program.
	self := windows.CurrentProcess()
	var held windows.Handle
	if err := windows.DuplicateHandle(self, program, self, &held, 0, false, windows.DUPLICATE_SAME_ACCESS); err != nil {
		return nil, os.NewSyscallError("DuplicateHandle", err)
	}
	g := &group{program: held}
	g.job, _ = ownJob(held)
	return g, nil
}

// ownJob is a job object for program alone, which ends what is in it once
// its handle closes.
func ownJob(program windows.Handle) (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	if err := setJobLimits(job, jobLimits|windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE); err != nil {
		windows.CloseHandle(job)
		return 0, err
	}
	if err := windows.AssignProcessToJobObject(job, program); err != nil {
		windows.CloseHandle(job)
		return 0, err
	}
	return job, nil
}

// end kills the program if it still runs, its descendants, and what is left
// in its job. The walk from the program reaches descendants outside the job,
// which a packaged (MSIX) program's children are (they leave every job,
// unless keepsChildrenInPackage), while their parent runs; only a job holds
// those whose parent exited.
func (g *group) end() {
	// The program first, so that it starts no other child while the walk
	// kills its children (a script's next step); its held handle keeps its
	// pid and creation time for the walk.
	_ = windows.TerminateProcess(g.program, 1)
	// Before the job ends: the walk opens each process on its way, which
	// fails for one the job killed.
	killDescendants(g.program)
	if g.job != 0 {
		_ = windows.TerminateJobObject(g.job, 1)
	}
}

// release lets go of the group, leaving what is left in its job running,
// also once the daemon ends.
func (g *group) release() {
	if g.job != 0 {
		// Without KILL_ON_JOB_CLOSE, closing the handle kills nothing. Best
		// effort, as upstream: if this fails, the close below ends what is
		// left in the job, as it did before the command settled.
		_ = setJobLimits(g.job, jobLimits)
	}
	g.close()
}

// close closes the group's handles: what is left in its job ends unless it
// was released.
func (g *group) close() {
	windows.CloseHandle(g.program)
	if g.job != 0 {
		windows.CloseHandle(g.job)
	}
}

// killDescendants kills the descendants of root, walking by parent pid
// through one snapshot of the processes, as taskkill /T does. Pids are
// reused, so a process is skipped if it was created before the process its
// parent pid names (that pid named another, exited process) or after the
// snapshot (its own pid did).
func killDescendants(root windows.Handle) {
	rootTime, ok := creationTime(root)
	if !ok {
		return
	}
	rootPid, _ := windows.GetProcessId(root)
	snapshotTime := filetimeTicks(windows.NsecToFiletime(time.Now().UnixNano()))
	all := processSnapshot()
	// Held until the walk ends, so the pid of a killed process names no
	// other process meanwhile.
	killed := map[uint32]windows.Handle{}
	defer func() {
		for _, h := range killed {
			windows.CloseHandle(h)
		}
	}()
	type parent struct {
		pid     uint32
		created uint64
	}
	parents := []parent{{rootPid, rootTime}}
	for len(parents) > 0 {
		p := parents[len(parents)-1]
		parents = parents[:len(parents)-1]
		for _, process := range all {
			if process.parent != p.pid || process.pid == rootPid {
				continue
			}
			if _, seen := killed[process.pid]; seen {
				continue
			}
			h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, process.pid)
			if err != nil {
				continue
			}
			created, ok := creationTime(h)
			if !ok || created < p.created || created > snapshotTime {
				windows.CloseHandle(h)
				continue
			}
			_ = windows.TerminateProcess(h, 1)
			parents = append(parents, parent{process.pid, created})
			killed[process.pid] = h
		}
	}
}

// creationTime is when process was created, in FILETIME's 100 ns ticks since
// 1601.
func creationTime(process windows.Handle) (uint64, bool) {
	var creation, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(process, &creation, &exit, &kernel, &user) != nil {
		return 0, false
	}
	return filetimeTicks(creation), true
}

// processEntry is a process's pid and its parent's.
type processEntry struct{ pid, parent uint32 }

// processSnapshot is every process, from one Toolhelp snapshot.
func processSnapshot() []processEntry {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snapshot)
	var all []processEntry
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err := windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		all = append(all, processEntry{entry.ProcessID, entry.ParentProcessID})
	}
	return all
}

// child is a started command, until wait reaps it.
type child struct {
	pid    int
	handle windows.Handle
}

// waitForExit waits until the command has exited; its open handle keeps its
// pid from naming another process.
func (c child) waitForExit() error {
	if _, err := windows.WaitForSingleObject(c.handle, windows.INFINITE); err != nil {
		return os.NewSyscallError("WaitForSingleObject", err)
	}
	return nil
}

// wait waits for the command to exit and releases its handle, as
// os.Process.Wait does: its exit code, an unsigned 32-bit value on Windows
// (an access violation is 3221225477).
func (c child) wait() (int64, error) {
	defer windows.CloseHandle(c.handle)
	if err := c.waitForExit(); err != nil {
		return 0, err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(c.handle, &code); err != nil {
		return 0, os.NewSyscallError("GetExitCodeProcess", err)
	}
	return int64(code), nil
}

var nulError = errors.New("path contains a NUL byte")

func hasNul(s string) bool { return strings.IndexByte(s, 0) >= 0 }

// readAt is one positional read; 0 at the end of the file.
func readAt(f *os.File, b []byte, offset int64) (int, error) {
	n, err := f.ReadAt(b, offset)
	if err == io.EOF {
		err = nil
	}
	return n, unwrapPathError(err)
}

// readOnce is one read at the current position; 0 at the end of the file.
func readOnce(f *os.File, b []byte) (int, error) {
	n, err := f.Read(b)
	if err == io.EOF {
		err = nil
	}
	return n, unwrapPathError(err)
}

// trimNul cuts a C string at its NUL.
func trimNul(b []byte) []byte {
	for i, c := range b {
		if c == 0 {
			return b[:i]
		}
	}
	return b
}

// processName: terminals are not supported on Windows.
func processName(int) (string, bool) { return "", false }

// anyUnreliable is Linux only; Windows polls anyway.
func anyUnreliable([]watchTarget) bool { return false }

// irregularKind is the kind Rust gives a reparse point Go calls irregular:
// junctions and other name surrogates are symbolic links (not followed), the
// rest are what their attributes say.
func irregularKind(path string) entryKind {
	st, err := lstatPath(path)
	switch {
	case err != nil:
		return kindOther
	case st.isSymlink():
		return kindSymlink
	case st.isDir():
		return kindDirectory
	default:
		return kindFile
	}
}
