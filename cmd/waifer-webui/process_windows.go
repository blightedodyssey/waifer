package main

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
	"unsafe"

	"aether/internal/repackager"

	"golang.org/x/sys/windows"
)

func startLocalProcess(app repackager.App) (windows.Handle, error) {
	if app.Command == "" {
		return 0, nil
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	if err := spawnInJob(job, app); err != nil {
		windows.CloseHandle(job)
		return 0, fmt.Errorf("start %s: %w", app.Command, err)
	}
	waitForLoopback(app.URL)
	return job, nil
}

func spawnInJob(job windows.Handle, app repackager.App) error {
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return err
	}
	program, err := windows.UTF16PtrFromString(app.Command)
	if err != nil {
		return err
	}
	args := append([]string{app.Command}, app.Args...)
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(args))
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(app.WorkDir)
	if err != nil {
		return err
	}
	var startup windows.StartupInfo
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation
	if err = windows.CreateProcess(program, line, nil, nil, false,
		windows.CREATE_NO_WINDOW|windows.CREATE_SUSPENDED, nil, dir, &startup, &process); err != nil {
		return err
	}
	defer windows.CloseHandle(process.Thread)
	defer windows.CloseHandle(process.Process)
	if err = windows.AssignProcessToJobObject(job, process.Process); err == nil {
		_, err = windows.ResumeThread(process.Thread)
	}
	if err != nil {
		windows.TerminateProcess(process.Process, 1)
	}
	return err
}

func waitForLoopback(rawURL string) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return
	}
	host := u.Hostname()
	if !strings.EqualFold(host, "localhost") && !net.ParseIP(host).IsLoopback() {
		return
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	address := net.JoinHostPort(host, port)
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		conn, err := net.DialTimeout("tcp", address, 150*time.Millisecond)
		if err == nil {
			conn.Close()
			return
		}
		time.Sleep(75 * time.Millisecond)
	}
}
