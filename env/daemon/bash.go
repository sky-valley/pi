package daemon

import (
	"slices"
	"strings"
)

// Windows' choice of how a bash runs a command. resolveShell uses it only on
// Windows; it depends on nothing of the system, so it is tested everywhere.

// isLegacyWSLBash is Node's isLegacyWslBashPath:
// ^[a-z]:\\windows\\(system32|sysnative)\\bash\.exe$, case-insensitive.
func isLegacyWSLBash(path string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(path, "/", `\`))
	if len(normalized) < 2 || normalized[0] < 'a' || normalized[0] > 'z' {
		return false
	}
	rest := normalized[1:]
	return rest == `:\windows\system32\bash.exe` || rest == `:\windows\sysnative\bash.exe`
}

// bashConfig is Node's getBashShellConfig on Windows. Bash builds for Windows
// (Git Bash, MSYS2, Cygwin) parse their command line with the Cygwin runtime,
// which silently cuts quoted arguments after about 8 KB and splits unquoted
// ones at newlines (#12704), so `bash -c <command>` can run only part of a
// command. The command goes in an environment variable instead, which
// arrives whole or not at all. Other shells keep argv.
func bashConfig(program string) shellConfig {
	switch {
	case isLegacyWSLBash(program):
		return shellConfig{program: program, args: []string{"-s"}, transport: transportStdin}
	case isWindowsBash(program):
		return shellConfig{program: program, args: []string{"-c", envCommandRunner}, transport: transportEnv}
	default:
		return shellConfig{program: program, args: []string{"-c"}}
	}
}

// envCommandRunner is Node's WINDOWS_ENV_COMMAND_RUNNER: it drops the
// variable before the command runs, so child processes do not inherit it, and
// fails if it is missing. The unset shares the command's first line, so
// $LINENO and error line numbers match `bash -c`; `--` keeps a command that
// starts with `-` from being read as an option of eval.
const envCommandRunner = `: "${` + shellCommandEnvVar + `?pi: the command was not passed in ` + shellCommandEnvVar +
	`}"; eval -- "unset ` + shellCommandEnvVar + `; $` + shellCommandEnvVar + `"`

// isWindowsBash is Node's isWindowsBashPath: bash.exe or bash, not under a
// WindowsApps directory, whose launchers start WSL, which does not receive
// Windows environment variables.
func isWindowsBash(path string) bool {
	segments := strings.Split(strings.ToLower(strings.ReplaceAll(path, "/", `\`)), `\`)
	name := segments[len(segments)-1]
	return (name == "bash.exe" || name == "bash") && !slices.Contains(segments[:len(segments)-1], "windowsapps")
}
