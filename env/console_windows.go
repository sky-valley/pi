package env

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// hideConsoleWindow starts cmd without a console window, as Node's
// `windowsHide: true` does (libuv: SW_HIDE and, every stdio a pipe,
// CREATE_NO_WINDOW). Without it a console program started by a process
// without a console, such as Pi's detached worker, gets a console of its
// own, which Windows shows as a new window. Attributes already set are kept.
func hideConsoleWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_NO_WINDOW
}
