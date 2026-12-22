//go:build unix

package manifest

import "syscall"

func makeFIFO(path string) error {
	return syscall.Mkfifo(path, 0o644)
}
