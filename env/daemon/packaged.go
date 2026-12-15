package daemon

import (
	"slices"
	"strings"
)

// isStorePowerShell is whether program is the Store's PowerShell
// (pwsh.exe or pwsh-preview.exe under a WindowsApps directory, its App
// Execution Alias included): a packaged app, whose children Windows starts
// outside its package and so outside every job, unless it is started with
// DISABLE_PROCESS_TREE (spawnProcess on Windows). Only for it: the children
// of other packaged apps would then run in their package, which may redirect
// their writes to %APPDATA% and the registry; PowerShell's manifest disables
// that (FileSystemWriteVirtualization, RegistryWriteVirtualization). A pure
// function of the path, so it is tested everywhere.
func isStorePowerShell(program string) bool {
	segments := strings.Split(strings.ToLower(strings.ReplaceAll(program, "/", `\`)), `\`)
	name, directories := segments[len(segments)-1], segments[:len(segments)-1]
	return (name == "pwsh.exe" || name == "pwsh-preview.exe") && slices.Contains(directories, "windowsapps")
}
