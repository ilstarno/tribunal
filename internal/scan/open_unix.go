//go:build linux || darwin

package scan

import (
	"os"
	"syscall"
)

func openSafe(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
}
