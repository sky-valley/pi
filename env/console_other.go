//go:build !windows

package env

import "os/exec"

// hideConsoleWindow is a no-op where commands get no console window.
func hideConsoleWindow(*exec.Cmd) {}
