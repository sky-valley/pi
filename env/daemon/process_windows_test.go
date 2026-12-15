package daemon

import (
	"os"
	"strconv"
	"time"
)

// runProcessProgram runs the test binary as a program: only as the
// grandchild of exec_windows_test.go, which writes its pid to the file
// grandchildPidFile names, then sleeps for a minute. (The tests of
// process_unix_test.go are Unix only.) A script interpreter would be slower
// to start: Windows PowerShell took over 20 s on upstream's ARM runner.
func runProcessProgram(args []string) int {
	if len(args) == 0 || args[0] != "grandchild" {
		return 2
	}
	path := os.Getenv(grandchildPidFile)
	if path == "" {
		return 2
	}
	// Renamed into place, so a reader never sees it half written.
	draft := path + ".tmp"
	if os.WriteFile(draft, []byte(strconv.Itoa(os.Getpid())), 0o644) != nil || os.Rename(draft, path) != nil {
		return 1
	}
	time.Sleep(time.Minute)
	return 0
}
