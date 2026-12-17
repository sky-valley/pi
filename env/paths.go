// Where Pi's tools keep their files on each platform (docs/paths.md, the one
// statement of the layout): the family folders of each kind (PiFoldersOn,
// which p4 builds its Pis' folders on), and the folders found through pi-env
// below them: its data (enrollment, credentials, the installed binary), its
// state (agent.log, status.json), the Tools folder a deployment over SSH puts
// the binary in, and the Uploads folder of the sessions working on the
// machine. Upstream's daemon computes pi-env's the same way
// (daemon/src/paths.rs, for `pi-env agent`, not ported); both are checked
// against the shared fixture testdata/paths/platform-paths.json.

package env

import "github.com/sky-valley/pi/env/internal/nodepath"

// PiFolders are the family folders of Pi's tools for each kind of file, in
// the platform's own spelling.
type PiFolders struct {
	// Config is what a person writes and may share between machines.
	Config string
	// Data is the machine's own data.
	Data string
	// State is logs and other state worth keeping but not backing up.
	State string
	// Cache is what can be made again.
	Cache string
}

// EnvPaths are pi-env's folders, and the other folders found through it, in
// the platform's own spelling.
type EnvPaths struct {
	// Data holds the enrollment, the credentials, the port forwards and the
	// installed binary.
	Data string
	// State holds the agent's log and the status it reports.
	State string
	// Tools holds the pi-env binaries a deployment over SSH puts there.
	Tools string
	// Uploads holds p4's uploads: the files people attach and the agents
	// make, one folder per session (or workspace) working on the machine,
	// whichever Pi it belongs to.
	Uploads string
}

// PiFoldersOn returns the family folders on platform (Node's names:
// darwin, win32, linux, ...) for the user whose home is home, the
// environment being env: Apple's folders on macOS, which reads no variable,
// and its config in ~/.config/pi; on Windows the config in <home>\.config\pi
// too and the rest in %LOCALAPPDATA%; the XDG base directories elsewhere. A
// variable counts only when it is an absolute path; paths are joined with the
// platform's separator (Node's path.posix or path.win32 join), whatever the
// host's.
func PiFoldersOn(platform string, env map[string]string, home string) PiFolders {
	switch platform {
	case "darwin":
		posix := nodepath.Posix
		library := posix.Join(home, "Library")
		return PiFolders{
			Config: posix.Join(home, ".config", "pi"),
			Data:   posix.Join(library, "Application Support", "Pi"),
			State:  posix.Join(library, "Logs", "Pi"),
			Cache:  posix.Join(library, "Caches", "Pi"),
		}
	case "win32":
		win32 := nodepath.Win32
		local := win32.Join(absoluteOr(win32, env, "LOCALAPPDATA", win32.Join(home, "AppData", "Local")), "Pi")
		return PiFolders{
			Config: win32.Join(home, ".config", "pi"),
			Data:   local,
			State:  win32.Join(local, "Logs"),
			Cache:  win32.Join(local, "Cache"),
		}
	}
	posix := nodepath.Posix
	base := func(variable, fallback string) string {
		return posix.Join(absoluteOr(posix, env, variable, posix.Join(home, fallback)), "pi")
	}
	return PiFolders{
		Config: base("XDG_CONFIG_HOME", ".config"),
		Data:   base("XDG_DATA_HOME", ".local/share"),
		State:  base("XDG_STATE_HOME", ".local/state"),
		Cache:  base("XDG_CACHE_HOME", ".cache"),
	}
}

// EnvPathsOn returns pi-env's folders on platform (PiFoldersOn): Env, Tools
// and Uploads on macOS and Windows, lower case elsewhere. On Linux and Android
// no XDG_* variable counts: pi-env's files are found from every shell,
// service manager and ssh command, whose variables differ, so they are where
// the defaults put them (docs/paths.md).
func EnvPathsOn(platform string, env map[string]string, home string) EnvPaths {
	if platform != "win32" {
		env = nil
	}
	folders := PiFoldersOn(platform, env, home)
	paths := nodepath.Posix
	if platform == "win32" {
		paths = nodepath.Win32
	}
	envName, toolsName, uploadsName := "env", "tools", "uploads"
	if platform == "darwin" || platform == "win32" {
		envName, toolsName, uploadsName = "Env", "Tools", "Uploads"
	}
	return EnvPaths{
		Data:    paths.Join(folders.Data, envName),
		State:   paths.Join(folders.State, envName),
		Tools:   paths.Join(folders.Data, toolsName),
		Uploads: paths.Join(folders.Data, uploadsName),
	}
}

// RemoteToolsDir returns the Tools folder on the remote system remote
// (DetectPlatform), where DeployDaemon puts pi-env-<hash>: from its home
// and, on Windows, the LOCALAPPDATA its probe reported (DataHome).
func RemoteToolsDir(remote RemotePlatform) string {
	platform := remote.Platform
	if platform == "windows" {
		platform = "win32"
	}
	var env map[string]string
	if remote.DataHome != "" {
		env = map[string]string{"LOCALAPPDATA": remote.DataHome}
	}
	return EnvPathsOn(platform, env, remote.Home).Tools
}

// RemoteUploadsDir returns the Uploads folder on the machine whose daemon
// answered info (hello): from its system, its home and, on Windows, the
// LOCALAPPDATA it reported (DataHome).
func RemoteUploadsDir(info RemoteInfo) string {
	platform := "linux"
	switch info.OS {
	case "macos":
		platform = "darwin"
	case "windows":
		platform = "win32"
	}
	var env map[string]string
	if info.DataHome != "" {
		env = map[string]string{"LOCALAPPDATA": info.DataHome}
	}
	return EnvPathsOn(platform, env, info.Home).Uploads
}

// absoluteOr returns env[variable] when it is an absolute path in the paths'
// flavor, else fallback; a relative or empty value is ignored (upstream
// piFoldersOn).
func absoluteOr(paths nodepath.Flavor, env map[string]string, variable, fallback string) string {
	if value, ok := env[variable]; ok && paths.IsAbsolute(value) {
		return value
	}
	return fallback
}
