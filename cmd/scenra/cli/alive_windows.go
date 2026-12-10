package cli

import "os"

// alive says the process pid runs, as Windows opens no process that has gone.
func alive(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	p.Release()
	return true
}
