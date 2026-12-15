package daemon

import "testing"

// Ported from sys/windows.rs's test (upstream aa250c6a1), which runs on
// Windows only.
func TestKeepsTheChildrenOfListedPackagedAppsInTheirPackage(t *testing.T) {
	for _, program := range []string{
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\pwsh.exe`,
		`C:/Users/me/AppData/Local/Microsoft/WindowsApps/PWSH.EXE`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\Microsoft.PowerShellPreview_8wekyb3d8bbwe\pwsh-preview.exe`,
		`C:\Program Files\WindowsApps\Microsoft.PowerShell_7.7.0.0_x64__8wekyb3d8bbwe\pwsh.exe`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\winget.exe`,
	} {
		if !keepsChildrenInPackage(program) {
			t.Errorf("%s: children not kept in the package", program)
		}
	}
	for _, program := range []string{
		`C:\Program Files\PowerShell\7\pwsh.exe`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\python.exe`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\wt.exe`,
		`C:\tools\winget.exe`,
	} {
		if keepsChildrenInPackage(program) {
			t.Errorf("%s: children kept in the package", program)
		}
	}
}
