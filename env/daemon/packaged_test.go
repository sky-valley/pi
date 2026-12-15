package daemon

import "testing"

// The Store's PowerShell, which spawnProcess starts on Windows with its
// children kept in its package (upstream 0799481f2 tests this on Windows
// only, end to end).
func TestIsStorePowerShell(t *testing.T) {
	for _, program := range []string{
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\pwsh.exe`,
		`C:/Users/me/AppData/Local/Microsoft/WindowsApps/PWSH.EXE`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\Microsoft.PowerShellPreview_8wekyb3d8bbwe\pwsh-preview.exe`,
		`C:\Program Files\WindowsApps\Microsoft.PowerShell_7.7.0.0_x64__8wekyb3d8bbwe\pwsh.exe`,
	} {
		if !isStorePowerShell(program) {
			t.Errorf("%s: not the Store's PowerShell", program)
		}
	}
	for _, program := range []string{
		`C:\Program Files\PowerShell\7\pwsh.exe`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\python.exe`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\wt.exe`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\winget.exe`,
		`pwsh.exe`,
	} {
		if isStorePowerShell(program) {
			t.Errorf("%s: the Store's PowerShell", program)
		}
	}
}
