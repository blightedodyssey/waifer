package winsys

// dwm_windows.go applies DWM (Desktop Window Manager) title-bar and border
// color attributes to running top-level windows.  It is a best-effort Windows
// 11 QoL enhancement that works without Windhawk or third-party themers.

import (
	"fmt"
	"strings"
	"sync"

	"aether/internal/color"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dwmapi                    = windows.NewLazySystemDLL("dwmapi.dll")
	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	user32IsWindowVisible     = user32.NewProc("IsWindowVisible")
	user32EnumWindows         = user32.NewProc("EnumWindows")
	user32GetClassNameW       = user32.NewProc("GetClassNameW")
	user32GetWindowLongPtrW   = user32.NewProc("GetWindowLongPtrW")
)

// DWM window attribute constants (undocumented, stable since Win10 1809).
const (
	dwmwaUseImmersiveDarkMode = 20
	dwmwaCaptionColor         = 35
	dwmwaTextColor            = 36
	dwmwaBorderColor          = 34
)

// ApplyDWMTitlebarAttributes enumerates visible top-level windows and applies
// the Aether accent as caption / border colors.  hwndFilter, if non-nil, only
// touches windows whose class name contains one of the strings (e.g. "Chrome",
// "CabinetWClass").  An empty filter applies to all windows.
func ApplyDWMTitlebarAttributes(accent string, hwndFilter []string) error {
	return applyDWMTitlebarColors(accent, false, hwndFilter)
}

type captionTheme struct {
	background, foreground uint32
	border                 uint32
	dark                   uint32
	filter                 []string
	// processes, when set, limits painting to windows owned by one of these
	// image names (e.g. "claude.exe"); Electron and WebView2 windows share
	// class names with every other Chromium app, so classes alone can't tell
	// them apart.
	processes []string
	// global paints every captioned app window except Waifer's own and
	// shell surfaces (see skipGlobalWindow).
	global  bool
	selfPID uint32
	matched int
}

var (
	captionMu          sync.Mutex
	activeCaption      captionTheme
	enumCaptionWindows = syscall.NewCallback(updateWindowCaption)
)

func applyDWMTitlebarColors(accent string, lightMode bool, hwndFilter []string) error {
	_, err := paintWindowCaptions(accent, accent, lightMode, hwndFilter, nil)
	return err
}

// applyDWMToProcesses paints the caption (and its text) with caption and the
// window border with border on every visible top-level window owned by one
// of exeNames. It returns how many windows were painted, so callers can tell
// a closed app from a running one.
func applyDWMToProcesses(caption, border string, lightMode bool, exeNames []string) (int, error) {
	return paintWindowCaptions(caption, border, lightMode, nil, exeNames)
}

// ApplyGlobalWindowChrome paints caption, caption text and border of every
// visible captioned top-level window with the palette. Waifer's own window
// (custom chrome) and shell surfaces are skipped. It returns how many windows
// were painted.
func ApplyGlobalWindowChrome(vars map[string]string, lightMode bool) (int, error) {
	return paintCaptions(vars["background"], vars["accent"], lightMode, nil, nil, true)
}

func paintWindowCaptions(caption, border string, lightMode bool, classes, exeNames []string) (int, error) {
	return paintCaptions(caption, border, lightMode, classes, exeNames, false)
}

func paintCaptions(caption, border string, lightMode bool, classes, exeNames []string, global bool) (int, error) {
	captionColor, err := abgrColor(caption)
	if err != nil {
		return 0, fmt.Errorf("invalid caption color for DWM: %w", err)
	}
	borderColor, err := abgrColor(border)
	if err != nil {
		return 0, fmt.Errorf("invalid border color for DWM: %w", err)
	}
	ink := "#ffffff"
	if lightMode {
		ink = "#000000"
	}
	textColor, _ := abgrColor(color.AccessibleText(ink, caption, 4.5))
	captionMu.Lock()
	defer captionMu.Unlock()
	activeCaption = captionTheme{
		background: captionColor & 0xffffff, foreground: textColor & 0xffffff,
		border: borderColor & 0xffffff, filter: classes, processes: exeNames,
		global: global, selfPID: windows.GetCurrentProcessId(),
	}
	if !lightMode {
		activeCaption.dark = 1
	}
	user32EnumWindows.Call(enumCaptionWindows, 0)
	matched := activeCaption.matched
	activeCaption = captionTheme{}
	return matched, nil
}

func updateWindowCaption(hwnd windows.HWND, _ uintptr) uintptr {
	if !isWindowVisible(hwnd) {
		return 1
	}
	if len(activeCaption.filter) > 0 {
		class := windowClassName(hwnd)
		match := false
		for _, name := range activeCaption.filter {
			if strings.Contains(strings.ToLower(class), strings.ToLower(name)) {
				match = true
				break
			}
		}
		if !match {
			return 1
		}
	}
	if len(activeCaption.processes) > 0 && !windowOwnedBy(hwnd, activeCaption.processes) {
		return 1
	}
	if activeCaption.global && skipGlobalWindow(hwnd, activeCaption.selfPID) {
		return 1
	}
	activeCaption.matched++

	setDwmUint32(hwnd, dwmwaCaptionColor, activeCaption.background)
	setDwmUint32(hwnd, dwmwaBorderColor, activeCaption.border)
	setDwmUint32(hwnd, dwmwaTextColor, activeCaption.foreground)
	setDwmUint32(hwnd, dwmwaUseImmersiveDarkMode, activeCaption.dark)

	procSendNotifyMessageW.Call(uintptr(hwnd), 0x0085, 0, 0) // WM_NCPAINT contains no pointer
	return 1
}

// shellWindowClasses draw their own chrome or no caption at all.
var shellWindowClasses = map[string]bool{
	"Shell_TrayWnd": true, "Shell_SecondaryTrayWnd": true, "Progman": true,
	"WorkerW": true, "Windows.UI.Core.CoreWindow": true,
}

// skipGlobalWindow filters the global pass down to ordinary captioned app
// windows: not Waifer itself, not tool windows, not the shell.
func skipGlobalWindow(hwnd windows.HWND, selfPID uint32) bool {
	const (
		gwlStyle       = ^uintptr(15) // -16
		gwlExStyle     = ^uintptr(19) // -20
		wsCaption      = 0x00C00000
		wsExToolWindow = 0x00000080
	)
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil || pid == selfPID {
		return true
	}
	style, _, _ := user32GetWindowLongPtrW.Call(uintptr(hwnd), gwlStyle)
	exStyle, _, _ := user32GetWindowLongPtrW.Call(uintptr(hwnd), gwlExStyle)
	if style&wsCaption != wsCaption || exStyle&wsExToolWindow != 0 {
		return true
	}
	return shellWindowClasses[windowClassName(hwnd)]
}

func setDwmUint32(hwnd windows.HWND, attr uint32, value uint32) {
	procDwmSetWindowAttribute.Call(
		uintptr(hwnd),
		uintptr(attr),
		uintptr(unsafe.Pointer(&value)),
		uintptr(4),
	)
}

func isWindowVisible(hwnd windows.HWND) bool {
	ret, _, _ := user32IsWindowVisible.Call(uintptr(hwnd))
	return ret != 0
}

func windowClassName(hwnd windows.HWND) string {
	var buf [256]uint16
	_, _, _ = user32GetClassNameW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), 256)
	return windows.UTF16ToString(buf[:])
}

// windowOwnedBy reports whether hwnd's process image base name matches one of
// exeNames (case-insensitive).
func windowOwnedBy(hwnd windows.HWND, exeNames []string) bool {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil || pid == 0 {
		return false
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(process)
	var buf [1024]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(process, 0, &buf[0], &size); err != nil {
		return false
	}
	image := windows.UTF16ToString(buf[:size])
	base := image[strings.LastIndexAny(image, `\/`)+1:]
	for _, name := range exeNames {
		if strings.EqualFold(base, name) {
			return true
		}
	}
	return false
}
