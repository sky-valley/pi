package env

import (
	"os/exec"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

// Upstream a187d38f5f (pi #13537): the daemon, ssh and ssh-keygen start
// without a console window, as Node's `windowsHide: true` starts them.
func TestHideConsoleWindowSetsHideWindowAndCreateNoWindow(t *testing.T) {
	cmd := exec.Command("ssh")
	hideConsoleWindow(cmd)
	if attr := cmd.SysProcAttr; attr == nil || !attr.HideWindow || attr.CreationFlags&windows.CREATE_NO_WINDOW == 0 {
		t.Fatalf("SysProcAttr %+v, want HideWindow and CREATE_NO_WINDOW", attr)
	}
	// Attributes already set are kept.
	cmd = exec.Command("ssh")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
	hideConsoleWindow(cmd)
	if want := uint32(windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW); cmd.SysProcAttr.CreationFlags != want || !cmd.SysProcAttr.HideWindow {
		t.Fatalf("SysProcAttr %+v, want CREATE_NEW_PROCESS_GROUP kept", cmd.SysProcAttr)
	}
}
