//go:build windows

package winsys

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// applyDesktopAITarget reskins one running desktop AI app: DWM chrome on its
// windows, then the rendered <ThemeDir>/<name>.css pushed over CDP. A closed
// app is skipped silently; the next Apply picks it up.
func applyDesktopAITarget(target desktopAITarget, opts Options) ([]string, error) {
	windowCount, err := applyDWMToProcesses(opts.Variables["background"], opts.Variables["accent"], opts.LightMode, target.exes)
	if err != nil {
		return nil, fmt.Errorf("%s window chrome: %w", target.label, err)
	}
	if windowCount == 0 {
		return nil, nil // not running
	}
	if target.cdpPort == 0 {
		return []string{target.name}, nil // chrome-only
	}
	css, err := os.ReadFile(filepath.Join(opts.ThemeDir, target.name+".css"))
	if err != nil {
		return []string{target.name + "-frame"}, fmt.Errorf("%s: rendered stylesheet missing: %w", target.label, err)
	}
	if _, err := injectCSSOverCDP(target.cdpPort, string(css)); err != nil {
		return []string{target.name + "-frame"}, fmt.Errorf("%s live CSS: %w", target.label, err)
	}
	return []string{target.name}, nil
}

// webView2ArgsPolicyKey holds per-executable WebView2 launch arguments. It is
// the registry form of WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS, but scoped to a
// single app instead of every WebView2 host on the machine. It covers ChatGPT
// builds that host WebView2; Chromium-shell builds use the shortcut instead.
const webView2ArgsPolicyKey = `Software\Policies\Microsoft\Edge\WebView2\AdditionalBrowserArguments`

func cdpPortFlag(port int) string {
	return "--remote-debugging-port=" + strconv.Itoa(port)
}

// SetupDesktopAIDebugPorts makes the CDP-capable desktop apps (ChatGPT
// Desktop) expose their loopback debug ports, so Apply can restyle them live.
// Each installed app gets a Start-menu shortcut that launches it with the debug flag (through
// its app-execution alias for Store installs); ChatGPT also gets the WebView2
// policy. It returns one line per step done; a missing app is reported, not
// failed.
func SetupDesktopAIDebugPorts() ([]string, error) {
	var done []string
	var errs []error

	if err := setWebView2Args(chatGPTDesktopTarget.exes[0], cdpPortFlag(ChatGPTDesktopCDPPort)); err != nil {
		errs = append(errs, fmt.Errorf("ChatGPT Desktop: write WebView2 policy: %w", err))
	}

	for _, target := range []desktopAITarget{chatGPTDesktopTarget} {
		exe := desktopAILauncher(target)
		if exe == "" {
			done = append(done, target.label+": not installed")
			continue
		}
		if err := writeLaunchShortcut(shortcutPath(target), exe, cdpPortFlag(target.cdpPort)); err != nil {
			errs = append(errs, fmt.Errorf("%s: create shortcut: %w", target.label, err))
			continue
		}
		done = append(done, fmt.Sprintf("%s: quit it, then start it from the %q Start-menu shortcut (debug port %d)",
			target.label, shortcutTitle(target), target.cdpPort))
	}
	return done, errors.Join(errs...)
}

// RemoveDesktopAIDebugPorts undoes SetupDesktopAIDebugPorts. It also removes
// the Claude shortcut that earlier versions created.
func RemoveDesktopAIDebugPorts() ([]string, error) {
	var errs []error
	key, err := registry.OpenKey(registry.CURRENT_USER, webView2ArgsPolicyKey, registry.SET_VALUE)
	if err == nil {
		err = key.DeleteValue(chatGPTDesktopTarget.exes[0])
		key.Close()
	}
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		errs = append(errs, fmt.Errorf("ChatGPT Desktop: remove WebView2 policy: %w", err))
	}
	for _, target := range []desktopAITarget{claudeDesktopTarget, chatGPTDesktopTarget} {
		if err := os.Remove(shortcutPath(target)); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("%s: remove shortcut: %w", target.label, err))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return []string{"Debug-port policy and live-theme shortcuts removed"}, nil
}

func setWebView2Args(exe, args string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, webView2ArgsPolicyKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(exe, args)
}

// desktopAILauncher returns an executable that starts the app and forwards
// its arguments: the Squirrel launcher of a classic install, else the Store
// package's app-execution alias. Empty means the app is not installed.
func desktopAILauncher(target desktopAITarget) string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}
	candidates := []string{filepath.Join(local, "Microsoft", "WindowsApps", target.alias)}
	if target.classicExe != "" {
		candidates = append([]string{filepath.Join(local, target.classicExe)}, candidates...)
	}
	for _, exe := range candidates {
		if pathExists(exe) {
			return exe
		}
	}
	return ""
}

func shortcutTitle(target desktopAITarget) string {
	return target.label + " (Waifer live theme)"
}

func shortcutPath(target desktopAITarget) string {
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", shortcutTitle(target)+".lnk")
}

// writeLaunchShortcut creates a shortcut through WScript.Shell. Paths travel
// in environment variables, never in the script text.
func writeLaunchShortcut(lnk, exe, args string) error {
	const script = `$s = (New-Object -ComObject WScript.Shell).CreateShortcut($env:WAIFER_LNK); ` +
		`$s.TargetPath = $env:WAIFER_TARGET; $s.Arguments = $env:WAIFER_ARGS; ` +
		`$s.WorkingDirectory = $env:WAIFER_WD; $s.Save()`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(),
		"WAIFER_LNK="+lnk,
		"WAIFER_TARGET="+exe,
		"WAIFER_ARGS="+args,
		"WAIFER_WD="+filepath.Dir(exe),
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, output)
	}
	return nil
}
