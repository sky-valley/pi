package coding

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// fakeShellHost stands in for pi's stubbed process.platform, process.env,
// accessSync and spawnSync: env holds the variables that are set, exists
// answers access(F_OK) (every path exists when it is nil), and onPath is what
// `where`/`which` print for an executable (a failed search when absent, or
// when the platform's search command is not the one spawned).
func fakeShellHost(windows bool, env map[string]string, exists func(string) bool, onPath map[string]string) shellHost {
	if exists == nil {
		exists = func(string) bool { return true }
	}
	return shellHost{
		windows: windows,
		getenv:  func(key string) string { return env[key] },
		exists:  exists,
		spawnSync: func(command string, args ...string) (string, bool) {
			want := "which"
			if windows {
				want = "where"
			}
			if command != want || len(args) != 1 {
				return "", false
			}
			p, ok := onPath[args[0]]
			if !ok {
				return "", false
			}
			return p + "\r\n", true
		},
	}
}

// existsOnly is an access(F_OK) that succeeds for exactly the given paths.
func existsOnly(paths ...string) func(string) bool {
	return func(p string) bool {
		for _, ok := range paths {
			if p == ok {
				return true
			}
		}
		return false
	}
}

const storeAliasesDir = `D:\Users\test\AppData\Local\Microsoft\WindowsApps`

// TestWindowsStoreShellAliases ports shell-path-exists.test.ts (upstream
// 28bea006b): runnable Store app-execution aliases pass access(F_OK), so they
// resolve from PATH and as an explicit shell path, while a PATH result that
// fails the check is still rejected.
func TestWindowsStoreShellAliases(t *testing.T) {
	for _, executable := range []string{"bash.exe", "pwsh.exe"} {
		t.Run("accepts "+executable+" found on PATH", func(t *testing.T) {
			alias := storeAliasesDir + `\` + executable
			h := fakeShellHost(true, nil, nil, map[string]string{executable: alias})
			var shell string
			var err error
			if executable == "pwsh.exe" {
				shell, _, _, err = unpackShellConfig(h.powerShellConfig())
			} else {
				shell, _, _, err = unpackShellConfig(h.shellConfig(""))
			}
			if err != nil {
				t.Fatal(err)
			}
			if shell != alias {
				t.Fatalf("shell = %q, want %q", shell, alias)
			}
		})
	}

	t.Run("accepts an explicitly configured shell alias", func(t *testing.T) {
		alias := storeAliasesDir + `\bash.exe`
		shell, _, _, err := unpackShellConfig(fakeShellHost(true, nil, nil, nil).shellConfig(alias))
		if err != nil {
			t.Fatal(err)
		}
		if shell != alias {
			t.Fatalf("shell = %q, want %q", shell, alias)
		}
	})

	t.Run("still rejects PATH results that fail the existence check", func(t *testing.T) {
		windowsPowerShell := `D:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`
		h := fakeShellHost(true, nil, existsOnly(windowsPowerShell), map[string]string{
			"pwsh.exe":       storeAliasesDir + `\pwsh.exe`,
			"powershell.exe": windowsPowerShell,
		})
		shell, _, _, err := unpackShellConfig(h.powerShellConfig())
		if err != nil {
			t.Fatal(err)
		}
		if shell != windowsPowerShell {
			t.Fatalf("shell = %q, want %q", shell, windowsPowerShell)
		}
	})
}

// TestUnixShellExistenceChecks ports the Unix half of shell-path-exists.test.ts:
// the access(F_OK) check gates /bin/bash and an explicit shell path, and a
// failing /bin/bash falls back to bash on PATH.
func TestUnixShellExistenceChecks(t *testing.T) {
	t.Run("accepts /bin/bash when access(F_OK) succeeds", func(t *testing.T) {
		shell, _, _, err := unpackShellConfig(fakeShellHost(false, nil, nil, nil).shellConfig(""))
		if err != nil {
			t.Fatal(err)
		}
		if shell != "/bin/bash" {
			t.Fatalf("shell = %q, want /bin/bash", shell)
		}
	})

	t.Run("falls back to bash on PATH when /bin/bash fails access(F_OK)", func(t *testing.T) {
		h := fakeShellHost(false, nil, existsOnly(), map[string]string{"bash": "/usr/local/bin/bash"})
		shell, _, _, err := unpackShellConfig(h.shellConfig(""))
		if err != nil {
			t.Fatal(err)
		}
		if shell != "/usr/local/bin/bash" {
			t.Fatalf("shell = %q, want /usr/local/bin/bash", shell)
		}
	})

	t.Run("rejects an explicitly configured shell path that fails access(F_OK)", func(t *testing.T) {
		_, _, _, err := unpackShellConfig(fakeShellHost(false, nil, existsOnly(), nil).shellConfig("/missing/bash"))
		if err == nil {
			t.Fatal("want an error, got none")
		}
		if got, want := err.Error(), "Custom shell path not found: /missing/bash"; got != want {
			t.Fatalf("error\n got: %q\nwant: %q", got, want)
		}
	})
}

// TestFindExecutableOnPathRunsWhich: pi spawns `which` and trusts its first
// line, so a bash found through a relative PATH entry is used, where Go's
// exec.LookPath refuses it (exec.ErrDot) and resolution would fall to sh.
func TestFindExecutableOnPathRunsWhich(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix `which`")
	}
	if _, err := os.Stat("/usr/bin/which"); err != nil {
		t.Skip("no /usr/bin/which")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "bash"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("PATH", "sub:/bin:/usr/bin")
	noBinBash := localShellHost
	noBinBash.exists = func(string) bool { return false }
	shell, _, _, err := unpackShellConfig(noBinBash.shellConfig(""))
	if err != nil {
		t.Fatal(err)
	}
	if shell != "sub/bash" {
		t.Fatalf("shell = %q, want which's sub/bash", shell)
	}
}

// TestFindExecutableOnPathOutput pins how pi reads the search's output: only
// a zero exit with output counts, the output is trimmed, and the first line
// (split on \r?\n) is the match; Windows re-checks it, unix trusts it.
func TestFindExecutableOnPathOutput(t *testing.T) {
	for _, tt := range []struct {
		windows bool
		stdout  string
		ok      bool
		exists  func(string) bool
		want    string
	}{
		{false, "/usr/local/bin/bash\n/usr/bin/bash\n", true, existsOnly(), "/usr/local/bin/bash"},
		{false, "  \n/opt/bash\r\n", true, nil, "/opt/bash"},
		{false, "/usr/local/bin/bash\n", false, nil, ""},
		{false, "", true, nil, ""},
		{false, " \n ", true, nil, ""},
		{true, "C:\\a\\bash.exe\r\nC:\\b\\bash.exe\r\n", true, existsOnly(`C:\a\bash.exe`), `C:\a\bash.exe`},
		{true, "C:\\a\\bash.exe\r\nC:\\b\\bash.exe\r\n", true, existsOnly(`C:\b\bash.exe`), ""},
	} {
		h := fakeShellHost(tt.windows, nil, tt.exists, nil)
		var gotCommand string
		h.spawnSync = func(command string, _ ...string) (string, bool) { gotCommand = command; return tt.stdout, tt.ok }
		if got := h.findExecutableOnPath("bash"); got != tt.want {
			t.Errorf("windows=%v stdout=%q ok=%v: got %q, want %q", tt.windows, tt.stdout, tt.ok, got, tt.want)
		}
		if want := map[bool]string{false: "which", true: "where"}[tt.windows]; gotCommand != want {
			t.Errorf("windows=%v ran %q, want %q", tt.windows, gotCommand, want)
		}
	}
}

// TestWindowsAccessPathIsNamespaced: Node's fs bindings pass every path
// through path.toNamespacedPath before libuv sees it, so on Windows
// access(F_OK) asks GetFileAttributesW about the long form (which also lifts
// MAX_PATH). Expectations are Node v26.4.0's own answers.
func TestWindowsAccessPathIsNamespaced(t *testing.T) {
	for in, want := range map[string]string{
		`C:\a\..\b`:                    `\\?\C:\b`,
		`c:/Windows/System32/bash.exe`: `\\?\c:\Windows\System32\bash.exe`,
		`\\server\share\dir\bash.exe`:  `\\?\UNC\server\share\dir\bash.exe`,
		`\\?\c:\a\..\b`:                `\\?\c:\b`,
		`\\.\pipe\x`:                   `\\.\pipe\x`,
		storeAliasesDir + `\pwsh.exe`:  `\\?\` + storeAliasesDir + `\pwsh.exe`,
	} {
		if got := windowsAccessPath(in); got != want {
			t.Errorf("windowsAccessPath(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestWindowsGitBashCandidates pins pi's Git Bash search: %ProgramFiles%
// then %ProgramFiles(x86)%, each \Git\bin\bash.exe, and the no-bash error
// lists both candidates in that order.
func TestWindowsGitBashCandidates(t *testing.T) {
	env := map[string]string{"ProgramFiles": `C:\Program Files`, "ProgramFiles(x86)": `C:\Program Files (x86)`}
	x86 := `C:\Program Files (x86)\Git\bin\bash.exe`
	got, err := fakeShellHost(true, env, existsOnly(x86), nil).shellConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if want := windowsEnvBashConfig(x86); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	_, err = fakeShellHost(true, env, existsOnly(), nil).shellConfig("")
	want := "No bash shell found. Options:\n" +
		"  1. Install Git for Windows: https://git-scm.com/download/win\n" +
		"  2. Add your bash to PATH (Cygwin, MSYS2, etc.)\n" +
		"  3. Set shellPath in settings.json\n\n" +
		"Searched Git Bash in:\n" +
		"  C:\\Program Files\\Git\\bin\\bash.exe\n" +
		"  C:\\Program Files (x86)\\Git\\bin\\bash.exe\n" +
		"  the Git for Windows installation of git.exe on PATH"
	if err == nil || err.Error() != want {
		t.Fatalf("no-bash error\n got: %v\nwant: %q", err, want)
	}
}

// TestWindowsGitBashOfGitOnPath ports windows-shell-config.test.ts's 'Git Bash
// discovery through git on PATH' (upstream e8ee38887, #12408): a Git for
// Windows installed outside Program Files is found by asking the git.exe on
// PATH for its shell (`git var GIT_SHELL_PATH`, Git 2.47+), which must precede
// bash.exe on PATH, usually the WSL launcher.
func TestWindowsGitBashOfGitOnPath(t *testing.T) {
	const (
		git              = `G:\Programmi Aggiuntivi\Git\cmd\git.exe`
		gitBash          = `G:\Programmi Aggiuntivi\Git\bin\bash.exe`
		wslBash          = `C:\Windows\System32\bash.exe`
		programFilesBash = `C:\Program Files\Git\bin\bash.exe`
	)
	env := map[string]string{"ProgramFiles": `C:\Program Files`, "ProgramFiles(x86)": `C:\Program Files (x86)`, "SystemRoot": `C:\Windows`}
	// onPath answers `where` for git.exe and bash.exe and `git var
	// GIT_SHELL_PATH` with gitShellPath (a failure when empty); spawned
	// records every command run.
	host := func(exists func(string) bool, gitShellPath string, spawned *[]string) shellHost {
		h := fakeShellHost(true, env, exists, nil)
		h.spawnSync = func(command string, args ...string) (string, bool) {
			*spawned = append(*spawned, command+" "+strings.Join(args, " "))
			switch {
			case command == "where" && len(args) == 1:
				found, ok := map[string]string{"git.exe": git, "bash.exe": wslBash}[args[0]]
				return found + "\r\n", ok
			case command == git && strings.Join(args, " ") == "var GIT_SHELL_PATH":
				return gitShellPath + "\n", gitShellPath != ""
			}
			t.Fatalf("unexpected spawn: %s %v", command, args)
			return "", false
		}
		return h
	}

	t.Run("prefers Git Bash of git on PATH over the WSL launcher on PATH", func(t *testing.T) {
		var spawned []string
		got, err := host(existsOnly(git, gitBash, wslBash), "G:/Programmi Aggiuntivi/Git/usr/bin/sh.exe", &spawned).shellConfig("")
		if want := windowsEnvBashConfig(gitBash); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("shellConfig() = %+v, %v; want %+v", got, err, want)
		}
	})

	t.Run("keeps Git Bash under ProgramFiles first without running git", func(t *testing.T) {
		var spawned []string
		got, err := host(existsOnly(programFilesBash, git, gitBash), "G:/Programmi Aggiuntivi/Git/usr/bin/sh.exe", &spawned).shellConfig("")
		if want := windowsEnvBashConfig(programFilesBash); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("shellConfig() = %+v, %v; want %+v", got, err, want)
		}
		if len(spawned) != 0 {
			t.Fatalf("spawned %q, want nothing", spawned)
		}
	})

	for _, tc := range []struct{ name, gitShellPath string }{
		{"git without GIT_SHELL_PATH (before 2.47)", ""},
		{"a shell outside a Git for Windows layout", "G:/Tools/sh.exe"},
		{"a Git for Windows root without its Bash launcher", "G:/Programmi Aggiuntivi/Other/usr/bin/sh.exe"},
	} {
		t.Run("falls back to bash.exe on PATH for "+tc.name, func(t *testing.T) {
			var spawned []string
			got, err := host(existsOnly(git, gitBash, wslBash), tc.gitShellPath, &spawned).shellConfig("")
			want := ShellConfig{Shell: wslBash, Args: []string{"-s"}, CommandTransport: CommandTransportStdin}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("shellConfig() = %+v, %v; want %+v", got, err, want)
			}
		})
	}
}

// TestShellPathExistsFollowsSymlinks pins access(F_OK) on the real filesystem:
// it follows symlinks, so a dangling one does not exist, and a directory does.
func TestShellPathExistsFollowsSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows access(F_OK) is GetFileAttributesW, which does not follow links")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "bash")
	if err := os.WriteFile(file, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	dangling := filepath.Join(dir, "dangling")
	if err := os.Symlink(filepath.Join(dir, "missing"), dangling); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{
		file:                           true,
		link:                           true,
		dir:                            true,
		dangling:                       false,
		filepath.Join(dir, "missing"):  false,
		"":                             false,
		filepath.Join(file, "nothing"): false,
	} {
		if got := shellPathExists(path); got != want {
			t.Errorf("shellPathExists(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestLegacyWslBashUnderSystemRoot ports windows-shell-config.test.ts and the
// durable env-node.test.ts transport table (upstream 61060ddf8): the legacy
// WSL launcher is recognized under the actual Windows directory, a SystemRoot
// that is not drive-absolute recognizes nothing, and the conventional
// C:\Windows paths are the fallback only when SystemRoot is unset or empty.
func TestLegacyWslBashUnderSystemRoot(t *testing.T) {
	for _, tt := range []struct {
		systemRoot *string
		shell      string
		stdin      bool
	}{
		// windows-shell-config.test.ts
		{ptr(`D:\WinNT\`), `d:/WINNT/System32/BASH.EXE`, true},
		{ptr(`D:\WinNT`), `D:\WinNT\Sysnative\bash.exe`, true},
		{nil, `E:\Windows\System32\bash.exe`, true},
		{ptr(`D:\WinNT`), `D:\Git\bin\bash.exe`, false},
		{ptr(`D:\WinNT`), `E:\Windows\System32\bash.exe`, false},
		{ptr(`WinNT`), `C:\Windows\System32\bash.exe`, false},
		// durable env-node.test.ts
		{nil, `C:\Windows\System32\bash.exe`, true},
		{ptr(`D:\WinNT`), `D:\WinNT\System32\bash.exe`, true},
		{ptr(`D:\WinNT`), `D:\WinNT\Sysnative\bash.exe`, true},
		{ptr(``), `D:\WinNT\System32\bash.exe`, false},
		{ptr(`D:\WinNT`), `E:\Windows\System32\bash.exe`, false},
		// JavaScript's toLowerCase maps U+0130 to "i" + U+0307, not to "i",
		// so this is not the conventional launcher path to pi.
		{nil, "C:\\W\u0130NDOWS\\System32\\bash.exe", false},
		// pi's /^[a-z]:[\\/]/i is not a Unicode regex: the Kelvin sign is
		// not a drive letter, so this SystemRoot recognizes nothing.
		{ptr("\u212A:\\WinNT"), `K:\WinNT\System32\bash.exe`, false},
		// A drive-relative SystemRoot is not drive-absolute either, even when
		// the shell path joins to it exactly.
		{ptr(`C:WinNT`), `C:WinNT\System32\bash.exe`, false},
	} {
		env := map[string]string{}
		label := "unset"
		if tt.systemRoot != nil {
			env["SystemRoot"] = *tt.systemRoot
			label = strconv.Quote(*tt.systemRoot)
		}
		got, err := fakeShellHost(true, env, nil, nil).shellConfig(tt.shell)
		if err != nil {
			t.Fatalf("SystemRoot=%s %q: %v", label, tt.shell, err)
		}
		// Every other bash.exe here is a bash build for Windows to pi, so it
		// takes the env transport (upstream 4b9d057f0).
		want := windowsEnvBashConfig(tt.shell)
		if tt.stdin {
			want = ShellConfig{Shell: tt.shell, Args: []string{"-s"}, CommandTransport: CommandTransportStdin}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("SystemRoot=%s %q: got %+v, want %+v", label, tt.shell, got, want)
		}
	}
}

// TestGetPowerShellConfigInstallDirs ports powershell-config.test.ts (upstream
// 61060ddf8, pi#9490): PowerShell is found outside PATH under ProgramFiles and
// SystemRoot, on any drive, in the order pwsh on PATH, PowerShell 7's install
// directory, powershell on PATH, Windows PowerShell's system directory.
func TestGetPowerShellConfigInstallDirs(t *testing.T) {
	const pwsh7 = `D:\Applications\PowerShell\7\pwsh.exe`
	const windowsPowerShell = `E:\WinNT\System32\WindowsPowerShell\v1.0\powershell.exe`
	env := map[string]string{"ProgramFiles": `D:\Applications`, "SystemRoot": `E:\WinNT`}

	for _, tt := range []struct {
		name   string
		exists func(string) bool
		onPath map[string]string
		want   string
	}{
		{
			name:   "prefers PowerShell 7 on PATH over known installation locations",
			onPath: map[string]string{"pwsh.exe": `E:\Tools\pwsh.exe`, "powershell.exe": `E:\Tools\pwsh.exe`},
			want:   `E:\Tools\pwsh.exe`,
		},
		{
			name:   "finds PowerShell 7 under ProgramFiles before Windows PowerShell on PATH",
			exists: existsOnly(pwsh7, windowsPowerShell),
			onPath: map[string]string{"powershell.exe": windowsPowerShell},
			want:   pwsh7,
		},
		{
			name:   "prefers Windows PowerShell on PATH over its system installation",
			exists: existsOnly(`E:\Tools\powershell.exe`, windowsPowerShell),
			onPath: map[string]string{"powershell.exe": `E:\Tools\powershell.exe`},
			want:   `E:\Tools\powershell.exe`,
		},
		{
			name:   "finds Windows PowerShell under SystemRoot when PATH lookup is unavailable",
			exists: existsOnly(windowsPowerShell),
			want:   windowsPowerShell,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			shell, args, stdin, err := unpackShellConfig(fakeShellHost(true, env, tt.exists, tt.onPath).powerShellConfig())
			if err != nil {
				t.Fatal(err)
			}
			if shell != tt.want || stdin || !reflect.DeepEqual(args, powershellArgs) {
				t.Fatalf("got shell=%q args=%v stdin=%v, want %q %v", shell, args, stdin, tt.want, powershellArgs)
			}
		})
	}

	t.Run("reports an error when no PowerShell installation exists", func(t *testing.T) {
		_, _, _, err := unpackShellConfig(fakeShellHost(true, env, existsOnly(), nil).powerShellConfig())
		if err == nil {
			t.Fatal("want an error, got none")
		}
		want := "No PowerShell executable found. Install PowerShell or add powershell.exe/pwsh.exe to PATH."
		if got := err.Error(); got != want {
			t.Fatalf("error\n got: %q\nwant: %q", got, want)
		}
	})
}

func TestLocalShellHostUsesShellPathExists(t *testing.T) {
	got := reflect.ValueOf(localShellHost.exists).Pointer()
	if want := reflect.ValueOf(shellPathExists).Pointer(); got != want {
		t.Fatal("localShellHost.exists is not shellPathExists")
	}
}

// windowsEnvBashConfig is pi's ShellConfig for a bash build for Windows
// (shell.ts getBashShellConfig, upstream 4b9d057f0), its runner spelled out
// byte for byte as pi's WINDOWS_ENV_COMMAND_RUNNER renders.
func windowsEnvBashConfig(shell string) ShellConfig {
	return ShellConfig{
		Shell:            shell,
		Args:             []string{"-c", `: "${PI_BASH_COMMAND?pi: the command was not passed in PI_BASH_COMMAND}"; eval -- "unset PI_BASH_COMMAND; $PI_BASH_COMMAND"`},
		CommandTransport: CommandTransportEnv,
	}
}

// TestShellConfigShape pins pi's ShellConfig values: commandTransport is
// "stdin" for the legacy WSL launcher, "env" for a bash build for Windows,
// and absent everywhere else.
func TestShellConfigShape(t *testing.T) {
	h := fakeShellHost(true, nil, nil, map[string]string{"pwsh.exe": `C:\pwsh.exe`})
	for _, tt := range []struct {
		got  func() (ShellConfig, error)
		want ShellConfig
	}{
		{func() (ShellConfig, error) { return h.shellConfig(`C:\Windows\System32\bash.exe`) },
			ShellConfig{Shell: `C:\Windows\System32\bash.exe`, Args: []string{"-s"}, CommandTransport: CommandTransportStdin}},
		{func() (ShellConfig, error) { return h.shellConfig(`D:\Git\bin\bash.exe`) },
			windowsEnvBashConfig(`D:\Git\bin\bash.exe`)},
		{func() (ShellConfig, error) { return h.shellConfig(`D:\Git\usr\bin\dash.exe`) },
			ShellConfig{Shell: `D:\Git\usr\bin\dash.exe`, Args: []string{"-c"}}},
		{h.powerShellConfig, ShellConfig{Shell: `C:\pwsh.exe`, Args: powershellArgs}},
		{func() (ShellConfig, error) { return fakeShellHost(false, nil, existsOnly(), nil).shellConfig("") },
			ShellConfig{Shell: "sh", Args: []string{"-c"}}},
	} {
		got, err := tt.got()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("got %#v, want %#v", got, tt.want)
		}
	}
	if CommandTransportArgv != "argv" || CommandTransportStdin != "stdin" || CommandTransportEnv != "env" {
		t.Fatalf("CommandTransport values %q/%q/%q, want pi's argv/stdin/env", CommandTransportArgv, CommandTransportStdin, CommandTransportEnv)
	}
	if ShellCommandEnvVar != "PI_BASH_COMMAND" {
		t.Fatalf("ShellCommandEnvVar = %q, want pi's SHELL_COMMAND_ENV_VAR PI_BASH_COMMAND", ShellCommandEnvVar)
	}
}

// unpackShellConfig spreads a resolved ShellConfig into the fields the tests
// compare.
func unpackShellConfig(c ShellConfig, err error) (shell string, args []string, stdin bool, _ error) {
	return c.Shell, c.Args, c.CommandTransport == CommandTransportStdin, err
}
