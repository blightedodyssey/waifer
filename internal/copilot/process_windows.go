package copilot

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// PROC_THREAD_ATTRIBUTE_JOB_LIST atomically puts the process in its job as
// CreateProcess starts it, including when Waifer exits during startup.
const jobListAttribute = 0x0002000D

func supportedRuntime() bool { return runtime.GOARCH == "amd64" }

func launchChild(executable string, args []string, token string) (childProcess, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return childProcess{}, err
	}
	process, output, err := startInJob(job, executable, args, token)
	if err != nil {
		windows.CloseHandle(job)
		return childProcess{}, err
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer windows.CloseHandle(process)
		_, _ = windows.WaitForSingleObject(process, windows.INFINITE)
	}()
	var stopOnce sync.Once
	return childProcess{output: output, done: done, stop: func() {
		stopOnce.Do(func() { _ = windows.CloseHandle(job) })
	}}, nil
}

func startInJob(job windows.Handle, executable string, args []string, token string) (windows.Handle, *os.File, error) {
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return 0, nil, err
	}
	read, write, err := os.Pipe()
	if err != nil {
		return 0, nil, err
	}
	defer write.Close()
	process, err := createChild(job, windows.Handle(write.Fd()), executable, args, token)
	if err != nil {
		read.Close()
		return 0, nil, err
	}
	return process, read, nil
}

func createChild(job, log windows.Handle, executable string, args []string, token string) (windows.Handle, error) {
	currentProcess := windows.CurrentProcess()
	var childLog windows.Handle
	if err := windows.DuplicateHandle(currentProcess, log, currentProcess, &childLog, 0, true, windows.DUPLICATE_SAME_ACCESS); err != nil {
		return 0, err
	}
	defer windows.CloseHandle(childLog)
	security := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), InheritHandle: 1}
	input, err := windows.CreateFile(windows.StringToUTF16Ptr("NUL"), windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, &security, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(input)

	attributes, err := windows.NewProcThreadAttributeList(2)
	if err != nil {
		return 0, err
	}
	defer attributes.Delete()
	inherit := [...]windows.Handle{input, childLog}
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST, unsafe.Pointer(&inherit[0]), unsafe.Sizeof(inherit)); err != nil {
		return 0, err
	}
	if err := attributes.Update(jobListAttribute, unsafe.Pointer(&job), unsafe.Sizeof(job)); err != nil {
		return 0, err
	}
	startup := windows.StartupInfoEx{
		StartupInfo: windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfoEx{})),
			Flags: windows.STARTF_USESTDHANDLES, StdInput: input, StdOutput: childLog, StdErr: childLog},
		ProcThreadAttributeList: attributes.List(),
	}
	command, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{executable}, args...)))
	if err != nil {
		return 0, fmt.Errorf("encode runtime arguments: %w", err)
	}
	environment := childEnvironment(token)
	var process windows.ProcessInformation
	flags := uint32(windows.CREATE_NO_WINDOW | windows.CREATE_UNICODE_ENVIRONMENT | windows.EXTENDED_STARTUPINFO_PRESENT)
	err = windows.CreateProcess(windows.StringToUTF16Ptr(executable), command, nil, nil, true,
		flags, &environment[0], windows.StringToUTF16Ptr(filepath.Dir(executable)), &startup.StartupInfo, &process)
	runtime.KeepAlive(inherit)
	runtime.KeepAlive(job)
	if err != nil {
		return 0, err
	}
	windows.CloseHandle(process.Thread)
	return process.Process, nil
}

func childEnvironment(token string) []uint16 {
	// Keep the child independent of user Llama configuration, API keys, proxy
	// settings, PATH, and other variables that could expose tools or credentials.
	env := []string{"LLAMA_API_KEY=" + token}
	for _, name := range []string{"SystemRoot", "WINDIR", "TEMP", "TMP"} {
		if value, found := os.LookupEnv(name); found {
			env = append(env, name+"="+value)
		}
	}
	sort.Slice(env, func(i, j int) bool { return strings.ToUpper(env[i]) < strings.ToUpper(env[j]) })
	return utf16.Encode([]rune(strings.Join(env, "\x00") + "\x00\x00"))
}
