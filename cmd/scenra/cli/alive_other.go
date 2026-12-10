//go:build !windows

package cli

import (
	"errors"
	"syscall"
)

// alive says the process pid runs, one of another user's included.
func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
