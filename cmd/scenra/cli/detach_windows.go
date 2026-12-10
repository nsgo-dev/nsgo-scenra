package cli

import (
	"os/exec"
	"syscall"
)

// detachedProcess is Windows's DETACHED_PROCESS, which the syscall package does not name.
const detachedProcess = 0x00000008

// detach starts cmd without the console and in a process group of its own, so the console closing or Ctrl+C does not end it.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess | syscall.CREATE_NEW_PROCESS_GROUP}
}
