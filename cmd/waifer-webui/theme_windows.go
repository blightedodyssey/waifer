package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unsafe"

	"aether/internal/repackager"

	"github.com/fsnotify/fsnotify"
	"golang.org/x/sys/windows"
)

var themeToken = regexp.MustCompile(`^--waifer-(bg-(darker|dark|base|lighter)|fg-(muted|base|bright)|accent(-secondary)?|sel-(bg|fg))$`)
var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (h *host) watchTheme() func() {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return func() {}
	}
	if err = watcher.Add(h.themeDir); err != nil {
		watcher.Close()
		return func() {}
	}
	done := make(chan struct{})
	go func(hwnd uintptr) {
		defer close(done)
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Rename) != 0 &&
					strings.EqualFold(filepath.Base(event.Name), repackager.LivePaletteFilename) {
					postMessage.Call(hwnd, wmTheme, 0, 0)
				}
			case _, ok := <-watcher.Errors:
				if !ok {
					return
				}
				postMessage.Call(hwnd, wmTheme, 0, 0)
			}
		}
	}(h.hwnd)
	return func() {
		watcher.Close()
		<-done
	}
}

func (h *host) refreshTheme() {
	path := filepath.Join(h.themeDir, repackager.LivePaletteFilename)
	file, err := openThemeSnapshot(path)
	if err != nil {
		return
	}
	defer file.Close()
	const maxThemeSize = 16 * 1024
	raw, err := io.ReadAll(io.LimitReader(file, maxThemeSize+1))
	if err != nil || len(raw) > maxThemeSize {
		return
	}
	var theme repackager.LiveTheme
	if err := json.Unmarshal(raw, &theme); err != nil ||
		theme.Version != 1 || (theme.Mode != "light" && theme.Mode != "dark") {
		return
	}
	for key, value := range theme.Tokens {
		if !themeToken.MatchString(key) || !hexColor.MatchString(value) {
			return
		}
	}
	base := theme.Tokens["--waifer-bg-base"]
	if base == "" {
		return
	}
	h.theme = theme
	rgb, _ := strconv.ParseUint(base[1:], 16, 32)
	r, g, b := uint32(rgb>>16)&255, uint32(rgb>>8)&255, uint32(rgb)&255
	h.colorRef = b<<16 | g<<8 | r
	invalidateRect.Call(h.hwnd, 0, 1)
	dark := uint32(1)
	if theme.Mode == "light" {
		dark = 0
	}
	setDwmAttribute.Call(h.hwnd, 20, uintptr(unsafe.Pointer(&dark)), unsafe.Sizeof(dark))
	if h.controller != nil {
		h.chromium.SetBackgroundColour(uint8(r), uint8(g), uint8(b), 255)
	}
	h.injectTheme()
}

func openThemeSnapshot(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}

func (h *host) injectTheme() {
	if h.web == nil || h.theme.Mode == "" {
		return
	}
	source, err := h.web.GetSource()
	if err != nil || !repackager.SameOrigin(h.activeURL, source) {
		return
	}
	data, err := json.Marshal(h.theme)
	if err != nil {
		return
	}
	script := bytes.Replace(themeScript, []byte("__WAIFER_THEME__"), data, 1)
	h.web.ExecuteScript(string(script), nil)
}

// The observer only watches replacement of the document root and changes to
// its style attribute. It leaves site handlers and content nodes untouched.
var themeScript = []byte(`(() => {
  const snapshot = __WAIFER_THEME__;
  const key = Symbol.for("waifer.liveTheme");
  if (window[key]) window[key].disconnect();
  const values = {...snapshot.tokens, "color-scheme": snapshot.mode};
  let root = null;
  const observer = new MutationObserver(() => {
    if (root !== document.documentElement) attach();
    else apply();
  });
  function apply() {
    if (!root) return;
    for (const [name, value] of Object.entries(values)) {
      if (root.style.getPropertyValue(name).trim() !== value) root.style.setProperty(name, value);
    }
  }
  function attach() {
    root = document.documentElement;
    observer.disconnect();
    observer.observe(document, {childList: true});
    if (root) observer.observe(root, {attributes: true, attributeFilter: ["style"]});
    apply();
  }
  window[key] = observer;
  attach();
})();`)
