package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"aether/internal/repackager"

	"golang.org/x/sys/windows"
)

func TestPackagedWebUISmoke(t *testing.T) {
	launcher := os.Getenv("WAIFER_WEBUI_TEST_LAUNCHER")
	if launcher == "" {
		t.Skip("set WAIFER_WEBUI_TEST_LAUNCHER to run the isolated WebView2 smoke test")
	}
	root := t.TempDir()
	stateDir := filepath.Join(root, "Waifer")
	if err := os.Mkdir(stateDir, 0700); err != nil {
		t.Fatal(err)
	}
	publish := func(color string) {
		t.Helper()
		theme := repackager.LiveTheme{Version: 1, Mode: "dark", Tokens: map[string]string{"--waifer-bg-base": color}}
		data, err := json.Marshal(theme)
		if err != nil {
			t.Fatal(err)
		}
		stage := filepath.Join(stateDir, "pending.json")
		if err = os.WriteFile(stage, data, 0600); err != nil {
			t.Fatal(err)
		}
		if err = os.Rename(stage, filepath.Join(stateDir, repackager.LivePaletteFilename)); err != nil {
			t.Fatal(err)
		}
	}
	publish("#112233")

	readings := make(chan string, 16)
	var foreignLoads, documents atomic.Int32
	foreign := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rendered" {
			foreignLoads.Add(1)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><script>fetch("/rendered");</script>`)
	}))
	defer foreign.Close()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path == "/observed" {
			select {
			case readings <- r.URL.Query().Get("color") + ":" + r.URL.Query().Get("route"):
			default:
			}
			return
		}
		documents.Add(1)
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!doctype html><title>Waifer loopback test</title><button>Keep me</button>
		<script>
		const root = document.documentElement;
		let stepped = false;
		new MutationObserver(() => {
		  const color = root.style.getPropertyValue("--waifer-bg-base");
		  if (!color) return;
		  fetch("/observed?color=" + encodeURIComponent(color) + "&route=" + location.pathname);
		  if (!stepped) {
		    stepped = true;
		    setTimeout(() => {
		      history.pushState({}, "", "/route");
		      root.removeAttribute("style");
		    }, 50);
		    setTimeout(() => {
		      location.href = %q;
		      setTimeout(() => fetch("/observed?color=retained&route=" + location.pathname), 100);
		    }, 1400);
		  }
		}).observe(root, {attributes: true, attributeFilter: ["style"]});
		</script>`, foreign.URL)
	}))
	defer local.Close()

	testExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	icon, err := filepath.Abs("../../build/windows/icon.ico")
	if err != nil {
		t.Fatal(err)
	}
	store := repackager.Store{Root: stateDir, Launcher: launcher}
	app, err := store.Package(repackager.Request{
		Name: "Waifer Loopback Smoke", URL: local.URL, IconPath: icon,
		Command: testExe, Args: []string{"-test.run=^TestWebUIJobChild$"},
	})
	if err != nil {
		t.Fatal(err)
	}
	childFile := filepath.Join(root, "child.pid")
	cmd := exec.Command(app.ExePath)
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+root, "WAIFER_WEBUI_TEST_CHILD_FILE="+childFile)
	diagnostics := filepath.Join(root, "launcher.log")
	logFile, err := os.Create(diagnostics)
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { cmd.Process.Kill() })

	await := func(want string) {
		t.Helper()
		timer := time.NewTimer(15 * time.Second)
		defer timer.Stop()
		var seen []string
		for {
			select {
			case got := <-readings:
				if got == want {
					return
				}
				seen = append(seen, got)
			case err := <-done:
				log, _ := os.ReadFile(diagnostics)
				t.Fatalf("launcher exited while waiting for %s: %v\n%s", want, err, log)
			case <-timer.C:
				log, _ := os.ReadFile(diagnostics)
				t.Fatalf("timed out waiting for %s, observed %v (HTML loads = %d)\n%s", want, seen, documents.Load(), log)
			}
		}
	}
	await("#112233:/")
	await("#112233:/route")
	publish("#445566")
	await("#445566:/route")
	await("retained:/route")
	if documents.Load() != 1 || foreignLoads.Load() != 0 {
		t.Fatalf("documents loaded = %d, cross-origin documents rendered = %d", documents.Load(), foreignLoads.Load())
	}
	pidData, err := os.ReadFile(childFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.ParseUint(strings.TrimSpace(string(pidData)), 10, 32)
	if err != nil {
		t.Fatal(err)
	}
	child, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(child)
	closeSmokeWindow(t, app.Name, uint32(cmd.Process.Pid))
	select {
	case err = <-done:
		if err != nil {
			log, _ := os.ReadFile(diagnostics)
			t.Fatalf("launcher exit failed: %v\n%s", err, log)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("launcher did not close")
	}
	if result, err := windows.WaitForSingleObject(child, 5000); err != nil || result != windows.WAIT_OBJECT_0 {
		t.Fatalf("local command remained after app close: result %d, error %v", result, err)
	}
}

func closeSmokeWindow(t *testing.T, title string, pid uint32) {
	t.Helper()
	className := windows.StringToUTF16Ptr("Waifer.WebUI")
	name := windows.StringToUTF16Ptr(title)
	find := user32.NewProc("FindWindowW")
	processID := user32.NewProc("GetWindowThreadProcessId")
	hwnd, _, _ := find.Call(uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(name)))
	var owner uint32
	processID.Call(hwnd, uintptr(unsafe.Pointer(&owner)))
	if hwnd == 0 || owner != pid {
		t.Fatal("could not identify the isolated launcher window")
	}
	postMessage.Call(hwnd, wmClose, 0, 0)
}

func TestWebUIJobChild(t *testing.T) {
	path := os.Getenv("WAIFER_WEBUI_TEST_CHILD_FILE")
	if path == "" {
		t.Skip("spawned only by the launcher smoke test")
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(35 * time.Second)
}
