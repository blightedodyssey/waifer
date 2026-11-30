package main

import (
	"strings"
	"unsafe"

	"aether/internal/repackager"
)

func (h *host) attachEvents() error {
	web := asCOM(unsafe.Pointer(h.web))
	for _, item := range []struct {
		slot   int
		invoke func(*comObject) uintptr
	}{
		{addNavigationStarting, h.navigationStarting},
		{addFrameNavigationStarting, h.frameNavigationStarting},
		{addNewWindowRequested, h.newWindowRequested},
		{addSourceChanged, h.themeChanged},
	} {
		if err := h.addEvent(web, item.slot, item.invoke, false); err != nil {
			return err
		}
	}
	if web2 := web.query(iidCoreWebView2_2); web2 != nil {
		if err := h.addEvent(web2, addDOMContentLoaded, h.documentLoaded, true); err != nil {
			return err
		}
	}
	return h.addEvent(asCOM(unsafe.Pointer(h.controller)), addAcceleratorKeyPressed, h.acceleratorPressed, false)
}

func (h *host) navigationStarting(args *comObject) uintptr {
	target := args.getString(navigationURI)
	if repackager.SameOrigin(h.activeURL, target) {
		return 0
	}
	if !h.firstLoaded && repackager.AllowsSecureUpgrade(h.activeURL, target) {
		h.activeURL = target
		return 0
	}
	if result := args.call(navigationCancel, 1); result != 0 {
		return result
	}
	if !h.firstLoaded {
		if blocked, err := repackager.WebURL(target); err == nil {
			h.setTitle(h.app.Name + " — Navigation to " + blocked.Hostname() + " blocked. Open it in Chrome.")
		}
	}
	return 0
}

func (h *host) frameNavigationStarting(args *comObject) uintptr {
	target := args.getString(navigationURI)
	if _, err := repackager.WebURL(target); err == nil {
		return 0
	}
	// Keep normal embedded documents and inline browser media. The WebView
	// Origin and Content Security Policies still govern access between frames.
	for _, scheme := range []string{"about:", "blob:", "data:"} {
		if strings.HasPrefix(target, scheme) {
			return 0
		}
	}
	return args.call(navigationCancel, 1)
}

func (h *host) newWindowRequested(args *comObject) uintptr {
	if result := args.call(popupHandled, 1); result != 0 {
		return result
	}
	target := args.getString(popupURI)
	if repackager.SameOrigin(h.activeURL, target) {
		h.pendingURL = target
		postMessage.Call(h.hwnd, wmNavigate, 0, 0)
	}
	return 0
}

func (h *host) navigatePending() {
	target := h.pendingURL
	h.pendingURL = ""
	if target == "" || h.web == nil {
		return
	}
	h.web.Navigate(target)
}

func (h *host) themeChanged(*comObject) uintptr {
	h.injectTheme()
	return 0
}

func (h *host) documentLoaded(*comObject) uintptr {
	h.firstLoaded = true
	h.setTitle(h.app.Name)
	h.injectTheme()
	return 0
}

func (h *host) acceleratorPressed(args *comObject) uintptr {
	if args.getUint32(acceleratorKey) != vkF11 {
		return 0
	}
	if args.getUint32(acceleratorKind) == 0 && args.getUint32(acceleratorLParam)&(1<<30) == 0 {
		postMessage.Call(h.hwnd, wmFullscreen, 0, 0)
	}
	return args.call(acceleratorHandled, 1)
}
