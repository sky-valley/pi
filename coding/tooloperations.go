package coding

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sky-valley/pi/internal/jstext"
)

// Pluggable operations for the built-in tools, ported from pi's per-tool
// `*Operations` seams (packages/coding-agent/src/core/tools/*.ts at ccfe79ed2).
// pi's own comment on ReadOperations states the intent: "Override these to
// delegate file reading to remote systems (for example SSH)."
//
// These are STRUCTS OF FUNCTIONS rather than Go interfaces, deliberately.
// pi's seams are object literals whose members are individually overridable and
// in one case optional (`detectImageMimeType?`), and callers override one or
// two members while inheriting the rest. A Go interface would force every
// implementer to supply all members and could not express the optional one; a
// struct of funcs maps pi's shape exactly and lets a nil field mean "use the
// default", which is what pi's `?` and its spread-over-defaults do.
//
// Every tool keeps its existing env-free constructor, which uses the local
// defaults, so none of this changes behavior until a host injects something.
//
// ONE RECORDED DIVERGENCE, in GrepOperations.ReadFile. pi never calls its
// member of that name: it matches with the local ripgrep, which also sends the
// context lines, so pi's GrepOperations is the directory check plus an optional
// readFile kept only so old integrations compile (upstream 8da141c2a removed
// it, 244e5f5db restored it deprecated and ignored), and a remote search
// overrides the tool's execute(). This port has no ripgrep dependency — it walks
// and matches in Go — so it needs a read, and ReadFile is it: the one read of
// each file, from which matches and context both come. A custom
// implementation therefore decides what grep can see at all. That is a
// consequence of the port's own grep architecture rather than a porting
// choice, it cannot be avoided without taking a ripgrep dependency, and it is
// stated on the member so nobody has to rediscover it.
//
// Note these are the CODING-AGENT seams. pi-durable's separate tools
// (packages/durable/src/tools) take a single broad ExecutionEnv instead (see
// execenv.go); the port carries both, with EnvReadOperations and friends
// bridging one to the other.

// ReadOperations are the file operations the read tool performs.
type ReadOperations struct {
	// ReadFile reads a file's contents. Required.
	ReadFile func(ctx context.Context, absolutePath string) ([]byte, error)
	// Access reports whether the file is readable, returning an error if not.
	// Required. Return an error that is fs.ErrNotExist (ENOENT) for a path
	// that names nothing: only then does the tool try the path's other
	// spellings (Unicode spaces, macOS screenshot names).
	Access func(ctx context.Context, absolutePath string) error
	// DetectImageMimeType returns the image MIME type for a path, or "" for a
	// non-image. Optional — nil uses the built-in detector, matching pi's `?`.
	DetectImageMimeType func(ctx context.Context, absolutePath string) string
	// CreateReadStream opens a file's contents as a stream. Optional (pi's
	// `createReadStream?`, upstream 3a7bb6f48): when set, text files are read
	// through it and only the lines that will be shown are kept in memory;
	// nil reads the whole file with ReadFile. The read tool closes the stream
	// and stops reading it when its context ends.
	CreateReadStream func(ctx context.Context, absolutePath string) (io.ReadCloser, error)
}

// EditOperations are the file operations the edit tool performs.
type EditOperations struct {
	ReadFile  func(ctx context.Context, absolutePath string) ([]byte, error)
	WriteFile func(ctx context.Context, absolutePath, content string) error
	// Access reports whether the file is readable AND writable (pi passes
	// R_OK|W_OK here, where the read tool passes R_OK alone). Return an error
	// that is fs.ErrNotExist (ENOENT) for a path that names nothing: only then
	// does the tool try the path's other spellings.
	Access func(ctx context.Context, absolutePath string) error
}

// WriteOperations are the file operations the write tool performs.
type WriteOperations struct {
	WriteFile func(ctx context.Context, absolutePath, content string) error
	// Mkdir creates a directory and its parents.
	Mkdir func(ctx context.Context, dir string) error
}

// ErrShellAborted is what a shell operation returns when the context ended the
// command. It is pi's `throw new Error("aborted")` from ops.exec (bash.ts:461),
// rendered as a sentinel so the tool can classify it with errors.Is.
var ErrShellAborted = errors.New("aborted")

// ShellTimeoutError is what a shell operation returns when the command outran
// its timeout — pi's `throw new Error("timeout:<seconds>")` (bash.ts:464),
// rendered as a typed error so the tool can recover the seconds with errors.As
// instead of parsing a message.
type ShellTimeoutError struct {
	Seconds float64
	// ShellExit is set when the shell itself exited before the deadline, so
	// the command was only still running because background processes it
	// started kept writing to the inherited output pipe (pi 06aa6563e, #11613).
	ShellExit *ShellExit
}

// ShellExit is how a shell that exited before its timeout ended: its exit
// code, and after how many seconds, rounded to a tenth.
type ShellExit struct {
	ExitCode     int
	AfterSeconds float64
}

func (e *ShellTimeoutError) Error() string {
	return "timeout:" + strconv.FormatFloat(e.Seconds, 'g', -1, 64)
}

// BashExecOptions are the per-command controls pi passes to BashOperations.exec.
type BashExecOptions struct {
	// OnData receives interleaved stdout/stderr as it is produced.
	OnData func(data []byte)
	// TimeoutSeconds is pi's `timeout?: number`, in seconds: nil is no
	// timeout. It reaches the operations as the model gave it; the local
	// operations validate it (pi's resolveTimeoutMs), custom ones decide.
	TimeoutSeconds *float64
	// Env is the child environment, already assembled.
	Env []string
}

// BashOperations is the process execution the shell tools perform. pi shares
// one interface between bash and powershell (`PowerShellOperations =
// BashOperations`), so the port does too.
type BashOperations struct {
	// Exec runs a command, streaming output through OnData, and reports the
	// exit code. A signal termination is reported as 128 + the signal number,
	// pi's shell convention. A NIL exit code with a nil error is pi's
	// `exitCode: null`, which only a custom implementation can produce and which
	// the tool treats as a FAILED command. Abort and timeout come back as
	// ErrShellAborted and *ShellTimeoutError.
	Exec func(ctx context.Context, command, cwd string, options BashExecOptions) (exitCode *int, err error)
}

// LocalBashOptions are pi's createLocalBashOperations options.
type LocalBashOptions struct {
	// ShellPath is an explicit shell (pi's shellPath setting). Empty resolves
	// the platform default; a missing path fails each command.
	ShellPath string
}

// LocalBashOperations runs commands on the local machine through bash,
// porting pi's createLocalBashOperations (bash.ts): the shell is resolved
// with GetShellConfig(options.ShellPath), per command elsewhere and on Windows
// again only once the shell found before is gone (upstream f710a8ba5).
func LocalBashOperations(options LocalBashOptions) BashOperations {
	return localShellOperations("bash", localShellHost.cacheShellConfig(func() (ShellConfig, error) {
		return GetShellConfig(options.ShellPath)
	}))
}

// LocalPowerShellOperations runs commands on the local machine through
// PowerShell, porting pi's createLocalPowerShellOperations (powershell.ts):
// GetPowerShellConfig per command (on Windows looked up again only once the
// PowerShell found before is gone, upstream f710a8ba5), every command prefixed with
// UTF8_OUTPUT_PREFIX and, under Windows PowerShell 5.1, followed by
// windowsPowerShellExitSuffix.
func LocalPowerShellOperations() PowerShellOperations {
	return powerShellOperations(localShellHost.cacheShellConfig(GetPowerShellConfig), func(shellConfig ShellConfig) BashOperations {
		return localShellOperations("PowerShell", func() (ShellConfig, error) { return shellConfig, nil })
	})
}

// windowsPowerShellExitSuffix is powershell.ts WINDOWS_POWERSHELL_EXIT_SUFFIX
// (upstream c9dd2c530), byte-exact. Windows PowerShell 5.1 turns redirected
// native stderr into error records and sets $? to false, so `git push 2>&1 |
// Select-Object -Last 3` exits 1 although git exited 0 (#8842); PowerShell 7
// does not. The suffix exits 0 when the last failure is only such a record and
// the native command exited 0, and otherwise keeps -Command's rule: 0 when the
// last statement succeeded, 1 when it failed. The lone `;` keeps an unfinished
// last statement, such as `Get-ChildItem |`, a parse error instead of
// continuing into the suffix and running.
const windowsPowerShellExitSuffix = "\n;\nif ($?) { exit 0 }\nif (($LASTEXITCODE -eq 0) -and (\"$($Error[0].FullyQualifiedErrorId)\" -like \"NativeCommandError*\")) { exit 0 }\nexit 1"

// powerShellOperations is createLocalPowerShellOperations' exec: it resolves
// the shell once per command, decides the command text from it, and runs that
// text through the operations run builds for that shell. The prefix and suffix
// belong to the local operations, so custom PowerShell operations and the
// spawn hook see the command as the tool built it.
func powerShellOperations(resolveShellConfig func() (ShellConfig, error), run func(ShellConfig) BashOperations) BashOperations {
	return BashOperations{
		Exec: func(ctx context.Context, command, cwd string, options BashExecOptions) (*int, error) {
			shellConfig, err := resolveShellConfig()
			if err != nil {
				return nil, err
			}
			// A final backtick would continue the user's last line into the
			// suffix, so such commands are left unchanged.
			suffix := ""
			if strings.ToLower(win32Basename(shellConfig.Shell)) == "powershell.exe" && !strings.HasSuffix(command, "`") {
				suffix = windowsPowerShellExitSuffix
			}
			options.Env = withPowerShellTelemetryOptOut(options.Env)
			return run(shellConfig).Exec(ctx, utf8OutputPrefix+command+suffix, cwd, options)
		},
	}
}

// powerShellTelemetryOptOut is the variable PowerShell 7 reads to skip its
// telemetry, which costs ~25 ms of every start; the local operations start one
// per command (upstream e89292e28).
const powerShellTelemetryOptOut = "POWERSHELL_TELEMETRY_OPTOUT"

// withPowerShellTelemetryOptOut is pi's `{ ...env, POWERSHELL_TELEMETRY_OPTOUT:
// env.POWERSHELL_TELEMETRY_OPTOUT ?? "1" }` over `options.env ?? getShellEnv()`:
// env, or this process's environment when nil, with telemetry off unless a
// value (even an empty one) is already set. The key matches exactly, as a
// JavaScript object key does.
func withPowerShellTelemetryOptOut(env []string) []string {
	if env == nil {
		env = os.Environ()
	}
	for _, kv := range env {
		if key, _, _ := strings.Cut(kv, "="); key == powerShellTelemetryOptOut {
			return env
		}
	}
	return append(slices.Clip(env), powerShellTelemetryOptOut+"=1")
}

// win32Basename is node's path.win32.basename: the last component of a path
// whose separators are `/` or `\`, after a drive letter and trailing
// separators are dropped. pi reads it on every platform, so it does not follow
// the host's filepath rules.
func win32Basename(p string) string {
	if len(p) >= 2 && p[1] == ':' && ('a' <= p[0]|0x20 && p[0]|0x20 <= 'z') {
		p = p[2:]
	}
	p = strings.TrimRight(p, `/\`)
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		p = p[i+1:]
	}
	return p
}

// validateShellTimeout ports pi's resolveTimeoutMs (bash.ts): a non-positive
// timeout is rejected and one above INT32_MAX ms is capped with an error,
// both surfaced raw as the tool result. JSON numbers are always finite, so
// pi's !Number.isFinite guard collapses into the non-positive rejection.
func validateShellTimeout(seconds float64) error {
	if seconds <= 0 {
		return errors.New("Invalid timeout: must be a finite number of seconds")
	}
	if seconds*1000 > maxBashTimeoutMs {
		return fmt.Errorf("Invalid timeout: maximum is %s seconds", maxBashTimeoutSeconds)
	}
	return nil
}

// localShellOperations ports pi's createLocalShellOperations (bash.ts), the
// process execution both built-in shells share; shellName goes into the
// missing-working-directory error.
func localShellOperations(shellName string, resolveShellConfig func() (ShellConfig, error)) BashOperations {
	return BashOperations{
		Exec: func(ctx context.Context, command, cwd string, options BashExecOptions) (*int, error) {
			if options.TimeoutSeconds != nil {
				if err := validateShellTimeout(*options.TimeoutSeconds); err != nil {
					return nil, err
				}
			}
			if ctx.Err() != nil {
				return nil, ErrShellAborted
			}
			shellConfig, err := resolveShellConfig()
			if err != nil {
				return nil, err
			}
			if _, err := os.Stat(cwd); err != nil {
				return nil, fmt.Errorf("Working directory does not exist: %s\nCannot execute %s commands.", cwd, shellName)
			}
			runCtx := ctx
			timeoutSeconds := 0.0
			if options.TimeoutSeconds != nil {
				timeoutSeconds = *options.TimeoutSeconds
			}
			if timeoutSeconds > 0 {
				var cancel context.CancelFunc
				runCtx, cancel = context.WithTimeout(ctx, time.Duration(timeoutSeconds*float64(time.Second)))
				defer cancel()
			}
			// pi: env ?? getShellEnv(); a nil options.Env inherits.
			cmd := shellConfig.command(runCtx, command, options.Env)
			cmd.Dir = cwd
			// Own process group, and on cancel/timeout kill the whole tree so
			// backgrounded grandchildren don't survive (port of pi).
			setProcessGroup(cmd)
			cmd.Cancel = func() error { return killProcessTree(cmd) }
			// WaitDelay backstops the manual drain: if killProcessTree fires and a
			// descendant still pins the pipe, os/exec force-closes the inherited
			// fds shortly after Wait returns so we never hang.
			cmd.WaitDelay = time.Second

			exitedBeforeDeadline, runErr := runBashCommand(cmd, onDataWriter(options.OnData), runCtx.Done())

			return classifyShellRun(ctx.Err(), runCtx.Err(), runErr, timeoutSeconds, exitedBeforeDeadline)
		},
	}
}

// classifyShellRun turns a finished command into pi's `{exitCode}` / thrown
// error pair. It is a pure function of the three signals rather than inline
// code, because its ORDER is the contract and the order is not reachable from a
// live process test: getting a real command to have both aborted AND timed out
// is a race, so a test written that way passes whichever way the branches are
// written. See TestClassifyShellRunPrecedence.
//
//   - Abort wins over timeout when both fired (bash.ts:112-117).
//   - Both are checked BEFORE the exit status, as pi's try/catch is.
//   - A signal-killed child takes 128 + the signal number (pi a8b3dd199,
//     bash.ts:139 `exitCode ?? (signalCode ? 128 + signals[signalCode] : 1)`),
//     so the termination is never mistaken for a clean exit.
//   - A timeout after the shell itself exited (exitedBeforeDeadline set)
//     carries that exit's code and time (pi 06aa6563e).
func classifyShellRun(ctxErr, runCtxErr, runErr error, timeoutSeconds float64, exitedBeforeDeadline *time.Duration) (*int, error) {
	if ctxErr != nil {
		return nil, ErrShellAborted
	}
	var code int
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		code = exitCode(exitErr.ProcessState)
	}
	if errors.Is(runCtxErr, context.DeadlineExceeded) {
		timeout := &ShellTimeoutError{Seconds: timeoutSeconds}
		if exitedBeforeDeadline != nil {
			// pi: Math.round(ms / 100) / 10.
			ms := float64(*exitedBeforeDeadline) / float64(time.Millisecond)
			timeout.ShellExit = &ShellExit{ExitCode: code, AfterSeconds: jstext.MathRound(ms/100) / 10}
		}
		return nil, timeout
	}
	if runErr != nil && exitErr == nil {
		return nil, runErr
	}
	return &code, nil
}

// onDataWriter adapts pi's onData callback to the io.Writer runBashCommand
// feeds. A nil callback discards, which keeps Exec usable without streaming.
func onDataWriter(onData func([]byte)) io.Writer {
	if onData == nil {
		return io.Discard
	}
	return writerFunc(func(p []byte) (int, error) { onData(p); return len(p), nil })
}

type GrepOperations struct {
	// IsDirectory reports whether a path is a directory, erroring if it does
	// not exist with an error that is fs.ErrNotExist (ENOENT): only then does
	// the tool try the path's other spellings.
	IsDirectory func(ctx context.Context, absolutePath string) (bool, error)
	// ReadFile reads a file's contents. Optional: nil reads the local
	// filesystem, as pi's ripgrep does for operations without its readFile
	// (upstream 244e5f5db). NOTE the divergence recorded at the top of this
	// file: pi keeps readFile only as a deprecated, ignored member, because it
	// searches with ripgrep; the port matches in Go and reads each file once,
	// here. Whatever this returns is what grep matches and prints, context
	// lines included.
	ReadFile func(ctx context.Context, absolutePath string) ([]byte, error)
}

// DefaultGrepOperations reads the local filesystem.
func DefaultGrepOperations() GrepOperations {
	return GrepOperations{
		IsDirectory: func(_ context.Context, p string) (bool, error) {
			st, err := os.Stat(p)
			if err != nil {
				return false, err
			}
			return st.IsDir(), nil
		},
		ReadFile: func(_ context.Context, p string) ([]byte, error) { return os.ReadFile(p) },
	}
}

func resolveGrepOperations(ops *GrepOperations) GrepOperations {
	if ops == nil {
		return DefaultGrepOperations()
	}
	resolved := *ops
	if resolved.ReadFile == nil {
		resolved.ReadFile = DefaultGrepOperations().ReadFile
	}
	return resolved
}

// EnvGrepOperations backs the grep tool with an ExecutionEnv.
func EnvGrepOperations(env ExecutionEnv) GrepOperations {
	return GrepOperations{
		IsDirectory: func(ctx context.Context, p string) (bool, error) {
			info, err := env.Stat(ctx, p)
			if err != nil {
				return false, err
			}
			return info.Kind == FileKindDirectory, nil
		},
		ReadFile: env.ReadBinaryFile,
	}
}

// EnvBashOperations backs the shell tools with an ExecutionEnv's Shell half.
func EnvBashOperations(env ExecutionEnv) BashOperations {
	return BashOperations{
		Exec: func(ctx context.Context, command, cwd string, options BashExecOptions) (*int, error) {
			emit := func(chunk string) {
				if options.OnData != nil {
					options.OnData([]byte(chunk))
				}
			}
			timeoutSeconds := 0
			if options.TimeoutSeconds != nil {
				timeoutSeconds = int(*options.TimeoutSeconds)
			}
			res, err := env.Exec(ctx, command, &ShellExecOptions{
				Cwd:            cwd,
				TimeoutSeconds: timeoutSeconds,
				OnStdout:       emit,
				OnStderr:       emit,
			})
			if err != nil {
				return nil, err
			}
			code := res.ExitCode
			return &code, nil
		},
	}
}

// FindOperations are the file operations the find tool performs.
type FindOperations struct {
	Exists func(ctx context.Context, absolutePath string) (bool, error)
	// Glob returns paths matching a pattern. Nil keeps pi's behavior, where the
	// default is a placeholder and real matching happens in the tool via fd.
	// The tool asks for one result past its own limit, shows at most `limit`
	// of what comes back, and reports the limit only when more came back.
	Glob func(ctx context.Context, pattern, cwd string, ignore []string, limit int) ([]string, error)
}

// LsOperations are the file operations the ls tool performs.
type LsOperations struct {
	Exists func(ctx context.Context, absolutePath string) (bool, error)
	// Stat reports whether a path is a directory, erroring if not found.
	Stat func(ctx context.Context, absolutePath string) (isDir bool, err error)
	// Readdir lists a directory's entry names.
	Readdir func(ctx context.Context, absolutePath string) ([]string, error)
}

// --- local defaults (pi's default*Operations) ---

// DefaultReadOperations reads from the local filesystem.
func DefaultReadOperations() ReadOperations {
	return ReadOperations{
		ReadFile: func(_ context.Context, p string) ([]byte, error) { return localReadFile(p) },
		CreateReadStream: func(_ context.Context, p string) (io.ReadCloser, error) {
			return openLocalReadStream(p)
		},
		Access: func(_ context.Context, p string) error { return accessReadable(p) },
		DetectImageMimeType: func(_ context.Context, p string) string {
			return DetectSupportedImageMimeTypeFromFile(p)
		},
	}
}

// DefaultEditOperations reads and writes the local filesystem.
func DefaultEditOperations() EditOperations {
	return EditOperations{
		ReadFile:  func(_ context.Context, p string) ([]byte, error) { return os.ReadFile(p) },
		WriteFile: func(_ context.Context, p, content string) error { return os.WriteFile(p, []byte(content), 0o644) },
		Access:    func(_ context.Context, p string) error { return accessReadWritable(p) },
	}
}

// DefaultWriteOperations writes the local filesystem.
func DefaultWriteOperations() WriteOperations {
	return WriteOperations{
		WriteFile: func(_ context.Context, p, content string) error { return os.WriteFile(p, []byte(content), 0o644) },
		Mkdir:     func(_ context.Context, dir string) error { return os.MkdirAll(dir, 0o755) },
	}
}

// DefaultFindOperations checks the local filesystem. Glob is nil, matching pi,
// whose default is a placeholder because real matching happens in the tool.
func DefaultFindOperations() FindOperations {
	return FindOperations{
		Exists: func(_ context.Context, p string) (bool, error) { return pathExists(p), nil },
		Glob:   nil,
	}
}

// DefaultLsOperations lists the local filesystem.
func DefaultLsOperations() LsOperations {
	return LsOperations{
		Exists: func(_ context.Context, p string) (bool, error) { return pathExists(p), nil },
		Stat: func(_ context.Context, p string) (bool, error) {
			st, err := os.Stat(p)
			if err != nil {
				return false, err
			}
			return st.IsDir(), nil
		},
		Readdir: func(_ context.Context, p string) ([]string, error) {
			entries, err := os.ReadDir(p)
			if err != nil {
				return nil, err
			}
			names := make([]string, 0, len(entries))
			for _, e := range entries {
				names = append(names, e.Name())
			}
			return names, nil
		},
	}
}

// --- resolution: pi is `options?.operations ?? defaultOperations`, i.e.
// WHOLE-OBJECT replacement, not a per-member merge ---
//
// A caller who supplies operations supplies ALL of them; there is no
// spread-over-defaults anywhere in pi's tools. That is why these take a
// POINTER: nil is pi's absent `operations?`, and a non-nil value is used as
// given. Getting this wrong would silently give an injected remote filesystem a
// local fallback for any member its author left out — the opposite of what the
// seam is for.
//
// The one optional member, ReadOperations.DetectImageMimeType, is handled at
// its call site the way pi does it (`ops.detectImageMimeType ? ... : undefined`,
// read.ts:250) rather than by filling.

func resolveReadOperations(ops *ReadOperations) ReadOperations {
	if ops == nil {
		return DefaultReadOperations()
	}
	return *ops
}

func resolveEditOperations(ops *EditOperations) EditOperations {
	if ops == nil {
		return DefaultEditOperations()
	}
	return *ops
}

func resolveWriteOperations(ops *WriteOperations) WriteOperations {
	if ops == nil {
		return DefaultWriteOperations()
	}
	return *ops
}

func resolveFindOperations(ops *FindOperations) FindOperations {
	if ops == nil {
		return DefaultFindOperations()
	}
	return *ops
}

func resolveLsOperations(ops *LsOperations) LsOperations {
	if ops == nil {
		return DefaultLsOperations()
	}
	return *ops
}

// --- the bridge: an ExecutionEnv can back the coding-agent seams ---
//
// pi has two injection designs for the same tools — coding-agent's narrow
// per-tool Operations and pi-durable's broad ExecutionEnv — and they meet
// here rather than being duplicated into two tool trees.
//
// NOTE: under the mirror ruling ExecutionEnv belongs with its upstream home,
// packages/durable/src/env, so it moves out of package coding when the Go
// durable package lands. These seven Env*Operations bridges are what absorbs
// that break.

// EnvReadOperations backs the read tool with an ExecutionEnv.
func EnvReadOperations(env ExecutionEnv) ReadOperations {
	return ReadOperations{
		ReadFile: env.ReadBinaryFile,
		Access: func(ctx context.Context, p string) error {
			_, err := env.Stat(ctx, p)
			return err
		},
	}
}

// EnvEditOperations backs the edit tool with an ExecutionEnv.
func EnvEditOperations(env ExecutionEnv) EditOperations {
	return EditOperations{
		ReadFile: env.ReadBinaryFile,
		WriteFile: func(ctx context.Context, p, content string) error {
			return env.WriteFile(ctx, p, []byte(content))
		},
		Access: func(ctx context.Context, p string) error {
			_, err := env.Stat(ctx, p)
			return err
		},
	}
}

// EnvWriteOperations backs the write tool with an ExecutionEnv. Mkdir is a
// no-op because ExecutionEnv.WriteFile already creates parent directories,
// which is pi's own contract for it ("creating parent directories when
// supported").
func EnvWriteOperations(env ExecutionEnv) WriteOperations {
	return WriteOperations{
		WriteFile: func(ctx context.Context, p, content string) error {
			return env.WriteFile(ctx, p, []byte(content))
		},
		Mkdir: func(context.Context, string) error { return nil },
	}
}

// EnvLsOperations backs the ls tool with an ExecutionEnv.
func EnvLsOperations(env ExecutionEnv) LsOperations {
	return LsOperations{
		Exists: env.Exists,
		Stat: func(ctx context.Context, p string) (bool, error) {
			info, err := env.Stat(ctx, p)
			if err != nil {
				return false, err
			}
			return info.Kind == FileKindDirectory, nil
		},
		Readdir: func(ctx context.Context, p string) ([]string, error) {
			entries, err := env.ListDir(ctx, p)
			if err != nil {
				return nil, err
			}
			names := make([]string, 0, len(entries))
			for _, e := range entries {
				names = append(names, filepath.Base(e.Name))
			}
			return names, nil
		},
	}
}

// EnvFindOperations backs the find tool with an ExecutionEnv. Glob stays nil,
// as in pi's default: an env exposes no glob, so matching stays with the tool.
func EnvFindOperations(env ExecutionEnv) FindOperations {
	return FindOperations{Exists: env.Exists}
}

// localReadFile is os.ReadFile plus Node's EISDIR text. Node's fs.readFile
// raises `EISDIR: illegal operation on a directory, read` for a directory and
// Go's os.ReadFile reports something else, so the local filesystem
// implementation is where that difference is reconciled — which is also where
// Node keeps it.
func localReadFile(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		return nil, errEISDIR
	}
	return os.ReadFile(path)
}

// accessReadable mirrors pi's fsAccess(path, R_OK).
func accessReadable(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	return f.Close()
}

// accessReadWritable mirrors pi's fsAccess(path, R_OK|W_OK).
func accessReadWritable(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return f.Close()
}

// pathExists is pi's path-utils pathExists, the local find and ls tools'
// exists check: whether the path names an entry, following links, so a
// dangling one does not exist; any failure to check answers false.
func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
