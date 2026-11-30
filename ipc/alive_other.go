//go:build !windows

package ipc

import (
	"os"
	"syscall"
)

// processAlive reports whether pid is running (signal 0 probes without
// delivering a signal).
func processAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	return err == nil && proc.Signal(syscall.Signal(0)) == nil
}
