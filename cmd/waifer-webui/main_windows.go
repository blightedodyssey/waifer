package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"aether/internal/repackager"

	"github.com/go-ole/go-ole"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := run(); err != nil {
		showStartupError(err)
	}
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	app, err := repackager.ReadEmbeddedApp(exe)
	if err != nil {
		return err
	}
	root, err := repackager.LiveThemeDir()
	if err != nil {
		return err
	}
	profile := filepath.Join(root, "WebView2", app.Slug)
	if err := os.MkdirAll(profile, 0700); err != nil {
		return err
	}
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		var oleError *ole.OleError
		if !errors.As(err, &oleError) || oleError.Code() != 1 {
			return err
		}
	}
	defer ole.CoUninitialize()
	job, err := startLocalProcess(app)
	if err != nil {
		return err
	}
	if job != 0 {
		defer windows.CloseHandle(job)
	}
	h := &host{app: app, activeURL: app.URL, themeDir: root, colorRef: 0x170e0f}
	activeWindow = h
	defer func() { activeWindow = nil }()
	h.hwnd, err = makeWindow(app.Name)
	if err != nil {
		return err
	}
	defer func() {
		h.closeController()
		destroyWindow.Call(h.hwnd)
	}()
	stopWatcher := h.watchTheme()
	defer stopWatcher()
	h.chromium = edge.NewChromium()
	h.chromium.DataPath = profile
	h.chromium.SetErrorCallback(func(err error) {
		showStartupError(fmt.Errorf("Microsoft Edge WebView2 Runtime: %w", err))
	})
	if !h.chromium.Embed(h.hwnd) || h.chromium.GetController() == nil {
		return errors.New("start the Microsoft Edge WebView2 Runtime")
	}
	if err := h.initWebView(); err != nil {
		return err
	}
	showWindow.Call(h.hwnd, swShow)
	return windowLoop()
}

func showStartupError(err error) {
	fmt.Fprintln(os.Stderr, err)
	reportError(err)
}

type host struct {
	app         repackager.App
	activeURL   string
	firstLoaded bool
	themeDir    string
	hwnd        uintptr
	chromium    *edge.Chromium
	controller  *edge.ICoreWebView2Controller
	web         *edge.ICoreWebView2
	started     []registration
	theme       repackager.LiveTheme
	colorRef    uint32
	pendingURL  string
	fullscreen  bool
	placement   windowPlacement
}

func (h *host) initWebView() error {
	h.controller = h.chromium.GetController()
	var err error
	h.web, err = h.controller.GetCoreWebView2()
	if err != nil {
		return err
	}
	settings, err := h.chromium.GetSettings()
	if err != nil {
		return err
	}
	defer settings.Release()
	if err := errors.Join(settings.PutIsWebMessageEnabled(false), settings.PutAreHostObjectsAllowed(false)); err != nil {
		return err
	}
	if err := h.attachEvents(); err != nil {
		return err
	}
	h.resize()
	h.refreshTheme()
	if err := h.controller.PutIsVisible(true); err != nil {
		return err
	}
	return h.web.Navigate(h.app.URL)
}

func (h *host) closeController() {
	if h.controller == nil {
		return
	}
	for _, event := range h.started {
		event.remove()
	}
	h.started = nil
	h.chromium.ShuttingDown()
	asCOM(unsafe.Pointer(h.controller)).call(controllerClose)
	if h.web != nil {
		h.web.Release()
		h.web = nil
	}
	h.controller = nil
}
