//go:build darwin || linux

package daemon

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/sky-valley/pi/env/internal/frame"
)

// Upstream 25e80e2cc: a kept attachment is reachable by ptyWrite before its
// started (or attached) event goes out, as pty's terminals are; input sent
// right after the client learns of the terminal was otherwise dropped.
func TestKeptAttachmentIsRegisteredBeforeItsEventGoesOut(t *testing.T) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0) // macOS has no SOCK_CLOEXEC
	if err != nil {
		t.Fatal(err)
	}
	unix.CloseOnExec(fds[0])
	unix.CloseOnExec(fds[1])
	conn := os.NewFile(uintptr(fds[0]), "attachment")
	holder := os.NewFile(uintptr(fds[1]), "holder")
	defer holder.Close()

	out, terms := newOutput(), newTerminals()
	// Holding the output's lock stalls follow the moment it sends its event:
	// the attachment must already be registered by then.
	out.mu.Lock()
	unlock := sync.OnceFunc(out.mu.Unlock)
	defer unlock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = follow(7, conn, object{"op": "attach"}, "k1", out, newControl(), terms)
	}()

	hr, hw := bufio.NewReader(holder), bufio.NewWriter(holder)
	if _, err := frame.Read(hr); err != nil {
		t.Fatalf("the holder read no attach request: %v", err)
	}
	if err := writeFrame(hw, frame.Frame{Kind: frame.Event, JSON: marshal(object{"kind": "attached", "pid": 42})}); err != nil {
		t.Fatal(err)
	}
	registered := false
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if _, fail := terms.find(object{"target": json.Number("7")}); fail == nil {
			registered = true
			break
		}
	}
	unlock()
	holder.Close()
	<-done
	if !registered {
		t.Fatal("the attachment was not reachable by ptyWrite while its started event was being sent")
	}
	if len(out.control) == 0 {
		t.Fatal("no started event")
	}
	event := parseRequestJSON(out.control[0].JSON)
	if kind, _ := asString(get(event, "kind")); kind != "started" || get(event, "kept") != "k1" {
		t.Fatalf("first control frame %s, want the started event", out.control[0].JSON)
	}
}
