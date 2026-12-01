package coding

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// Ports of windows-shell-config.test.ts "Windows bash command transport" and
// env-node.test.ts "passes Windows bash commands in an environment variable"
// (upstream 4b9d057f0, pi #12340): the Cygwin runtime of bash builds for
// Windows silently cuts quoted argv arguments after about 8 KB and splits
// unquoted ones at newlines, so those shells take the command in
// PI_BASH_COMMAND.

func TestWindowsBashCommandTransport(t *testing.T) {
	h := fakeShellHost(true, nil, nil, nil)
	for _, tt := range []struct {
		shell     string
		transport CommandTransport
	}{
		{`C:\Program Files\Git\bin\bash.exe`, CommandTransportEnv},
		{`C:\msys64\usr\bin\bash`, CommandTransportEnv},
		{`C:\Users\me\AppData\Local\Microsoft\WindowsApps\bash.exe`, ""},
		{`C:\Users\me\AppData\Local\Microsoft\WindowsApps\CanonicalGroupLimited.Ubuntu_79rhkp1fndgsc\bash.exe`, ""},
		{`C:\Program Files\Git\usr\bin\dash.exe`, ""},
		{`C:\Program Files\PowerShell\7\pwsh.exe`, ""},
	} {
		got, err := h.shellConfig(tt.shell)
		if err != nil {
			t.Fatalf("%q: %v", tt.shell, err)
		}
		if got.CommandTransport != tt.transport {
			t.Errorf("%q: transport %q, want %q", tt.shell, got.CommandTransport, tt.transport)
		}
	}
}

// Characterization: off Windows a bash keeps argv.
func TestBashCommandTransportArgvOffWindows(t *testing.T) {
	got, err := fakeShellHost(false, nil, nil, nil).shellConfig("/usr/bin/bash")
	if want := (ShellConfig{Shell: "/usr/bin/bash", Args: []string{"-c"}}); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("shellConfig = %+v, %v; want %+v", got, err, want)
	}
}

// hostBash is pi's hostBash: Git Bash on a Windows host, /bin/bash elsewhere.
func hostBash(t *testing.T) string {
	t.Helper()
	shell := "/bin/bash"
	if runtime.GOOS == "windows" {
		shell = os.Getenv("ProgramFiles") + `\Git\bin\bash.exe`
	}
	if _, err := os.Stat(shell); err != nil {
		t.Skipf("no %s", shell)
	}
	return shell
}

// runWindowsBashCommand is pi's runCommand: the host bash resolved as on
// Windows, run through the bash tool's real executor.
func runWindowsBashCommand(t *testing.T, command string, config *ShellConfig) (int, string) {
	t.Helper()
	shellConfig := fakeShellHost(true, nil, nil, nil).bashShellConfig(hostBash(t))
	if config != nil {
		shellConfig = *config
	}
	var out strings.Builder
	ops := localShellOperations("bash", func() (ShellConfig, error) { return shellConfig, nil })
	code, err := ops.Exec(context.Background(), command, os.TempDir(), BashExecOptions{OnData: func(p []byte) { out.Write(p) }})
	if err != nil {
		t.Fatal(err)
	}
	return *code, out.String()
}

func TestWindowsBashEnvTransportRuns(t *testing.T) {
	t.Run("runs commands longer than the argv truncation limit in full", func(t *testing.T) {
		command := "printf 'START\\n'; # " + strings.Repeat("a ", 10_000) + "\nprintf 'DONE\\n'"
		if code, out := runWindowsBashCommand(t, command, nil); code != 0 || out != "START\nDONE\n" {
			t.Fatalf("exit %d, output %q", code, out)
		}
	})

	t.Run("runs newline-separated commands without spaces in full", func(t *testing.T) {
		// Split at the newline, `bash -c true` would run with $0 set to
		// `false` and exit 0.
		if code, out := runWindowsBashCommand(t, "true\nfalse", nil); code != 1 || out != "" {
			t.Fatalf("exit %d, output %q", code, out)
		}
	})

	t.Run("runs commands that start with a dash as commands", func(t *testing.T) {
		code, out := runWindowsBashCommand(t, "--", nil)
		if code != 127 || !strings.Contains(out, "--: command not found") {
			t.Fatalf("exit %d, output %q", code, out)
		}
	})

	t.Run("keeps argv command semantics for status, stdin and exit", func(t *testing.T) {
		command := "printf 'status=%s\\n' \"$?\"; [ -c /dev/stdin ] && echo stdin=device\nexit 7"
		if code, out := runWindowsBashCommand(t, command, nil); code != 7 || out != "status=0\nstdin=device\n" {
			t.Fatalf("exit %d, output %q", code, out)
		}
	})

	t.Run("hides the command variable from the command and its children", func(t *testing.T) {
		command := `printf '%s\n' "${PI_BASH_COMMAND-unset}"; env | grep -c PI_BASH_COMMAND`
		if code, out := runWindowsBashCommand(t, command, nil); code != 1 || out != "unset\n0\n" {
			t.Fatalf("exit %d, output %q", code, out)
		}
	})

	t.Run("fails when a caller appends the command to args instead", func(t *testing.T) {
		config := fakeShellHost(true, nil, nil, nil).bashShellConfig(hostBash(t))
		config.CommandTransport = CommandTransportArgv
		if code, out := runWindowsBashCommand(t, "echo appended", &config); code == 0 {
			t.Fatalf("exit 0, output %q", out)
		}
	})
}

// TestLocalEnvWindowsBashEnvTransport ports the durable env-node.test.ts half:
// the ExecutionEnv's Exec sets the variable too, also without an inherited
// environment. Off Windows a bash.exe wrapper stands in for Git Bash; it
// reports the script it was given, which must be pi's runner, not the
// command.
func TestLocalEnvWindowsBashEnvTransport(t *testing.T) {
	root := t.TempDir()
	shellPath := os.Getenv("ProgramFiles") + `\Git\bin\bash.exe`
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(shellPath); err != nil {
			t.Skipf("no %s", shellPath)
		}
	} else {
		if _, err := os.Stat("/bin/bash"); err != nil {
			t.Skip("no /bin/bash")
		}
		shellPath = filepath.Join(root, "bash.exe")
		wrapper := "#!/bin/sh\nprintf 'args:%s\\n' \"$2\" >&2\nexec /bin/bash \"$@\"\n"
		if err := os.WriteFile(shellPath, []byte(wrapper), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PI_TEST_INHERITED", "inherited")
	shellConfig := fakeShellHost(true, nil, nil, nil).bashShellConfig(shellPath)

	command := "printf 'START\\n'; # " + strings.Repeat("a ", 10_000) +
		"\ntrue\nprintf '%s\\n' \"${PI_BASH_COMMAND-unset}\" \"${PI_TEST_INHERITED-unset}\" DONE"
	inherit := false
	result, err := NewLocalEnv(root).execWith(context.Background(), shellConfig, command, &ShellExecOptions{InheritEnv: &inherit})
	if err != nil {
		t.Fatal(err)
	}
	if result.Stdout != "START\nunset\nunset\nDONE\n" || result.ExitCode != 0 {
		t.Errorf("exit %d, stdout %q", result.ExitCode, result.Stdout)
	}
	if runtime.GOOS != "windows" {
		want := "args:" + windowsEnvBashConfig(shellPath).Args[1] + "\n"
		if got := result.Stderr; got != want {
			if len(got) > 80 {
				got = got[:80] + "..."
			}
			t.Errorf("the shell got script %q, want pi's runner %q", got, want)
		}
	}
}
