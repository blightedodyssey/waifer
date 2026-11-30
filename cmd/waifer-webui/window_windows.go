package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

const (
	wmDestroy    = 0x0002
	wmMove       = 0x0003
	wmSize       = 0x0005
	wmClose      = 0x0010
	wmEraseBkgnd = 0x0014
	wmKeyDown    = 0x0100
	wmTheme      = 0x8001
	wmNavigate   = 0x8002
	wmFullscreen = 0x8003
	vkF11        = 0x7A
	windowStyle  = 0x00CF0000 // WS_OVERLAPPEDWINDOW
	defaultXY    = 0x80000000 // CW_USEDEFAULT
	loadIconID   = 1
	swpFrame     = 0x0020
	swpNoZOrder  = 0x0004
	gwlStyle     = ^uintptr(15) // GWL_STYLE (-16)
	swShow       = 5
	monitorNear  = 2
)

var (
	user32             = windows.NewLazySystemDLL("user32.dll")
	gdi32              = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi             = windows.NewLazySystemDLL("dwmapi.dll")
	setWindowText      = user32.NewProc("SetWindowTextW")
	registerClass      = user32.NewProc("RegisterClassExW")
	createWindow       = user32.NewProc("CreateWindowExW")
	defaultWindowProc  = user32.NewProc("DefWindowProcW")
	showWindow         = user32.NewProc("ShowWindow")
	destroyWindow      = user32.NewProc("DestroyWindow")
	getMessage         = user32.NewProc("GetMessageW")
	postMessage        = user32.NewProc("PostMessageW")
	postQuit           = user32.NewProc("PostQuitMessage")
	translateMessage   = user32.NewProc("TranslateMessage")
	dispatchMessage    = user32.NewProc("DispatchMessageW")
	loadCursor         = user32.NewProc("LoadCursorW")
	loadIcon           = user32.NewProc("LoadIconW")
	getClientRect      = user32.NewProc("GetClientRect")
	getWindowPlacement = user32.NewProc("GetWindowPlacement")
	setWindowPlacement = user32.NewProc("SetWindowPlacement")
	setWindowLong      = user32.NewProc("SetWindowLongW")
	setWindowPos       = user32.NewProc("SetWindowPos")
	monitorFromWindow  = user32.NewProc("MonitorFromWindow")
	getMonitorInfo     = user32.NewProc("GetMonitorInfoW")
	fillRect           = user32.NewProc("FillRect")
	invalidateRect     = user32.NewProc("InvalidateRect")
	createSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	deleteObject       = gdi32.NewProc("DeleteObject")
	messageBox         = user32.NewProc("MessageBoxW")
	setDwmAttribute    = dwmapi.NewProc("DwmSetWindowAttribute")
	setDpiAwareness    = user32.NewProc("SetProcessDpiAwarenessContext")
	windowCallback     = windows.NewCallback(windowProc)
	activeWindow       *host // only accessed on the WebView2 STA.
)

type windowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}

type windowMessage struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Point   point
	Private uint32
}

type windowPlacement struct {
	Length, Flags, ShowCommand uint32
	Min, Max                   point
	Normal                     edge.Rect
}

type monitorInfo struct {
	Length        uint32
	Monitor, Work edge.Rect
	Flags         uint32
}

type point struct{ X, Y int32 }

func (h *host) setTitle(title string) {
	if text, err := windows.UTF16PtrFromString(title); err == nil {
		setWindowText.Call(h.hwnd, uintptr(unsafe.Pointer(text)))
	}
}

func makeWindow(title string) (uintptr, error) {
	setDpiAwareness.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2.
	var module windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &module); err != nil {
		return 0, err
	}
	className := windows.StringToUTF16Ptr("Waifer.WebUI")
	name, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0, err
	}
	cursor, _, _ := loadCursor.Call(0, 32512) // IDC_ARROW.
	icon, _, _ := loadIcon.Call(uintptr(module), loadIconID)
	class := windowClass{
		Proc: windowCallback, Instance: uintptr(module), Icon: icon,
		Cursor: cursor, ClassName: className, SmallIcon: icon,
	}
	class.Size = uint32(unsafe.Sizeof(class))
	if ok, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		return 0, fmt.Errorf("register the WebUI window: %w", err)
	}
	handle, _, callErr := createWindow.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(name)),
		windowStyle, defaultXY, defaultXY, 1100, 760, 0, 0, uintptr(module), 0)
	if handle == 0 {
		return 0, fmt.Errorf("create the WebUI window: %w", callErr)
	}
	return handle, nil
}

func windowLoop() error {
	var msg windowMessage
	for {
		result, _, err := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) == -1 {
			return err
		}
		if result == 0 {
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func windowProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	h := activeWindow
	if h != nil {
		switch msg {
		case wmSize:
			h.resize()
		case wmMove:
			if h.controller != nil {
				h.controller.NotifyParentWindowPositionChanged()
			}
		case wmKeyDown:
			if wParam == vkF11 && lParam&(1<<30) == 0 {
				h.toggleFullscreen()
				return 0
			}
		case wmEraseBkgnd:
			h.paint(hwnd, wParam)
			return 1
		case wmTheme:
			h.refreshTheme()
			return 0
		case wmFullscreen:
			h.toggleFullscreen()
			return 0
		case wmNavigate:
			h.navigatePending()
			return 0
		case wmClose:
			h.closeController()
			destroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			postQuit.Call(0)
			return 0
		}
	}
	result, _, _ := defaultWindowProc.Call(hwnd, uintptr(msg), wParam, lParam)
	return result
}

func (h *host) paint(hwnd, dc uintptr) {
	var bounds edge.Rect
	getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	brush, _, _ := createSolidBrush.Call(uintptr(h.colorRef))
	if brush != 0 {
		fillRect.Call(dc, uintptr(unsafe.Pointer(&bounds)), brush)
		deleteObject.Call(brush)
	}
}

func (h *host) resize() {
	if h.controller != nil {
		var bounds edge.Rect
		getClientRect.Call(h.hwnd, uintptr(unsafe.Pointer(&bounds)))
		h.controller.PutBounds(bounds)
	}
}

func (h *host) toggleFullscreen() {
	if h.fullscreen {
		setWindowLong.Call(h.hwnd, gwlStyle, windowStyle)
		setWindowPlacement.Call(h.hwnd, uintptr(unsafe.Pointer(&h.placement)))
		setWindowPos.Call(h.hwnd, 0, 0, 0, 0, 0, swpFrame|swpNoZOrder|0x0003)
	} else {
		h.placement.Length = uint32(unsafe.Sizeof(h.placement))
		if ok, _, _ := getWindowPlacement.Call(h.hwnd, uintptr(unsafe.Pointer(&h.placement))); ok == 0 {
			return
		}
		monitor, _, _ := monitorFromWindow.Call(h.hwnd, monitorNear)
		info := monitorInfo{Length: uint32(unsafe.Sizeof(monitorInfo{}))}
		if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
			return
		}
		setWindowLong.Call(h.hwnd, gwlStyle, 0x90000000) // WS_POPUP | WS_VISIBLE.
		rect := info.Monitor
		setWindowPos.Call(h.hwnd, 0, uintptr(rect.Left), uintptr(rect.Top),
			uintptr(rect.Right-rect.Left), uintptr(rect.Bottom-rect.Top), swpFrame|swpNoZOrder)
	}
	h.fullscreen = !h.fullscreen
}

func reportError(err error) {
	title := windows.StringToUTF16Ptr("Waifer WebUI")
	message := syscall.StringToUTF16Ptr(err.Error())
	messageBox.Call(0, uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(title)), 0x10)
}
