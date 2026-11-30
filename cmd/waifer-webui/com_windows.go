package main

import (
	"runtime"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Win32 WebView2 SDK method indices, including the inherited IUnknown slots.
// The edge bindings supply the control, common settings and script execution.
// This adapter covers only the native events absent from those bindings.
const (
	controllerClose            = 24
	addAcceleratorKeyPressed   = 19
	addNavigationStarting      = 7
	addSourceChanged           = 11
	addFrameNavigationStarting = 17
	addNewWindowRequested      = 44
	addDOMContentLoaded        = 64 // ICoreWebView2_2

	navigationURI      = 3
	navigationCancel   = 8
	popupURI           = 3
	popupHandled       = 6
	acceleratorKind    = 3
	acceleratorKey     = 4
	acceleratorLParam  = 5
	acceleratorHandled = 8
)

type comObject struct {
	vtbl *[addDOMContentLoaded + 2]uintptr
}

func asCOM(value unsafe.Pointer) *comObject { return (*comObject)(value) }

type comEvent struct {
	vtbl   *[4]uintptr
	invoke func(*comObject) uintptr
	refs   atomic.Uint32
}

var (
	iidIUnknown       = mustGUID("{00000000-0000-0000-C000-000000000046}")
	iidCoreWebView2_2 = mustGUID("{9E8F0CF8-E670-4B5E-B2BC-73E061E3184C}")
	comEventVTable    = [4]uintptr{
		windows.NewCallback(queryEvent),
		windows.NewCallback(func(event *comEvent) uintptr { return uintptr(event.refs.Add(1)) }),
		windows.NewCallback(func(event *comEvent) uintptr { return uintptr(event.refs.Add(^uint32(0))) }),
		windows.NewCallback(func(event *comEvent, _ uintptr, args *comObject) uintptr { return event.invoke(args) }),
	}
)

func mustGUID(value string) windows.GUID {
	guid, err := windows.GUIDFromString(value)
	if err != nil {
		panic(err)
	}
	return guid
}

func queryEvent(event *comEvent, iid *windows.GUID, out **comEvent) uintptr {
	if out == nil {
		return 0x80004003 // E_POINTER
	}
	*out = nil
	if iid != nil && *iid == iidIUnknown {
		event.refs.Add(1)
		*out = event
		return 0
	}
	return 0x80004002 // E_NOINTERFACE
}

type registration struct {
	event   *comEvent
	object  *comObject
	slot    int
	token   int64
	release bool
	pin     *runtime.Pinner
}

func (h *host) addEvent(object *comObject, slot int, invoke func(*comObject) uintptr, release bool) error {
	event := &comEvent{vtbl: &comEventVTable, invoke: invoke}
	event.refs.Store(1)
	pin := new(runtime.Pinner)
	pin.Pin(event)
	info := registration{event: event, object: object, slot: slot, release: release, pin: pin}
	result := object.call(slot, uintptr(unsafe.Pointer(event)), uintptr(unsafe.Pointer(&info.token)))
	if result != 0 {
		pin.Unpin()
		if release {
			object.call(2)
		}
		return syscall.Errno(result)
	}
	h.started = append(h.started, info)
	return nil
}

func (r registration) remove() {
	r.object.call(r.slot+1, uintptr(r.token))
	if r.release {
		r.object.call(2)
	}
	r.pin.Unpin()
}

//go:uintptrescapes
func (object *comObject) call(slot int, args ...uintptr) uintptr {
	result, _, _ := syscall.SyscallN(object.vtbl[slot], append([]uintptr{uintptr(unsafe.Pointer(object))}, args...)...)
	return result
}

func (object *comObject) query(iid windows.GUID) *comObject {
	var result *comObject
	object.call(0, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&result)))
	return result
}

func (object *comObject) getString(slot int) string {
	var value *uint16
	if object.call(slot, uintptr(unsafe.Pointer(&value))) != 0 || value == nil {
		return ""
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(value))
	return windows.UTF16PtrToString(value)
}

func (object *comObject) getUint32(slot int) uint32 {
	var value uint32
	if object.call(slot, uintptr(unsafe.Pointer(&value))) != 0 {
		return 0
	}
	return value
}
