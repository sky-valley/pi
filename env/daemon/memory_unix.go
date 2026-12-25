//go:build unix

package daemon

import "golang.org/x/sys/unix"

// reserveMemory is size (above 0) zeroed bytes from the system, outside Go's
// heap, or an error where the system refuses them. freeMemory returns them.
func reserveMemory(size int) ([]byte, error) {
	return unix.Mmap(-1, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_ANON|unix.MAP_PRIVATE)
}

func freeMemory(b []byte) { unix.Munmap(b) }
