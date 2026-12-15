package daemon

import (
	"slices"
	"strings"
)

// childrenKeptInPackage are the packaged apps keepsChildrenInPackage starts
// so that their children stay in the job, by the file name of their App
// Execution Alias. Windows starts a packaged app's children outside its
// package, and so outside every job, unless the app is started with
// DISABLE_PROCESS_TREE (spawnProcess on Windows); its children then run in
// its package. An app belongs here when it is a command-line program that
// starts others and its manifest disables both FileSystemWriteVirtualization
// and RegistryWriteVirtualization, so that its children's writes to
// %APPDATA% and the registry are not redirected into the package. Not here,
// for that reason: the Store's Python (file system virtualization on; its
// alias names are also those of App Installer's stub that offers to install
// it) and Windows Terminal.
var childrenKeptInPackage = []string{
	// PowerShell and PowerShell Preview (Microsoft.PowerShell,
	// Microsoft.PowerShellPreview).
	"pwsh.exe",
	"pwsh-preview.exe",
	// WinGet, which runs installers (App Installer,
	// Microsoft.DesktopAppInstaller).
	"winget.exe",
}

// keepsChildrenInPackage is whether program is the App Execution Alias
// (under a WindowsApps directory) of an app in childrenKeptInPackage. A pure
// function of the path, so it is tested everywhere.
func keepsChildrenInPackage(program string) bool {
	segments := strings.Split(strings.ToLower(strings.ReplaceAll(program, "/", `\`)), `\`)
	name, directories := segments[len(segments)-1], segments[:len(segments)-1]
	return slices.Contains(childrenKeptInPackage, name) && slices.Contains(directories, "windowsapps")
}
