//go:build windows

package winsys

import (
	"aether/internal/browsers"
	"aether/internal/color"
	"aether/internal/harnesses"
	"aether/internal/repackager"

	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type applyTask struct {
	native bool
	run    func() ([]string, error)
}

// Apply runs every Windows integration for a theme. Targets are independent,
// so they run concurrently; the registry-based system/browser work is still
// committed as one atomic transaction. A missing app or locked file produces a
// warning instead of failing the whole theme application.
func Apply(opts Options) (Result, error) {
	tasks := make([]applyTask, 0, 6)
	var systemVars map[string]string
	var systemErr error

	if opts.IncludeSystem {
		systemVars = make(map[string]string, len(opts.Variables)+5)
		maps.Copy(systemVars, opts.Variables)
		semantic := color.NewSemantic(systemVars["background"], systemVars["foreground"], systemVars["accent"], systemVars["magenta"], opts.LightMode)
		systemVars["background"], systemVars["foreground"], systemVars["accent"] = semantic.Base, semantic.Foreground, semantic.Accent
		systemVars["selection_background"], systemVars["selection_foreground"] = semantic.Selection, semantic.SelectionText
		tasks = append(tasks, applyTask{native: true, run: func() ([]string, error) {
			var applied []string
			wp := opts.WallpaperPath
			if wp != "" {
				if err := SetWallpaper(wp); err != nil {
					systemErr = fmt.Errorf("desktop wallpaper: %w", err)
					return nil, systemErr
				}
				applied = append(applied, "wallpaper")
				wp = managedWallpaperPath(wp)
			}
			if err := publishThemeFile(systemVars, wp, opts.LightMode); err != nil {
				systemErr = fmt.Errorf("theme file: %w", err)
				return applied, systemErr
			}
			applied = append(applied, "theme-file")
			if errs := applySystemColors(systemVars, opts.LightMode); len(errs) > 0 {
				systemErr = errors.Join(errs...)
				return applied, systemErr
			}
			return append(applied, "accent-color", "light-dark-mode"), nil
		}})
	}

	if opts.IncludeTerminal {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			if err := ApplyWindowsTerminal(opts.Variables, opts.ThemeDir); err != nil {
				return nil, fmt.Errorf("windows terminal: %w", err)
			}
			return []string{"windows-terminal"}, nil
		}})
	}

	if opts.IncludeAlacritty {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			alacrittyDir := filepath.Join(appDataDir(), "alacritty")
			if !pathExists(filepath.Join(alacrittyDir, "alacritty.toml")) {
				return nil, errors.New("Alacritty: no alacritty.toml found to import the Waifer colors")
			}
			if err := copyFile(filepath.Join(opts.ThemeDir, "alacritty.toml"), filepath.Join(alacrittyDir, "aether-colors.toml")); err != nil {
				return nil, fmt.Errorf("alacritty: %w", err)
			}
			return []string{"alacritty-colors"}, nil
		}})
	}

	if opts.IncludeNeovim {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			if err := ApplyNeovim(opts.Variables, opts.ThemeDir); err != nil {
				return nil, fmt.Errorf("neovim: %w", err)
			}
			return []string{"neovim"}, nil
		}})
	}

	if opts.IncludeZed {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			if err := ApplyZed(opts.Variables, opts.ThemeDir, opts.LightMode); err != nil {
				return nil, fmt.Errorf("zed: %w", err)
			}
			return []string{"zed"}, nil
		}})
	}

	if opts.IncludeDiscord {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			if err := ApplyDiscord(opts.Variables, opts.ThemeDir); err != nil {
				return nil, fmt.Errorf("discord/vencord: %w", err)
			}
			return []string{"vencord"}, nil
		}})
	}

	if opts.IncludeObsidian {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			if err := ApplyObsidian(opts.Variables, opts.ThemeDir, opts.LightMode); err != nil {
				return nil, fmt.Errorf("obsidian: %w", err)
			}
			return []string{"obsidian"}, nil
		}})
	}

	// Phase 4: Windows 11 Windhawk shell stylers.
	if opts.IncludeWin11StartMenu || opts.IncludeWin11Notifications || opts.IncludeWin11Taskbar || opts.IncludeWin11FileExplorer {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			applied, warnings := ApplyWindhawkTheme(opts.Variables, opts.LightMode)
			if len(warnings) > 0 {
				return applied, errors.New(strings.Join(warnings, "; "))
			}
			return applied, nil
		}})
	}

	// Phase 6: Browser theming (Chrome, Edge, Firefox, etc.).
	if opts.IncludeBrowser {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			applied, err := applyFirefoxThemeIfPresent(opts.Variables)
			if err != nil {
				return nil, fmt.Errorf("firefox: %w", err)
			}
			if !applied {
				return nil, nil
			}
			return []string{"firefox"}, nil
		}})
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			// claude-web.css is rendered into ThemeDir only while the Claude
			// Web target is on; a missing file clears the claude.ai stylesheet.
			claudeWebCSS, _ := os.ReadFile(filepath.Join(opts.ThemeDir, "claude-web.css"))
			applied, warnings := browsers.ApplyChromiumTheme(opts.Variables, string(claudeWebCSS))
			if len(warnings) > 0 {
				return applied, errors.New(strings.Join(warnings, "; "))
			}
			return applied, nil
		}})
	}

	// YASB bar theming (opt-in).
	if opts.IncludeYasb {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			if err := writeYasbTheme(opts.Variables); err != nil {
				return nil, fmt.Errorf("yasb: %w", err)
			}
			return []string{"yasb"}, nil
		}})
	}

	// GlazeWM window-manager theming (opt-in).
	if opts.IncludeGlazeWM {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			if !pathExists(glazeWMConfigPath(detectHomeDir())) {
				return nil, errors.New("GlazeWM: the v3 config.yaml was not found")
			}
			if err := ApplyGlazeWMTheme(opts.Variables); err != nil {
				return nil, fmt.Errorf("glazewm: %w", err)
			}
			return []string{"glazewm"}, nil
		}})
	}

	// Phase 7: AI Harness theming (OpenCode, Hermes, Pi, Claude Code, Jan, Aider).
	harnessEnabled := opts.IncludeOpencode || opts.IncludeHermes || opts.IncludePi || opts.IncludeClaudeCode || opts.IncludeJan || opts.IncludeAider
	if harnessEnabled {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			enabled := map[string]bool{
				"opencode":    opts.IncludeOpencode,
				"hermes":      opts.IncludeHermes,
				"pi":          opts.IncludePi,
				"claude-code": opts.IncludeClaudeCode,
				"jan":         opts.IncludeJan,
				"aider":       opts.IncludeAider,
			}
			result := ApplyHarnessTheme(opts.Variables, enabled)
			if len(result.Warnings) > 0 {
				return result.Applied, errors.New(strings.Join(result.Warnings, "; "))
			}
			return result.Applied, nil
		}})
	}

	for _, target := range []struct {
		enabled bool
		app     desktopAITarget
	}{{opts.IncludeClaudeDesktop, claudeDesktopTarget}, {opts.IncludeChatGPTDesktop, chatGPTDesktopTarget}} {
		if target.enabled {
			app := target.app
			tasks = append(tasks, applyTask{run: func() ([]string, error) { return applyDesktopAITarget(app, opts) }})
		}
	}

	if opts.IncludeWebUIApps {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			if err := repackager.ExportTheme(opts.Variables, opts.LightMode); err != nil {
				return nil, fmt.Errorf("WebUI apps: %w", err)
			}
			return []string{"webui-apps"}, nil
		}})
	}

	if len(opts.PaletteTargets) > 0 {
		tasks = append(tasks, applyTask{run: func() ([]string, error) {
			return applyPaletteFiles(opts.Variables, opts.PaletteTargets)
		}})
	}

	tasks = append(tasks, applyTask{run: func() ([]string, error) {
		if err := writeLegacyWaiferExports(opts); err != nil {
			return nil, fmt.Errorf("legacy exports: %w", err)
		}
		return nil, nil
	}})

	res := dispatchApplyTasks(tasks)
	systemChanged := systemErr == nil && opts.IncludeSystem
	if systemChanged {
		res.Notify = func() {
			notifyColorChange()
			notifyThemeChange()
			invokeSetSysColors(systemVars)
			_ = applyDWMTitlebarColors(systemVars["accent"], opts.LightMode, []string{"CabinetWClass"})
		}
	}
	if opts.IncludeGlobalChrome {
		systemNotify := res.Notify
		res.Notify = func() {
			if systemNotify != nil {
				systemNotify()
			}
			_, _ = ApplyGlobalWindowChrome(opts.Variables, opts.LightMode)
		}
		res.Applied = append(res.Applied, "dwm-chrome")
	}
	if slices.Contains(res.Applied, "yasb") {
		res.Reload = reloadYasb
	}
	return res, systemErr
}

func dispatchApplyTasks(tasks []applyTask) Result {
	start := time.Now()
	const workers = 4
	applied := make([][]string, len(tasks))
	errs := make([]error, len(tasks))
	finished := make([]time.Duration, len(tasks))
	pending := make(chan int, len(tasks))
	for index := range tasks {
		pending <- index
	}
	close(pending)

	var wg sync.WaitGroup
	for range min(workers, len(tasks)) {
		wg.Go(func() {
			for index := range pending {
				applied[index], errs[index] = tasks[index].run()
				finished[index] = time.Since(start)
			}
		})
	}
	wg.Wait()

	var res Result
	for i := range tasks {
		if tasks[i].native {
			res.NativeTime = max(res.NativeTime, finished[i])
		} else {
			res.TargetTime = max(res.TargetTime, finished[i])
		}
		if errs[i] != nil {
			res.Warnings = append(res.Warnings, errs[i].Error())
		}
		res.Applied = append(res.Applied, applied[i]...)
	}
	return res
}

// appDataDir returns %APPDATA%, falling back to the conventional path when the
// variable is missing (e.g. when launched from a service).
func appDataDir() string {
	if v := os.Getenv("APPDATA"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "AppData", "Roaming")
}

// neovimConfigDir returns the directory Neovim reads its config from on
// Windows: $XDG_CONFIG_HOME/nvim or %LOCALAPPDATA%\nvim.
func neovimConfigDir() string {
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(v, "nvim")
	}
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return filepath.Join(v, "nvim")
	}
	return ""
}

// ApplyNeovim writes a self-contained colorscheme to
// <config>/colors/aether.lua so `:colorscheme aether` works without plugins.
// When the config has a LazyVim-style lua/plugins directory, the generated
// plugin spec is installed there too.
func ApplyNeovim(vars map[string]string, themeDir string) error {
	configDir := neovimConfigDir()
	if configDir == "" {
		return fmt.Errorf("could not locate the Neovim config directory")
	}

	colorsDir := filepath.Join(configDir, "colors")
	if err := os.MkdirAll(colorsDir, 0o755); err != nil {
		return fmt.Errorf("create Neovim colors directory: %w", err)
	}
	content := neovimColorscheme(vars)
	if err := writeFileAtomic(filepath.Join(colorsDir, "aether.lua"), []byte(content)); err != nil {
		return fmt.Errorf("write Neovim colorscheme: %w", err)
	}

	if themeDir != "" {
		pluginsDir := filepath.Join(configDir, "lua", "plugins")
		if info, err := os.Stat(pluginsDir); err == nil && info.IsDir() {
			if spec, err := os.ReadFile(filepath.Join(themeDir, "neovim.lua")); err == nil {
				if err := writeFileAtomic(filepath.Join(pluginsDir, "aether.lua"), spec); err != nil {
					return fmt.Errorf("write Neovim plugin spec: %w", err)
				}
			}
		}
	}
	return nil
}

// ApplyZed installs the generated Zed theme and, when Zed is configured,
// selects it for both light and dark appearances.
func ApplyZed(vars map[string]string, themeDir string, lightMode bool) error {
	if themeDir == "" {
		return fmt.Errorf("no theme directory to read from")
	}
	source := filepath.Join(themeDir, "aether.zed.json")
	if _, err := os.Stat(source); err != nil {
		return fmt.Errorf("Zed theme was not generated: %w", err)
	}

	zedDir := filepath.Join(appDataDir(), "Zed")
	themesDir := filepath.Join(zedDir, "themes")
	if err := os.MkdirAll(themesDir, 0o755); err != nil {
		return fmt.Errorf("create Zed themes directory: %w", err)
	}
	if err := copyFile(source, filepath.Join(themesDir, "aether.json")); err != nil {
		return fmt.Errorf("install Zed theme: %w", err)
	}

	settingsPath := filepath.Join(zedDir, "settings.json")
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read Zed settings: %w", err)
	}
	root, err := parseJSONC(raw)
	if err != nil {
		return fmt.Errorf("parse Zed settings: %w", err)
	}
	mode := "dark"
	if lightMode {
		mode = "light"
	}
	root["theme"] = map[string]any{
		"mode":  mode,
		"dark":  "Aether",
		"light": "Aether",
	}
	encoded, err := json.MarshalIndent(root, "", "    ")
	if err != nil {
		return fmt.Errorf("encode Zed settings: %w", err)
	}
	encoded = append(encoded, '\n')
	backup := settingsPath + ".aether-backup"
	if _, err := os.Stat(backup); os.IsNotExist(err) {
		if err := copyFile(settingsPath, backup); err != nil {
			return fmt.Errorf("back up Zed settings: %w", err)
		}
	}
	if err := writeFileAtomic(settingsPath, encoded); err != nil {
		return fmt.Errorf("write Zed settings: %w", err)
	}
	return nil
}

// ApplyBrowserTheme runs the new Phase-6 browser theming package.
func ApplyBrowserTheme(vars map[string]string) ([]string, []string) {
	return browsers.ApplyTheme(vars)
}

// ApplyHarnessTheme runs the Phase-7 AI harness theming package.
func ApplyHarnessTheme(vars map[string]string, enabled map[string]bool) harnesses.ThemeResult {
	return harnesses.ApplyTheme(vars, enabled)
}
