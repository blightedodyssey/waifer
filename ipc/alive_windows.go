//go:build windows

package ipc

import "golang.org/x/sys/windows"

// processAlive reports whether pid is running. Signal(0) is unsupported on
// Windows (it always errors), which made every launch treat the running
// instance as dead and delete its socket; wait on the handle instead.
func processAlive(pid int) bool {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	event, err := windows.WaitForSingleObject(h, 0)
	return err == nil && event == uint32(windows.WAIT_TIMEOUT)
}
