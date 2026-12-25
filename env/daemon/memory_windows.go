package daemon

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// reserveMemory is size (above 0) zeroed bytes from the system, outside Go's
// heap, or an error where the system refuses them. freeMemory returns them.
func reserveMemory(size int) ([]byte, error) {
	address, err := windows.VirtualAlloc(0, uintptr(size), windows.MEM_RESERVE|windows.MEM_COMMIT, windows.PAGE_READWRITE)
	if err != nil {
		return nil, err
	}
	// The memory is not Go's, so the address stays valid as a pointer; go vet
	// cannot tell from a plain conversion.
	return unsafe.Slice(*(**byte)(unsafe.Pointer(&address)), size), nil
}

func freeMemory(b []byte) {
	windows.VirtualFree(uintptr(unsafe.Pointer(&b[0])), 0, windows.MEM_RELEASE)
}
