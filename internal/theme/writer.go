package theme

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"aether/internal/aetherdir"
	"aether/internal/color"
	"aether/internal/icontheme"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/template"
	"aether/internal/winsys"
)

// templateAppNameMap maps template file names to standardised app names,
// used for per-app override lookups.
var templateAppNameMap = map[string]string{
	"alacritty.toml":        "alacritty",
	"aether.zed.json":       "zed",
	"btop.theme":            "btop",
	"chromium.theme":        "chromium",
	"foot.ini":              "foot",
	"ghostty.conf":          "ghostty",
	"hyprland.conf":         "hyprland",
	"hyprlock.conf":         "hyprlock",
	"icons.theme":           "icons",
	"kitty.conf":            "kitty",
	"mako.ini":              "mako",
	"neovim.lua":            "neovim",
	"obsidian.css":          "obsidian",
	"swayosd.css":           "swayosd",
	"walker.css":            "walker",
	"waybar.css":            "waybar",
	"wofi.css":              "wofi",
	"vencord.theme.css":     "vencord",
	"warp.yaml":             "warp",
	"windows-terminal.json": "windows-terminal",
	"colors.toml":           "colors",
}

// omarchyThemeFiles are files the current Omarchy theme loader consumes
// directly. Other application templates belong to the standalone profile.
var omarchyThemeFiles = map[string]bool{
	"alacritty.toml": true,
	"btop.theme":     true,
	"chromium.theme": true,
	"foot.ini":       true,
	"ghostty.conf":   true,
	"icons.theme":    true,
	"kitty.conf":     true,
	"neovim.lua":     true,
	"vscode.json":    true,
}

// SupportsOmarchyOverride reports whether Omarchy consumes Aether's per-theme
// file for an application.
func SupportsOmarchyOverride(app string) bool {
	return omarchy.SupportsThemeOverride(app)
}

// getAppNameFromFileName returns the app name for a given template file name.
func getAppNameFromFileName(fileName string) string {
	if name, ok := templateAppNameMap[fileName]; ok {
		return name
	}
	parts := strings.SplitN(fileName, ".", 2)
	return parts[0]
}

// GetAppNameFromFileName is the exported variant of getAppNameFromFileName.
func GetAppNameFromFileName(fileName string) string {
	return getAppNameFromFileName(fileName)
}

// Settings holds the toggles that control which optional templates are
// processed and applied.
type Settings struct {
	IncludeZed           bool            `json:"includeZed"`
	IncludeVscode        bool            `json:"includeVscode"`
	IncludeNeovim        bool            `json:"includeNeovim"`
	SelectedNeovimConfig string          `json:"selectedNeovimConfig"`
	IncludedApps         map[string]bool `json:"includedApps,omitempty"`
	ExcludedApps         map[string]bool `json:"excludedApps,omitempty"`
	detectedApps         map[string]bool
	exportWebUIApps      bool
}

var detectedApplyTargets = []string{
	"win11-start-menu", "win11-notifications", "win11-taskbar", "win11-file-explorer",
	"browser", "yasb", "glazewm", "windhawk", "discord", "vencord",
	"opencode", "hermes", "pi", "claude-code", "jan", "aider",
	"claude-desktop", "chatgpt-desktop", "claude-web",
}

// paletteTargets returns the opted-in catalog targets that winsys themes
// through a generated file. They are opt-in only: onboarding or Settings
// must switch them on explicitly.
func (s Settings) paletteTargets() map[string]bool {
	enabled := make(map[string]bool)
	for _, id := range winsys.PaletteFileTargetIDs() {
		if s.IncludedApps[id] {
			enabled[id] = true
		}
	}
	return enabled
}

// includesApp combines three sources of truth, in order: explicit exclusions,
// explicit inclusions, then presence detection. Vanilla native Windows theming
// always comes first; optional integrations that are not installed are skipped
// silently (no warnings or errors) unless IncludedApps forces them on.
func (s Settings) includesApp(app string) bool {
	// An explicit exclusion always wins, including for system/terminal.
	if s.ExcludedApps[app] {
		return false
	}

	// Vanilla Windows native theming and the built-in terminal are available
	// on every Windows installation, so they stay on unless turned off.
	if app == "system" || app == "windows-terminal" {
		if enabled, ok := s.IncludedApps[app]; ok {
			return enabled
		}
		return true
	}
	if app == "webui-apps" {
		if enabled, explicit := s.IncludedApps[app]; explicit {
			return enabled
		}
		return s.exportWebUIApps
	}

	// Presence-first targets: shell stylers, browser, bar/WM and AI harnesses.
	// An explicit IncludedApps entry (true or false) is the user's choice;
	// otherwise winsys.Detect() decides from the local installation.
	if isDetectedApplyTarget(app) {
		if enabled, ok := s.IncludedApps[app]; ok {
			return enabled
		}
		if s.detectedApps != nil {
			return s.detectedApps[app]
		}
		return winsys.Detect()[app]
	}

	if app == "icons" {
		if enabled, ok := s.IncludedApps[app]; ok {
			return enabled
		}
		return true
	}
	if enabled, ok := s.IncludedApps[app]; ok {
		return enabled
	}
	// A caller-supplied include map is authoritative for ordinary template
	// targets; legacy editor flags remain usable when there is no entry for
	// that editor.
	if s.IncludedApps != nil {
		switch app {
		case "zed":
			return s.IncludeZed
		case "vscode":
			return s.IncludeVscode
		case "neovim":
			return s.IncludeNeovim
		default:
			return false
		}
	}

	// Legacy editor flags still apply when there is no IncludedApps map.
	switch app {
	case "zed":
		return s.IncludeZed
	case "vscode":
		return s.IncludeVscode
	case "neovim":
		return s.IncludeNeovim
	default:
		return true
	}
}

// DefaultApplySettings returns the same defaults `aether --generate` uses.
// Use this anywhere the user is applying a theme without picking per-app
// toggles explicitly so a bare `Settings{}` does not silently drop editor
// integrations from the output.
func DefaultApplySettings() Settings {
	saved, _ := platform.ReadJSON[Settings](filepath.Join(platform.ConfigDir(), "settings.json"))
	return Settings{
		IncludeZed:      true,
		IncludeVscode:   true,
		IncludeNeovim:   true,
		exportWebUIApps: saved.includesApp("webui-apps"),
	}
}

// ApplyResult is returned by ApplyTheme with the outcome of theme application.
type ApplyResult struct {
	Success   bool         `json:"success"`
	IsOmarchy bool         `json:"isOmarchy"`
	ThemePath string       `json:"themePath"`
	Applied   []string     `json:"applied,omitempty"`
	Warnings  []string     `json:"warnings,omitempty"`
	Error     string       `json:"error,omitempty"`
	Timings   ApplyTimings `json:"timings"`
}

// Writer processes templates from an embed.FS and generates theme files.
type Writer struct {
	templatesFS  embed.FS
	templatesDir string // root directory name inside the embed.FS (e.g. "templates")
	compiled     compiledTemplates
}

// NewWriter creates a Writer that reads templates from the given embed.FS.
// dir is the root directory name inside the FS (typically "templates").
func NewWriter(fsys embed.FS, dir string) *Writer {
	return &Writer{
		templatesFS:  fsys,
		templatesDir: dir,
		compiled:     compileTemplates(fsys, dir),
	}
}

// prepareThemeDir stages all media before replacing the backgrounds subdir.
// Returns the wallpaper destination path.
// If no wallpaper or additional images are provided, existing backgrounds are preserved.
func prepareThemeDir(targetDir string, state *ThemeState) (string, error) {
	bgDir := filepath.Join(targetDir, "backgrounds")
	if err := platform.EnsureDir(bgDir); err != nil {
		return "", fmt.Errorf("create theme backgrounds directory: %w", err)
	}
	// Remove Aether-owned output left by versions that supported GTK styling.
	if err := removeLegacyGTKStylesheet(filepath.Join(targetDir, "gtk.css")); err != nil {
		return "", err
	}

	if state.WallpaperPath == "" && state.OriginalWallpaperPath == "" && len(state.AdditionalImages) == 0 {
		return "", nil
	}

	// Sources may be inside the live backgrounds directory, including symlinks.
	sources := append([]string{state.WallpaperPath}, state.AdditionalImages...)
	if original := state.OriginalWallpaperPath; original != "" && original != state.WallpaperPath {
		found := false
		for _, source := range sources {
			if source == original {
				found = true
				break
			}
		}
		if !found {
			sources = append(sources, original)
		}
	}
	type backgroundSource struct {
		path  string
		index int
	}
	seen := make(map[string]string, len(sources))
	unique := make([]backgroundSource, 0, len(sources))
	for i, src := range sources {
		if i == 0 && src == "" {
			continue
		}
		name := filepath.Base(src)
		key := name
		if runtime.GOOS == "windows" {
			key = strings.ToLower(name)
		}
		if previous, ok := seen[key]; ok {
			// A repeated path is the same file, so stage it once.
			if previous == src {
				continue
			}
			return "", fmt.Errorf("background basename collision %q: %q and %q", name, previous, src)
		}
		seen[key] = src
		unique = append(unique, backgroundSource{path: src, index: i})
	}
	wallpaperDest := ""
	if state.WallpaperPath != "" {
		wallpaperDest = filepath.Join(bgDir, filepath.Base(state.WallpaperPath))
	}
	if backgroundsUnchanged(bgDir, seen) {
		return wallpaperDest, nil
	}

	mediaDir, err := os.MkdirTemp(targetDir, ".backgrounds-")
	if err != nil {
		return "", fmt.Errorf("stage theme backgrounds: %w", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			if err := os.RemoveAll(mediaDir); err != nil {
				log.Printf("Warning: could not remove background staging directory %s: %v", mediaDir, err)
			}
		}
	}()
	staging := filepath.Join(mediaDir, "backgrounds")
	if err := platform.EnsureDir(staging); err != nil {
		return "", fmt.Errorf("stage theme backgrounds: %w", err)
	}

	for _, source := range unique {
		src, i := source.path, source.index
		name := filepath.Base(src)
		if err := platform.CopyFile(src, filepath.Join(staging, name)); err != nil {
			if i == 0 {
				return "", fmt.Errorf("copy wallpaper %q: %w", src, err)
			}
			return "", fmt.Errorf("copy additional image %d %q: %w", i, src, err)
		}
	}
	if err := preserveThemeMedia(targetDir, mediaDir, false); err != nil {
		return "", err
	}

	backup := filepath.Join(mediaDir, "previous")
	if err := os.Rename(bgDir, backup); err != nil {
		return "", fmt.Errorf("backup theme backgrounds: %w", err)
	}
	if err := os.Rename(staging, bgDir); err != nil {
		if restoreErr := os.Rename(backup, bgDir); restoreErr != nil {
			cleanup = false // Keep the only remaining copy available for recovery.
			return "", fmt.Errorf("install theme backgrounds: %w; restore backgrounds from %s: %v", err, backup, restoreErr)
		}
		return "", fmt.Errorf("install theme backgrounds: %w", err)
	}

	return wallpaperDest, nil
}

// applyEditorThemes applies optional editor themes (Zed, VSCode).
func (w *Writer) applyEditorThemes(
	themeDir string,
	variables map[string]string,
	appOverrides map[string]map[string]string,
	includeZed bool,
	includeVscode bool,
) error {
	if includeZed || len(appOverrides["zed"]) > 0 {
		// On Windows winsys installs the theme into %APPDATA%\Zed.
		if runtime.GOOS != "windows" {
			if err := ApplyZedTheme(themeDir); err != nil {
				return fmt.Errorf("apply Zed theme: %w", err)
			}
		}
	}
	if includeVscode || (runtime.GOOS != "windows" && len(appOverrides["vscode"]) > 0) {
		if err := w.applyVSCodeTheme(mergeTemplateVariables(variables, appOverrides["vscode"], nil)); err != nil {
			return fmt.Errorf("apply VSCode theme: %w", err)
		}
	}
	return nil
}

// processOmarchyV4Templates renders the files Omarchy v4 reads directly from
// a theme directory. Other application configs are generated by Omarchy.
func (w *Writer) processOmarchyV4Templates(
	themeDir string,
	variables map[string]string,
	settings Settings,
	appOverrides map[string]map[string]string,
	globalOverrides map[string]string,
	iconThemes ...icontheme.Selection,
) error {
	if err := w.processTemplate(
		"colors.v4.toml",
		filepath.Join(themeDir, "colors.toml"),
		variables,
		appOverrides,
		globalOverrides,
	); err != nil {
		return err
	}

	names, err := w.templateNames()
	if err != nil {
		return fmt.Errorf("list templates: %w", err)
	}
	for _, fileName := range names {
		if fileName == "copy.json" || fileName == "colors.toml" || fileName == "colors.v4.toml" {
			continue
		}

		if !omarchyThemeFiles[fileName] {
			continue
		}

		appName := getAppNameFromFileName(fileName)
		if fileName == "icons.theme" {
			if settings.includesApp("icons") {
				if err := w.writeIconTheme(filepath.Join(themeDir, fileName), variables, appOverrides, globalOverrides, iconThemes...); err != nil {
					return err
				}
			}
			continue
		}
		include := len(appOverrides[appName]) > 0
		if fileName == "neovim.lua" && settings.SelectedNeovimConfig != "" {
			include = true
		}
		if !include {
			continue
		}

		outputPath := filepath.Join(themeDir, fileName)
		if fileName == "vscode.json" {
			if err := w.processOmarchyV4VSCodeTheme(themeDir, variables, appOverrides, globalOverrides); err != nil {
				return err
			}
			continue
		}
		if fileName == "neovim.lua" && settings.SelectedNeovimConfig != "" && len(appOverrides[appName]) == 0 {
			if err := platform.WriteText(outputPath, settings.SelectedNeovimConfig); err != nil {
				return fmt.Errorf("write custom neovim.lua: %w", err)
			}
			continue
		}
		if err := w.processTemplate(fileName, outputPath, variables, appOverrides, globalOverrides); err != nil {
			return err
		}
	}
	return nil
}

// GenerateOmarchyV4Only atomically writes an Aether-managed native Omarchy
// theme. Existing foreign themes are never overwritten.
func (w *Writer) GenerateOmarchyV4Only(state *ThemeState, settings Settings, outputPath string) error {
	return w.generateOmarchyTheme(state, settings, outputPath, "")
}

func (w *Writer) generateOmarchyTheme(state *ThemeState, settings Settings, outputPath, activateName string) error {
	state, err := materializeWallpaper(state)
	if err != nil {
		return err
	}
	if err := validateIconTheme(state.IconTheme, settings.includesApp("icons")); err != nil {
		return err
	}
	variables := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	if err := validateTemplateInputs(variables, state.AppOverrides); err != nil {
		return err
	}
	if err := omarchy.ValidateNativeColors(state.NativeColors); err != nil {
		return err
	}
	for app, overrides := range state.AppOverrides {
		if len(overrides) > 0 && !omarchy.SupportsThemeOverride(app) {
			return fmt.Errorf("%s overrides are not supported by native Omarchy themes", app)
		}
	}

	parent := filepath.Dir(outputPath)
	if err := platform.EnsureDir(parent); err != nil {
		return fmt.Errorf("create Omarchy themes directory: %w", err)
	}
	if err := ensureReplaceableTheme(outputPath); err != nil {
		return err
	}

	staging, err := os.MkdirTemp(parent, "."+filepath.Base(outputPath)+".aether-")
	if err != nil {
		return fmt.Errorf("create Omarchy theme staging directory: %w", err)
	}
	defer os.RemoveAll(staging)

	wallpaperPath, err := prepareThemeDir(staging, state)
	if err != nil {
		return err
	}
	if err := preserveThemeMedia(outputPath, staging, state.WallpaperPath == "" && len(state.AdditionalImages) == 0); err != nil {
		return err
	}
	if err := w.processOmarchyV4Templates(staging, variables, settings, state.AppOverrides, state.ExtendedColors, state.IconTheme); err != nil {
		return err
	}
	if err := appendNativeColors(filepath.Join(staging, "colors.toml"), state.NativeColors); err != nil {
		return err
	}
	if wallpaperPath != "" {
		if err := writeThemePreview(staging, wallpaperPath); err != nil {
			return err
		}
	}
	if err := omarchy.MarkManagedTheme(staging); err != nil {
		return fmt.Errorf("mark Omarchy theme as Aether-managed: %w", err)
	}
	if activateName == "" {
		return replaceThemeDir(staging, outputPath, nil)
	}

	wallpaperDest := ""
	if wallpaperPath != "" {
		wallpaperDest = filepath.Join(outputPath, "backgrounds", filepath.Base(wallpaperPath))
	}
	return omarchy.ActivateThemeWithInstall(activateName, wallpaperDest, func(activate func() error) error {
		return replaceThemeDir(staging, outputPath, activate)
	})
}

// ApplyTheme generates all theme files and applies the theme to the system.
func (w *Writer) ApplyTheme(state *ThemeState, settings Settings) (result *ApplyResult, applyErr error) {
	start := time.Now()
	var timings ApplyTimings
	defer func() {
		if result != nil {
			timings.TotalMS = milliseconds(time.Since(start))
			result.Timings = timings
		}
	}()
	applyLock.Lock()
	defer applyLock.Unlock()
	renderStart := time.Now()
	settings = settings.detectOnce()
	state, err := materializeWallpaper(state)
	if err != nil {
		log.Printf("[ApplyTheme] materializeWallpaper error: %v", err)
		return &ApplyResult{Success: false, ThemePath: platform.ThemeDir(), Error: err.Error()}, err
	}
	if err := validateIconTheme(state.IconTheme, settings.includesApp("icons")); err != nil {
		log.Printf("[ApplyTheme] validateIconTheme error: %v", err)
		return &ApplyResult{Success: false, ThemePath: platform.ThemeDir(), Error: err.Error()}, err
	}
	variables := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	if err := validateTemplateInputs(variables, state.AppOverrides); err != nil {
		log.Printf("[ApplyTheme] validateTemplateInputs error: %v", err)
		return &ApplyResult{Success: false, IsOmarchy: IsOmarchyInstalled(), ThemePath: platform.ThemeDir(), Error: err.Error()}, err
	}
	if err := RetireLegacyGTKStylesheets(); err != nil {
		log.Printf("Warning: legacy GTK stylesheet cleanup failed: %v", err)
	}

	isOmarchy := IsOmarchyInstalled()
	if isOmarchy {
		themeDir := platform.OmarchyThemeDir()
		if err := w.generateOmarchyTheme(state, settings, themeDir, "aether"); err != nil {
			log.Printf("[ApplyTheme] generateOmarchyTheme error: %v", err)
			return &ApplyResult{Success: false, IsOmarchy: true, ThemePath: themeDir, Error: err.Error()}, err
		}
		timings.RenderMS = milliseconds(time.Since(renderStart))
		return &ApplyResult{Success: true, IsOmarchy: true, ThemePath: themeDir}, nil
	}

	themeDir := platform.ThemeDir()
	if _, err := prepareThemeDir(themeDir, state); err != nil {
		log.Printf("[ApplyTheme] prepareThemeDir error: %v", err)
		return &ApplyResult{Success: false, ThemePath: themeDir, Error: err.Error()}, err
	}
	if err := w.processTemplates(variables, themeDir, settings, state.AppOverrides, state.ExtendedColors, state.IconTheme); err != nil {
		log.Printf("[ApplyTheme] processTemplates error: %v", err)
		return &ApplyResult{Success: false, ThemePath: themeDir, Error: err.Error()}, err
	}
	if err := HandleLightModeMarker(themeDir, state.LightMode); err != nil {
		wrapped := fmt.Errorf("update light mode marker: %w", err)
		log.Printf("[ApplyTheme] %v", wrapped)
		return &ApplyResult{Success: false, ThemePath: themeDir, Error: wrapped.Error()}, wrapped
	}
	if err := w.applyEditorThemes(
		themeDir,
		variables,
		state.AppOverrides,
		settings.includesApp("zed"),
		settings.includesApp("vscode"),
	); err != nil {
		log.Printf("[ApplyTheme] applyEditorThemes error: %v", err)
		return &ApplyResult{Success: false, ThemePath: themeDir, Error: err.Error()}, err
	}
	customHooks, err := template.PrepareCustomApps(themeDir, variables)
	if err != nil {
		wrapped := fmt.Errorf("process custom apps: %w", err)
		log.Printf("[ApplyTheme] %v", wrapped)
		return &ApplyResult{Success: false, ThemePath: themeDir, Error: wrapped.Error()}, wrapped
	}
	timings.RenderMS = milliseconds(time.Since(renderStart))

	winResult, err := winsys.Apply(winsys.Options{
		Variables:                 variables,
		LightMode:                 state.LightMode,
		WallpaperPath:             state.WallpaperPath,
		ThemeDir:                  themeDir,
		IncludeSystem:             settings.includesApp("system"),
		IncludeTerminal:           settings.includesApp("windows-terminal"),
		IncludeAlacritty:          settings.includesApp("alacritty"),
		IncludeNeovim:             settings.includesApp("neovim"),
		IncludeZed:                settings.includesApp("zed"),
		IncludeDiscord:            settings.includesApp("vencord") || settings.includesApp("discord"),
		IncludeObsidian:           settings.includesApp("obsidian"),
		IncludeWin11StartMenu:     settings.includesApp("win11-start-menu"),
		IncludeWin11Notifications: settings.includesApp("win11-notifications"),
		IncludeWin11Taskbar:       settings.includesApp("win11-taskbar"),
		IncludeWin11FileExplorer:  settings.includesApp("win11-file-explorer"),
		IncludeBrowser:            settings.includesApp("browser"),
		IncludeYasb:               settings.includesApp("yasb"),
		IncludeGlazeWM:            settings.includesApp("glazewm"),
		IncludeOpencode:           settings.includesApp("opencode"),
		IncludeHermes:             settings.includesApp("hermes"),
		IncludePi:                 settings.includesApp("pi"),
		IncludeClaudeCode:         settings.includesApp("claude-code"),
		IncludeJan:                settings.includesApp("jan"),
		IncludeAider:              settings.includesApp("aider"),
		IncludeWebUIApps:          settings.includesApp("webui-apps"),
		IncludeClaudeDesktop:      settings.includesApp("claude-desktop"),
		IncludeChatGPTDesktop:     settings.includesApp("chatgpt-desktop"),
		IncludeGlobalChrome:       settings.includesApp("dwm-chrome"),
		PaletteTargets:            settings.paletteTargets(),
	})
	timings.WindowsNativeMS = milliseconds(winResult.NativeTime)
	timings.TargetsMS = milliseconds(winResult.TargetTime)
	if err != nil {
		log.Printf("[ApplyTheme] windows theme application error: %v", err)
		return &ApplyResult{
			Success:   false,
			ThemePath: themeDir,
			Applied:   winResult.Applied,
			Warnings:  winResult.Warnings,
			Error:     err.Error(),
		}, err
	}
	for _, warning := range winResult.Warnings {
		log.Printf("[ApplyTheme] windows theme application warning: %s", warning)
	}

	exportStart := time.Now()
	// Publish current media, user templates and standalone exports before timers and hooks.
	if err := writeAetherCurrentState(variables, state.WallpaperPath); err != nil {
		log.Printf("[ApplyTheme] aether current state error: %v", err)
		winResult.Warnings = append(winResult.Warnings, err.Error())
	}
	// Publish the standardized live exports for third-party consumers. A failed
	// export is non-fatal: the theme has already been applied successfully.
	if err := aetherdir.WriteLiveExports(variables); err != nil {
		log.Printf("[ApplyTheme] live exports warning: %v", err)
		winResult.Warnings = append(winResult.Warnings, err.Error())
	}
	timings.TargetsMS += milliseconds(time.Since(exportStart))
	aetherHook := aetherdir.PrepareHook()
	var runHooks func(func() bool)
	if winResult.Reload != nil || len(customHooks) > 0 || aetherHook != nil {
		runHooks = func(current func() bool) {
			if winResult.Reload != nil && current() {
				winResult.Reload()
			}
			for _, hook := range customHooks {
				if !current() {
					return
				}
				if err := hook(); err != nil {
					log.Printf("[ApplyTheme] custom post-apply hook: %v", err)
				}
			}
			if aetherHook != nil && current() {
				aetherHook()
			}
		}
	}
	if winResult.Notify != nil {
		notifyStart := time.Now()
		winResult.Notify()
		timings.WindowsNativeMS += milliseconds(time.Since(notifyStart))
	}
	schedulePostApply(runHooks)

	return &ApplyResult{
		Success:   true,
		ThemePath: themeDir,
		Applied:   winResult.Applied,
		Warnings:  winResult.Warnings,
	}, nil
}

// writeAetherCurrentState publishes current media and renders user drop-in
// templates before the canonical exports are written.
func writeAetherCurrentState(vars map[string]string, wallpaperPath string) error {
	if err := aetherdir.Ensure(); err != nil {
		return err
	}

	if err := aetherdir.WriteWallpaper(wallpaperPath); err != nil {
		return fmt.Errorf("write wallpaper: %w", err)
	}

	// Seed starter templates if templates dir is empty
	if err := aetherdir.SeedStarterTemplates(); err != nil {
		log.Printf("[ApplyTheme] seed starter templates warning: %v", err)
	}

	// Render user drop-in templates
	templates, err := aetherdir.ParseUserTemplates(vars)
	if err != nil {
		return fmt.Errorf("parse user templates: %w", err)
	}
	return errors.Join(aetherdir.RenderAll(templates)...)
}

// GenerateOnly generates theme files to the specified output path without
// applying them (no symlinks, no service restarts, no omarchy activation).
func (w *Writer) GenerateOnly(state *ThemeState, settings Settings, outputPath string) error {
	state, err := materializeWallpaper(state)
	if err != nil {
		return err
	}
	if err := validateIconTheme(state.IconTheme, settings.includesApp("icons")); err != nil {
		return err
	}
	variables := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	if err := validateTemplateInputs(variables, state.AppOverrides); err != nil {
		return err
	}
	targetDir := outputPath
	if targetDir == "" {
		targetDir = platform.ThemeDir()
	}
	if err := platform.EnsureDir(targetDir); err != nil {
		return fmt.Errorf("create theme output directory: %w", err)
	}

	if _, err := prepareThemeDir(targetDir, state); err != nil {
		return err
	}

	if err := w.processTemplates(variables, targetDir, settings, state.AppOverrides, state.ExtendedColors, state.IconTheme); err != nil {
		return err
	}

	// Generate VSCode extension into the export directory
	vscodeDir := filepath.Join(targetDir, "vscode-extension")
	if settings.includesApp("vscode") || len(state.AppOverrides["vscode"]) > 0 {
		if err := w.processVSCodeExtension(vscodeDir, variables); err != nil {
			return fmt.Errorf("export VSCode extension: %w", err)
		}
	} else if err := os.RemoveAll(vscodeDir); err != nil {
		return fmt.Errorf("remove stale VSCode extension: %w", err)
	}

	if err := HandleLightModeMarker(targetDir, state.LightMode); err != nil {
		return fmt.Errorf("update light mode marker: %w", err)
	}

	log.Printf("Theme files generated to: %s", targetDir)
	return nil
}

func validateTemplateInputs(variables map[string]string, appOverrides map[string]map[string]string) error {
	for key, value := range variables {
		switch key {
		case "mode", "theme_type":
			if value != "light" && value != "dark" {
				return fmt.Errorf("template variable %q has an invalid mode", key)
			}
		default:
			if !color.IsHexColor(value) {
				return fmt.Errorf("template variable %q is not a hex color", key)
			}
		}
	}
	for app, overrides := range appOverrides {
		for key, value := range overrides {
			if key == "mode" || key == "theme_type" || !color.IsHexColor(value) {
				return fmt.Errorf("%s override %q is not a hex color", app, key)
			}
		}
	}
	return nil
}

func ensureReplaceableTheme(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect Omarchy theme: %w", err)
	}
	if !info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("Omarchy theme path is not a directory: %s", path)
	}
	if omarchy.IsManagedThemeDir(path) {
		return nil
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to replace unmanaged Omarchy theme %q", filepath.Base(path))
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Errorf("inspect Omarchy theme contents: %w", err)
	}
	if len(entries) == 0 {
		return nil
	}
	return fmt.Errorf("refusing to replace unmanaged Omarchy theme %q", filepath.Base(path))
}

// Subdirectories are user content, not flat generated backgrounds. Preserve
// them even when replacing media, without changing the old tree during staging.
func preserveThemeMedia(existing, staging string, preserveFiles bool) error {
	if _, err := os.Stat(existing); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("inspect existing theme: %w", err)
	}

	sourceBackgrounds := filepath.Join(existing, "backgrounds")
	entries, err := os.ReadDir(sourceBackgrounds)
	if err == nil {
		targetBackgrounds := filepath.Join(staging, "backgrounds")
		if err := platform.EnsureDir(targetBackgrounds); err != nil {
			return err
		}
		for _, entry := range entries {
			source := filepath.Join(sourceBackgrounds, entry.Name())
			target := filepath.Join(targetBackgrounds, entry.Name())
			if entry.IsDir() {
				if err := copyBackgroundDir(source, target); err != nil {
					return fmt.Errorf("preserve background directory %q: %w", entry.Name(), err)
				}
				continue
			}
			if !preserveFiles {
				continue
			}
			if err := platform.CopyFile(source, target); err != nil {
				return fmt.Errorf("preserve Omarchy background %q: %w", entry.Name(), err)
			}
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read existing backgrounds: %w", err)
	}
	if !preserveFiles {
		return nil
	}

	for _, name := range []string{"preview.png", "preview.jpg", "preview.jpeg", "preview.webp", "preview.gif", "preview.bmp"} {
		source := filepath.Join(existing, name)
		if _, err := os.Stat(source); err != nil {
			continue
		}
		if err := platform.CopyFile(source, filepath.Join(staging, name)); err != nil {
			return fmt.Errorf("preserve Omarchy preview: %w", err)
		}
		break
	}
	return nil
}

func copyBackgroundDir(source, target string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("background directory changed during staging: %s", source)
	}
	if err := os.Mkdir(target, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		src, dst := filepath.Join(source, entry.Name()), filepath.Join(target, entry.Name())
		switch {
		case entry.IsDir():
			err = copyBackgroundDir(src, dst)
		case entry.Type()&os.ModeSymlink != 0:
			var link string
			link, err = os.Readlink(src)
			if err == nil {
				err = os.Symlink(link, dst)
			}
		case entry.Type().IsRegular():
			err = platform.CopyFile(src, dst)
		default:
			err = fmt.Errorf("cannot preserve non-regular background entry: %s", src)
		}
		if err != nil {
			return err
		}
	}
	return os.Chmod(target, info.Mode())
}

func appendNativeColors(colorsPath string, native map[string]string) error {
	if len(native) == 0 {
		return nil
	}
	data, err := os.ReadFile(colorsPath)
	if err != nil {
		return fmt.Errorf("read generated Omarchy colors: %w", err)
	}
	keys := make([]string, 0, len(native))
	for key := range native {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var content strings.Builder
	content.Grow(len(data) + len(keys)*32)
	content.Write(data)
	if len(data) > 0 && data[len(data)-1] != '\n' {
		content.WriteByte('\n')
	}
	content.WriteByte('\n')
	content.WriteString("# Preserved native Omarchy values.\n")
	for _, key := range keys {
		fmt.Fprintf(&content, "%s = %q\n", key, native[key])
	}
	if err := platform.WriteText(colorsPath, content.String()); err != nil {
		return fmt.Errorf("write native Omarchy colors: %w", err)
	}
	return nil
}

func writeThemePreview(themeDir, wallpaper string) error {
	ext := strings.ToLower(filepath.Ext(wallpaper))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp":
	default:
		ext = ".png"
	}
	if err := platform.CopyFile(wallpaper, filepath.Join(themeDir, "preview"+ext)); err != nil {
		return fmt.Errorf("write Omarchy theme preview: %w", err)
	}
	return nil
}

// replaceThemeDir keeps the backup until activation succeeds. On failure the
// bundle is restored before the caller restores Omarchy's background selection.
func replaceThemeDir(staging, target string, activate func() error) error {
	backup := ""
	restore := func(cause error) error {
		if backup != "" {
			if err := os.Rename(backup, target); err != nil {
				return fmt.Errorf("%w; restore backup from %s: %v", cause, backup, err)
			}
		}
		return cause
	}
	if _, err := os.Lstat(target); err == nil {
		backup, err = os.MkdirTemp(filepath.Dir(target), "."+filepath.Base(target)+".backup-")
		if err != nil {
			return fmt.Errorf("reserve Omarchy theme backup: %w", err)
		}
		if err := os.RemoveAll(backup); err != nil {
			return fmt.Errorf("prepare Omarchy theme backup: %w", err)
		}
		if err := os.Rename(target, backup); err != nil {
			return fmt.Errorf("backup Omarchy theme: %w", err)
		}
		if err := ensureReplaceableTheme(backup); err != nil {
			return restore(fmt.Errorf("Omarchy theme changed during generation: %w", err))
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect Omarchy theme target: %w", err)
	}
	if err := os.Rename(staging, target); err != nil {
		return restore(fmt.Errorf("install Omarchy theme: %w", err))
	}
	if activate != nil {
		if err := activate(); err != nil {
			if rollbackErr := os.Rename(target, staging); rollbackErr != nil {
				return fmt.Errorf("%w; move failed Omarchy theme aside (backup at %s): %v", err, backup, rollbackErr)
			}
			return restore(err)
		}
	}
	if backup != "" {
		if err := os.RemoveAll(backup); err != nil {
			log.Printf("Warning: could not remove Omarchy theme backup %s: %v", backup, err)
		}
	}
	return nil
}

// processTemplates reads each template from the embedded FS, applies variable
// substitution, and writes the result to outputDir. Certain templates are
// skipped based on settings.
func (w *Writer) processTemplates(
	variables map[string]string,
	outputDir string,
	settings Settings,
	appOverrides map[string]map[string]string,
	globalOverrides map[string]string,
	iconThemes ...icontheme.Selection,
) error {
	names, err := w.templateNames()
	if err != nil {
		return fmt.Errorf("list templates: %w", err)
	}

	for _, fileName := range names {
		// Skip copy.json (config file) and the Omarchy v4-only colors template.
		if fileName == "copy.json" || fileName == "colors.v4.toml" {
			continue
		}

		outputPath := filepath.Join(outputDir, fileName)
		appName := getAppNameFromFileName(fileName)
		if appName != "colors" && !settings.includesApp(appName) && (appName == "icons" || len(appOverrides[appName]) == 0) {
			if err := os.RemoveAll(outputPath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("remove stale template %s: %w", fileName, err)
			}
			continue
		}

		if fileName == "icons.theme" {
			if err := w.writeIconTheme(outputPath, variables, appOverrides, globalOverrides, iconThemes...); err != nil {
				return err
			}
			continue
		}

		// Handle neovim.lua with custom config selection
		if fileName == "neovim.lua" && settings.SelectedNeovimConfig != "" && len(appOverrides[appName]) == 0 {
			if err := platform.WriteText(outputPath, settings.SelectedNeovimConfig); err != nil {
				return fmt.Errorf("write custom neovim.lua: %w", err)
			} else {
				log.Printf("Applied selected Neovim theme to %s", outputPath)
			}
			continue
		}

		if err := w.processTemplate(fileName, outputPath, variables, appOverrides, globalOverrides); err != nil {
			return err
		}
	}
	return nil
}

// processTemplate reads a single template, applies variable substitution
// (including per-app overrides), and writes the result.
func (w *Writer) processTemplate(
	fileName string,
	outputPath string,
	variables map[string]string,
	appOverrides map[string]map[string]string,
	globalOverrides map[string]string,
) error {
	appName := getAppNameFromFileName(fileName)
	overrides := appOverrides[appName]
	mergedVars := mergeTemplateVariables(variables, overrides, globalOverrides)
	if len(overrides) > 0 {
		log.Printf("Applied %d override(s) to %s", len(overrides), fileName)
	}

	var processed string
	if custom, found := template.ReadCustomOverride(fileName); found {
		processed = template.ProcessTemplate(custom, mergedVars)
	} else {
		var err error
		processed, err = w.renderTemplate(fileName, mergedVars)
		if err != nil {
			return fmt.Errorf("read template %s: %w", fileName, err)
		}
	}

	if err := platform.WriteText(outputPath, processed); err != nil {
		return fmt.Errorf("write processed template %s: %w", fileName, err)
	}
	return nil
}

func (w *Writer) processOmarchyV4VSCodeTheme(
	themeDir string,
	variables map[string]string,
	appOverrides map[string]map[string]string,
	globalOverrides map[string]string,
) error {
	mergedVars := mergeTemplateVariables(variables, appOverrides["vscode"], globalOverrides)
	processed, err := w.renderTemplate("vscode-extension/themes/aether-color-theme.json", mergedVars)
	if err != nil {
		return fmt.Errorf("read VSCode theme template: %w", err)
	}

	if err := platform.WriteText(filepath.Join(themeDir, "vscode-theme.json"), processed); err != nil {
		return fmt.Errorf("write processed VSCode theme: %w", err)
	}
	return nil
}

func mergeTemplateVariables(
	variables map[string]string,
	overrides map[string]string,
	globalOverrides map[string]string,
) map[string]string {
	if len(overrides) == 0 {
		return variables
	}

	merged := make(map[string]string, len(variables)+len(overrides))
	for k, v := range variables {
		merged[k] = v
	}
	for k, v := range overrides {
		merged[k] = v
	}

	// Recompute aliases and derived colors while preserving explicit pins.
	explicit := make(map[string]string, len(overrides)+len(globalOverrides))
	for k, v := range globalOverrides {
		explicit[k] = v
	}
	for k, v := range overrides {
		explicit[k] = v
	}
	template.RecomputeDerived(merged, explicit)
	return merged
}

// processVSCodeExtension recursively reads all files from the embedded
// vscode-extension directory, applies variable substitution, and writes
// them to destDir.
func (w *Writer) processVSCodeExtension(destDir string, variables map[string]string) error {
	root := path.Join(w.templatesDir, "vscode-extension")

	return fs.WalkDir(w.templatesFS, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Compute the relative path from the vscode-extension root.
		// Use path (not filepath) because embed.FS always uses forward slashes.
		rel := strings.TrimPrefix(strings.TrimPrefix(p, root), "/")
		if rel == "" {
			rel = "."
		}
		destPath := filepath.Join(destDir, filepath.FromSlash(rel))

		if d.IsDir() {
			return platform.EnsureDir(destPath)
		}

		content, err := w.renderTemplate(path.Join("vscode-extension", rel), variables)
		if err != nil {
			return err
		}

		return platform.WriteText(destPath, content)
	})
}
