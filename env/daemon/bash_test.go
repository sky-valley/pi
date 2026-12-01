package daemon

import (
	"reflect"
	"testing"
)

// Upstream's passes_commands_to_windows_bash_in_an_environment_variable
// (73076d885). #12704: the Cygwin runtime of Windows bash cuts quoted
// arguments after about 8 KB.
func TestPassesCommandsToWindowsBashInAnEnvironmentVariable(t *testing.T) {
	for _, path := range []string{
		`C:\Program Files\Git\bin\bash.exe`,
		`C:/msys64/usr/bin/BASH.EXE`,
		`D:\cygwin64\bin\bash`,
	} {
		if got := bashConfig(path).transport; got != transportEnv {
			t.Errorf("%s: transport %d, want env", path, got)
		}
	}
	for _, path := range []string{
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\bash.exe`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\CanonicalGroupLimited.Ubuntu_79rhkp1fndgsc\bash.exe`,
		`C:\Program Files\Git\usr\bin\dash.exe`,
	} {
		if got := bashConfig(path).transport; got != transportArgv {
			t.Errorf("%s: transport %d, want argv", path, got)
		}
	}
	if got := bashConfig(`C:\Windows\System32\bash.exe`).transport; got != transportStdin {
		t.Errorf("legacy WSL bash: transport %d, want stdin", got)
	}
	want := []string{
		"-c",
		`: "${PI_BASH_COMMAND?pi: the command was not passed in PI_BASH_COMMAND}"; eval -- "unset PI_BASH_COMMAND; $PI_BASH_COMMAND"`,
	}
	if got := bashConfig(`C:\Program Files\Git\bin\bash.exe`).args; !reflect.DeepEqual(got, want) {
		t.Errorf("args %q, want %q", got, want)
	}
}
