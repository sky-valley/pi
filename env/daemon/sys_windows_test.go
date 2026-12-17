package daemon

import (
	"errors"
	"io"
	"os"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Ported from sys/windows.rs's tests (upstream 0799481f2).

func TestACommandInheritsOnlyItsOwnStandardHandles(t *testing.T) {
	// An inheritable handle of the daemon, as its own connection to the
	// client is: the write end of a pipe.
	inheritable := windows.SecurityAttributes{InheritHandle: 1}
	inheritable.Length = uint32(unsafe.Sizeof(inheritable))
	var readHandle, writeHandle windows.Handle
	if err := windows.CreatePipe(&readHandle, &writeHandle, &inheritable, 0); err != nil {
		t.Fatal(err)
	}
	read := os.NewFile(uintptr(readHandle), "read")
	defer read.Close()
	c := longRunning(t)
	defer c.close()
	windows.CloseHandle(writeHandle)
	// The pipe ends at once, unless the running command holds a copy of its
	// write end.
	type result struct {
		n   int
		err error
	}
	reads := make(chan result, 1)
	go func() {
		n, err := read.Read(make([]byte, 1))
		reads <- result{n, err}
	}()
	var got result
	timedOut := false
	select {
	case got = <-reads:
	case <-time.After(5 * time.Second):
		timedOut = true
	}
	c.group.end()
	_, _ = c.process.wait()
	c.group.close()
	if timedOut {
		t.Fatal("the command holds the daemon's inheritable handle")
	}
	if got.n != 0 || !(errors.Is(got.err, io.EOF) || errors.Is(got.err, windows.ERROR_BROKEN_PIPE)) {
		t.Fatalf("read %d, %v; want the end of the pipe", got.n, got.err)
	}
}

func TestACommandsJobLetsNoChildBreakAway(t *testing.T) {
	// Checked on the job's flags: Git Bash, the reason for them (jobLimits),
	// need not be where tests run.
	c := longRunning(t)
	defer c.close()
	var information windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	queried := windows.QueryInformationJobObject(c.group.job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&information)), uint32(unsafe.Sizeof(information)), nil)
	c.group.end()
	_, _ = c.process.wait()
	c.group.close()
	if queried != nil {
		t.Fatal(queried)
	}
	flags := information.BasicLimitInformation.LimitFlags
	// With it, Git Bash would start every child out of the job.
	if flags&windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK != 0 {
		t.Error("the job allows breakaway")
	}
	// With it, every child would leave the job.
	if flags&windows.JOB_OBJECT_LIMIT_SILENT_BREAKAWAY_OK != 0 {
		t.Error("the job lets children break away silently")
	}
}

// Upstream 4414d73c2 (sys/windows.rs, the_pipes_admit_only_the_user): the
// daemon's end of a command's pipe has a protected access list with one
// entry, full access for this process's user. Both sides are rendered the
// same way, as SDDL names some users by an alias.
func TestACommandsPipesAdmitOnlyTheUser(t *testing.T) {
	ours, theirs, err := childPipe(true)
	if err != nil {
		t.Fatal(err)
	}
	defer ours.Close()
	defer theirs.Close()
	got, err := windows.GetSecurityInfo(windows.Handle(ours.Fd()), windows.SE_KERNEL_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	want, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != want.String() {
		t.Fatalf("access list %s, want %s", got, want)
	}
}
