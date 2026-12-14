package coding

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/sky-valley/pi/internal/jstext"
	"github.com/sky-valley/pi/internal/nodepath"
)

// Shell resolution, ported from pi's utils/shell.ts.

// CommandTransport is how a command reaches the shell: pi's
// ShellConfig.commandTransport, "argv" | "stdin" | "env".
type CommandTransport string

const (
	// CommandTransportArgv appends the command to the shell's args
	// (`bash -c <command>`).
	CommandTransportArgv CommandTransport = "argv"
	// CommandTransportStdin writes the command to the shell's stdin
	// (`bash -s`), for the legacy WSL launcher, which mangles `-c` quoting.
	CommandTransportStdin CommandTransport = "stdin"
	// CommandTransportEnv sets the command in ShellCommandEnvVar, for bash
	// builds for Windows, whose Cygwin runtime cuts and splits argv.
	CommandTransportEnv CommandTransport = "env"
)

// ShellCommandEnvVar is pi's SHELL_COMMAND_ENV_VAR: the environment variable
// that carries the command when CommandTransport is CommandTransportEnv.
const ShellCommandEnvVar = "PI_BASH_COMMAND"

// windowsEnvCommandRunner is pi's WINDOWS_ENV_COMMAND_RUNNER (shell.ts,
// upstream 4b9d057f0), the `-c` script of the env transport. Bash builds for
// Windows (Git Bash, MSYS2, Cygwin) parse their command line with the Cygwin
// runtime, which silently cuts quoted arguments after about 8 KB and splits
// unquoted ones at newlines (pi #12340), so `bash -c <command>` can run only
// part of a command; an environment variable arrives whole or not at all. The
// runner drops the variable before the command runs so child processes do not
// inherit it, and fails if it is missing, for callers that still append the
// command to the args. The `unset` shares the command's first line, so
// $LINENO and error line numbers match `bash -c`; `--` keeps a command that
// starts with `-` from being read as an option of `eval`.
const windowsEnvCommandRunner = `: "${` + ShellCommandEnvVar + `?pi: the command was not passed in ` +
	ShellCommandEnvVar + `}"; eval -- "unset ` + ShellCommandEnvVar + `; $` + ShellCommandEnvVar + `"`

// ShellConfig is pi's ShellConfig: the shell to spawn, its args, and how the
// command reaches it. An empty CommandTransport is pi's absent
// commandTransport, which is argv.
type ShellConfig struct {
	Shell            string
	Args             []string
	CommandTransport CommandTransport
}

// command builds the process pi spawns to run command under c (bash.ts
// createLocalShellOperations, durable NodeExecutionEnv.exec): the command is
// appended to the args (argv, the default), written to stdin, or set in
// ShellCommandEnvVar on top of env. env is the child's environment, nil
// inheriting this process's, as for exec.Cmd.
func (c ShellConfig) command(ctx context.Context, command string, env []string) *exec.Cmd {
	args := c.Args
	switch c.CommandTransport {
	case CommandTransportStdin, CommandTransportEnv:
	default:
		args = append(slices.Clone(args), command)
	}
	cmd := exec.CommandContext(ctx, c.Shell, args...)
	switch c.CommandTransport {
	case CommandTransportStdin:
		cmd.Stdin = strings.NewReader(command)
	case CommandTransportEnv:
		if env == nil {
			env = os.Environ()
		}
		env = append(slices.Clip(env), ShellCommandEnvVar+"="+command)
	}
	cmd.Env = env
	return cmd
}

// shellHost is what pi's shell.ts reads from the process it runs in: the
// platform, the environment, the filesystem existence check and the
// processes it spawns. The resolvers take it as a value so their Windows
// branches are testable on every host, as pi's tests stub process.platform,
// process.env, accessSync and spawnSync.
type shellHost struct {
	windows bool
	getenv  func(string) string
	// exists is pi's shellPathExists.
	exists func(string) bool
	// spawnSync runs a command (the PATH search, `where` on Windows and
	// `which` elsewhere, or git) and reports its stdout and whether it
	// exited 0.
	spawnSync func(command string, args ...string) (stdout string, ok bool)
}

var localShellHost = shellHost{
	windows:   runtime.GOOS == "windows",
	getenv:    os.Getenv,
	exists:    shellPathExists,
	spawnSync: spawnSync,
}

// spawnSyncTimeout is pi's spawnSync timeout for `where`, `which` and git.
const spawnSyncTimeout = 5 * time.Second

// spawnSync is pi's spawnSync(command, args, {timeout: 5000}): the command
// runs from PATH as Node would spawn it, a relative PATH entry included
// (os/exec reports that as exec.ErrDot, which is cleared), and only a zero
// exit counts.
func spawnSync(command string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), spawnSyncTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, command, args...)
	if errors.Is(cmd.Err, exec.ErrDot) {
		cmd.Err = nil
	}
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}

// lineBreakRE is pi's /\r?\n/.
var lineBreakRE = regexp.MustCompile(`\r?\n`)

// windowsAccessPath is the path Node's fs bindings hand libuv on Windows:
// path.win32.toNamespacedPath of the given one, resolved against the working
// directory and in its long `\\?\` (or `\\?\UNC\`) form, which also lifts
// MAX_PATH. It is here, unconstrained, so it is testable on every host.
func windowsAccessPath(path string) string { return nodepath.Win32.ToNamespacedPath(path) }

// legacyWslBashRE matches the legacy Windows-bundled WSL launcher
// (C:\Windows\System32\bash.exe, or the WoW64 sysnative redirect) after path
// normalization, for when the Windows directory is unknown. The launcher
// mishandles `-c "<cmd>"` quoting, so commands go via stdin.
var legacyWslBashRE = regexp.MustCompile(`^[a-z]:\\windows\\(?:system32|sysnative)\\bash\.exe$`)

// driveAbsoluteRE is pi's /^[a-z]:[\\/]/i. JavaScript's non-Unicode `i`
// folds ASCII only, so the class is spelled out rather than given Go's (?i),
// which would also take the Kelvin sign for a k.
var driveAbsoluteRE = regexp.MustCompile(`^[a-zA-Z]:[\\/]`)

// isLegacyWslBashPath ports pi's isLegacyWslBashPath (shell.ts, upstream
// 61060ddf8): the launcher is System32\bash.exe or Sysnative\bash.exe under
// the actual Windows directory (%SystemRoot%), compared after path.win32
// normalization and JavaScript lowercasing. A SystemRoot that is not
// drive-absolute recognizes nothing; the conventional C:\Windows paths are
// the fallback only when SystemRoot is unset or empty.
func isLegacyWslBashPath(path, systemRoot string) bool {
	normalized := jstext.ToLower(nodepath.Win32.Normalize(path))
	if systemRoot != "" {
		if !driveAbsoluteRE.MatchString(systemRoot) {
			return false
		}
		for _, directory := range []string{"System32", "Sysnative"} {
			if normalized == jstext.ToLower(nodepath.Win32.Join(systemRoot, directory, "bash.exe")) {
				return true
			}
		}
		return false
	}
	return legacyWslBashRE.MatchString(normalized)
}

// bashShellConfig ports pi's getBashShellConfig: legacy WSL bash takes the
// command on stdin (`bash -s`), a bash build for Windows takes it in
// ShellCommandEnvVar (`bash -c <runner>`, upstream 4b9d057f0), and every
// other bash takes `bash -c <command>` with no commandTransport set.
func (h shellHost) bashShellConfig(shell string) ShellConfig {
	if isLegacyWslBashPath(shell, h.getenv("SystemRoot")) {
		return ShellConfig{Shell: shell, Args: []string{"-s"}, CommandTransport: CommandTransportStdin}
	}
	if h.windows && isWindowsBashPath(shell) {
		return ShellConfig{Shell: shell, Args: []string{"-c", windowsEnvCommandRunner}, CommandTransport: CommandTransportEnv}
	}
	return ShellConfig{Shell: shell, Args: []string{"-c"}}
}

// isWindowsBashPath ports pi's isWindowsBashPath: the file is named bash.exe
// or bash, after path.win32 normalization and JavaScript lowercasing, and no
// directory on the way is named WindowsApps. Other custom shells keep argv;
// launchers under WindowsApps (the bash.exe alias and its package
// directories) start WSL, which does not receive Windows environment
// variables.
func isWindowsBashPath(path string) bool {
	segments := strings.Split(jstext.ToLower(nodepath.Win32.Normalize(path)), `\`)
	name := segments[len(segments)-1]
	return (name == "bash.exe" || name == "bash") && !slices.Contains(segments[:len(segments)-1], "windowsapps")
}

// findExecutableOnPath ports pi's findExecutableOnPath: it runs `where`
// (Windows) or `which` and takes the first line of the trimmed output, or ""
// when the search fails or prints nothing. On Windows pi re-checks the match
// with shellPathExists (`where` can print paths that do not exist);
// elsewhere it trusts `which` (Termux and special filesystems).
func (h shellHost) findExecutableOnPath(executable string) string {
	command := "which"
	if h.windows {
		command = "where"
	}
	stdout, ok := h.spawnSync(command, executable)
	if !ok || stdout == "" {
		return ""
	}
	firstMatch := lineBreakRE.Split(jstext.Trim(stdout), 2)[0]
	if firstMatch == "" {
		return ""
	}
	if h.windows && !h.exists(firstMatch) {
		return ""
	}
	return firstMatch
}

// gitForWindowsShellSuffix is where Git for Windows reports its POSIX shell:
// <root>/usr/bin/sh.exe (pi GIT_FOR_WINDOWS_SHELL_SUFFIX).
var gitForWindowsShellSuffix = nodepath.Win32.Join("usr", "bin", "sh.exe")

// findGitBashOfGitOnPath ports pi's findGitBashOfGitOnPath (upstream
// e8ee38887): Git Bash of the Git for Windows installation whose git.exe is on
// PATH. Git reports where it is installed (`git var GIT_SHELL_PATH`, Git
// 2.47+), so this works for any install directory and PATH layout (`cmd`,
// `bin`, `mingw64\bin`, `ucrt64\bin`, package-manager shims). It returns
// <root>\bin\bash.exe, not the shell Git reports: that launcher sets up
// MSYSTEM and PATH, without which usr\bin\bash.exe cannot find tools like
// `ls`. "" when there is no git, it is older, or the layout differs.
func (h shellHost) findGitBashOfGitOnPath() string {
	git := h.findExecutableOnPath("git.exe")
	if git == "" {
		return ""
	}
	stdout, ok := h.spawnSync(git, "var", "GIT_SHELL_PATH")
	if !ok {
		return ""
	}
	gitShell := nodepath.Win32.Normalize(jstext.Trim(stdout))
	// The suffix is ASCII, so it ends the path in the same bytes it ends the
	// lowercased path in.
	if !strings.HasSuffix(jstext.ToLower(gitShell), `\`+gitForWindowsShellSuffix) {
		return ""
	}
	bash := nodepath.Win32.Join(gitShell[:len(gitShell)-len(gitForWindowsShellSuffix)], "bin", "bash.exe")
	if !h.exists(bash) {
		return ""
	}
	return bash
}

// GetShellConfig ports pi's getShellConfig (shell.ts), root-exported upstream.
// pi never uses $SHELL or cmd: Unix resolves /bin/bash, then bash on PATH,
// then sh; Windows resolves Git Bash in known locations, then Git Bash of git
// on PATH, then bash.exe on PATH, else errors. A non-empty customShellPath is
// pi's explicit shellPath: it wins over every platform default, and a missing
// one is an error, not a fallback.
func GetShellConfig(customShellPath string) (ShellConfig, error) {
	return localShellHost.shellConfig(customShellPath)
}

func (h shellHost) shellConfig(customShellPath string) (ShellConfig, error) {
	if customShellPath != "" {
		if h.exists(customShellPath) {
			return h.bashShellConfig(customShellPath), nil
		}
		return ShellConfig{}, errors.New("Custom shell path not found: " + customShellPath)
	}
	if h.windows {
		var paths []string
		if pf := h.getenv("ProgramFiles"); pf != "" {
			paths = append(paths, pf+`\Git\bin\bash.exe`)
		}
		if pf86 := h.getenv("ProgramFiles(x86)"); pf86 != "" {
			paths = append(paths, pf86+`\Git\bin\bash.exe`)
		}
		for _, p := range paths {
			if h.exists(p) {
				return h.bashShellConfig(p), nil
			}
		}
		// Git Bash installed elsewhere, found through git on PATH. This must
		// precede the generic bash.exe lookup, which usually finds the WSL
		// launcher in System32 first.
		if p := h.findGitBashOfGitOnPath(); p != "" {
			return h.bashShellConfig(p), nil
		}
		if p := h.findExecutableOnPath("bash.exe"); p != "" {
			return h.bashShellConfig(p), nil
		}
		var b strings.Builder
		b.WriteString("No bash shell found. Options:\n")
		b.WriteString("  1. Install Git for Windows: https://git-scm.com/download/win\n")
		b.WriteString("  2. Add your bash to PATH (Cygwin, MSYS2, etc.)\n")
		b.WriteString("  3. Set shellPath in settings.json\n\n")
		b.WriteString("Searched Git Bash in:\n")
		for i, p := range paths {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString("  " + p)
		}
		b.WriteString("\n  the Git for Windows installation of git.exe on PATH")
		return ShellConfig{}, errors.New(b.String())
	}

	// Unix: try /bin/bash, then bash on PATH, then fall back to sh.
	if h.exists("/bin/bash") {
		return h.bashShellConfig("/bin/bash"), nil
	}
	if p := h.findExecutableOnPath("bash"); p != "" {
		return h.bashShellConfig(p), nil
	}
	return ShellConfig{Shell: "sh", Args: []string{"-c"}}, nil
}

// powershellArgs ports pi's POWERSHELL_ARGS (shell.ts, upstream 80e62761f):
// no profile, no interactive prompts, and a process-scoped execution-policy
// bypass so the machine policy is left alone.
var powershellArgs = []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command"}

// GetPowerShellConfig ports pi's getPowerShellConfig, root-exported upstream:
// Windows only, preferring PowerShell 7 (pwsh) over Windows PowerShell. The
// order (upstream 61060ddf8) is pwsh.exe on PATH,
// %ProgramFiles%\PowerShell\7\pwsh.exe, powershell.exe on PATH, then
// %SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe, the
// directories joined as path.win32 does. pi throws on both failures; the
// error strings are byte-exact, since the tool surfaces them to the model.
func GetPowerShellConfig() (ShellConfig, error) {
	return localShellHost.powerShellConfig()
}

func (h shellHost) powerShellConfig() (ShellConfig, error) {
	if !h.windows {
		return ShellConfig{}, errors.New("The powershell tool is only available on Windows.")
	}
	shell := h.findExecutableOnPath("pwsh.exe")
	// Installation directories may be on any drive and need not be on PATH.
	if programFiles := h.getenv("ProgramFiles"); shell == "" && programFiles != "" {
		if pwsh7 := nodepath.Win32.Join(programFiles, "PowerShell", "7", "pwsh.exe"); h.exists(pwsh7) {
			shell = pwsh7
		}
	}
	if shell == "" {
		shell = h.findExecutableOnPath("powershell.exe")
	}
	if systemRoot := h.getenv("SystemRoot"); shell == "" && systemRoot != "" {
		windowsPowerShell := nodepath.Win32.Join(systemRoot, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		if h.exists(windowsPowerShell) {
			shell = windowsPowerShell
		}
	}
	if shell == "" {
		return ShellConfig{}, errors.New("No PowerShell executable found. Install PowerShell or add powershell.exe/pwsh.exe to PATH.")
	}
	return ShellConfig{Shell: shell, Args: slices.Clone(powershellArgs)}, nil
}

// cacheShellConfig is pi's cacheShellConfig (shell.ts, upstream f710a8ba5): on
// Windows it wraps a shell lookup so the lookup runs again only when the shell
// it found is gone; elsewhere it returns resolve unchanged. A Windows lookup
// may run `where.exe` and git (~100 to 250 ms), while checking the found file
// is one existence check, which also accepts Store (MSIX) app execution
// aliases. A failed lookup is not kept. Safe for concurrent use: tools may run
// in parallel.
func (h shellHost) cacheShellConfig(resolve func() (ShellConfig, error)) func() (ShellConfig, error) {
	// Unix lookups are already one existence check for /bin/bash.
	if !h.windows {
		return resolve
	}
	var (
		mu     sync.Mutex
		cached *ShellConfig
	)
	return func() (ShellConfig, error) {
		mu.Lock()
		defer mu.Unlock()
		if cached == nil || !h.exists(cached.Shell) {
			shellConfig, err := resolve()
			if err != nil {
				cached = nil
				return ShellConfig{}, err
			}
			cached = &shellConfig
		}
		return *cached, nil
	}
}
