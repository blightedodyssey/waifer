# Aether Atomic Reverse-Engineering Differential Audit

**Scope:** `aether-omarchy-ref` (Linux/Omarchy original) vs. `waifer` (Windows 11 port).
**Method:** Read-only forensic pass. No source modified. Findings written incrementally per pass.
**Source of truth for upstream:** `H:\Projects\aether-omarchy-ref` (+ `aether-4.33.0.zip`).
**Date:** 2026-12-04

> Status legend used in Pass 2: `[EXCEEDED]` · `[PARITY]` · `[STUBBED / PARTIAL]` · `[MISSING]`

---

## PASS 1 — Upstream `aether-omarchy-ref` Atomic Inventory

### 1. Color Extraction & Palette Math

**Pipeline entry:** `extraction.ExtractColors(path, lightMode, mode)` (`internal/extraction/extractor.go`).
Steps: validate mode → cache key (path+mtime+mode, MD5, `CacheVersion=12`) → `ExtractDominantColors` → require ≥8 colors → `normalizeCounts` (coverage shares) → `GeneratePaletteByMode` → `NormalizeBrightness` → save cache.

**Pixel sampling** (`pixel_sampler.go`):
- Decode via `wallpaper.DecodeImage`; downscale to fit `ImageScaleSize=400` preserving aspect.
- Resample with **CatmullRom** (4×4 cubic) — deliberately preserves local contrast so small vivid features survive.
- Sample up to `MaxPixelsToSample=50000` (step = total/50000), skip alpha<128.

**Dominant color quantization** (`median_cut.go`):
- RGB→OKLab per pixel; `boostChromaticPixels` duplicates pixels above `ChromaBoostThreshold=0.04` with a **linear ramp** (1 extra copy at threshold → `ChromaBoostMaxExtra=3` extra at +`ChromaBoostRampChroma=0.16`).
- Median-cut in OKLab: split bucket with largest **perceptual volume** (`L*1.2` weighting on lightness axis) at median; `DominantColorsToExtract=48` buckets; average in OKLab; sort by pixel count desc; uppercase hex.

**Color math** (`internal/color/`):
- `convert.go`: hex↔RGB↔HSL; `HexToRGBString` (`r,g,b`), `HexToRGBSpaceString` (`r g b` for KDL), `HexToRGBA`.
- `oklab.go`: full sRGB↔linear↔OKLab (M1/M2 spec matrices), OKLab↔OKLCH polar, `OKLabDistance` (ΔE).
- `accessibility.go`: WCAG 2.0 relative luminance + `ContrastRatio` (1–21).
- `adjust.go`: **12-step adjustment pipeline, order is critical** — HueShift → Temperature(target 30 warm/210 cool) → Tint(300 magenta/120 green) → Vibrance → Saturation → Brightness → Shadows(L<30) → Highlights(L>70) → BlackPoint → WhitePoint → Contrast → Gamma. `DefaultAdjustments{Gamma:1.0}`.
- `darken_lighten.go`: `DarkenRGB` (×pct/100), `LightenRGB` (blend→white).
- `gradient.go`: `GenerateGradient` (16-step linear RGB); `GeneratePaletteFromColor` (hue→ANSI slot mapping, bright variants +10 L / ×1.1 S).
- `yaru.go`: `HexToYaruTheme` hue→Yaru icon variant (red/wartybrown/yellow/olive/sage/prussiangreen/blue/purple/magenta).
- `validate.go`: `IsHexColor` (3/6-digit).

**Semantic token names** (`template/variables.go` `ColorRoles` + `semanticOrder`):
`background, foreground, black, red, green, yellow, blue, magenta, cyan, white, bright_black…bright_white` (ANSI 0–15), plus `accent, cursor, selection_foreground, selection_background`. Derived: `bg, fg, dark_bg(×75), darker_bg(×50), lighter_bg(+10), dark_fg, light_fg, bright_fg, muted(=bright_black), orange(lighten red+15), brown(darken orange 60), selection`, `mode/theme_type`, `color0–15` aliases.

**Mode generators** (`palette_*.go`), dispatched by `GeneratePaletteByMode`:
- **normal** → auto-detect: `isMonochromeWeighted` (coverage floor `MonoChromaticCoverageFloor=0.06`, hue-cluster magnitude `0.85`) → monochrome vs chromatic.
- **chromatic** (`palette_chromatic.go`): image-derived bg/fg (coverage-biased `BackgroundDominanceWeight=0.6`), `synthesizeBgIfTooMid`, optimal ANSI assignment, `normalizeChromaticAccents` (folds unsupported/gray accents into supported hue clusters, chroma to `salientChroma*0.85` clamped `[0.05,0.16]`, ΔE `0.05` distinctness).
- **monochrome** (`palette_monochrome.go`): tint detection (`MinMeaningfulTintChroma=0.008`), grayscale vs tinted; `foldHueIntoArc` (`AutoMonoArcDeg=46`, `ExplicitMonoArcDeg=28`); `monoAccentRamp` with guaranteed `MonoAccentMinLStep=0.072`; `ensureMonoHeadroom`.
- **analogous / pastel / colorful / muted / bright / material(HSL) / high-contrast / duotone** (`palette_modes.go`, `palette_practical.go`).
- **color-theory schemes** (`palette_schemes.go`): complementary / triadic / split-complementary / tetradic.
- **moods** (`palette_moods.go`): fire, ocean, forest, earthtone, neon, sunset, vaporwave, midnight, aurora (each a `moodSpec` with bg/fg OKLCH + ansi anchor/chroma band/stagger).

**Finalization** (`finalizePalette`): slot8=comment color (`generateCommentColor`, contrast `MinCommentContrast=3.0`), 9–14=`GenerateBrightVersion`, 15=bright of 7; enforce `MinContrastRatio=4.5` AA via `boostContrastAgainstBg`. `NormalizeBrightness` re-checks AA. Contrast thresholds: AA 4.5, AAA 7.0, fg/bg 7.0.

**Caching** (`cache.go`): `~/.cache/aether/color-cache/<md5>.json`, `{palette,timestamp,version}`; per-mode version suffix (`monochromatic v5`, `normal v6`); multi-image key hashes sorted (path,mtime) list.

### 2. Template Engine & Config Generation

**Engine** (`template/engine.go`): `ProcessTemplate` → per-key `ReplaceVariable`. Placeholder variants:
- `{key}` → value
- `{key.strip}` → value without `#`
- `{key.rgb}` → `r,g,b`
- `{key.rgbs}` → `r g b` (KDL/Zellij)
- `{key.rgba}` / `{key.rgba:0.5}` → `rgba(r, g, b, a)`
- `{key.yaru}` → Yaru icon theme name
- `ExtractVariableNames` regex `\{(\w+)(?:\.\w+(?::[^}]*)?)?\}`.

**Embedded templates** (`templates/`, `//go:embed all:templates`), with app-name map (`writer.go templateAppNameMap`):
`alacritty.toml, aether.zed.json, btop.theme, chromium.theme (={accent.rgb}), colors.toml, colors.v4.toml, foot.ini, ghostty.conf, hyprland.conf (rgb({blue.strip})), hyprlock.conf, icons.theme (={magenta.yaru}), kitty.conf, mako.ini, neovim.lua, swayosd.css, vencord.theme.css, vscode.json, vscode-extension/{package.json,themes/aether-color-theme.json}, walker.css, warp.yaml, waybar.css, wofi.css, zellij.kdl`.

**Atomic write strategy** (`platform/fileutil.go` `writeFileAtomic`): write to random `.aether-<hex>.tmp` in same dir with `O_CREATE|O_EXCL`, `Sync()`, `Chmod` to preserve perms, then `os.Rename` over target (atomic replace). Preserves destination symlinks (writes referent), refuses non-regular. `WriteJSON` = MarshalIndent + newline + atomic. `CopyFile` = atomic copy preserving src perms.

**Per-app overrides:** `AppOverrides map[app]map[role]hex`; `mergeTemplateVariables` recomputes derived vars while preserving explicit pins (`RecomputeDerived`). Global overrides (ExtendedColors) also pins. `validateTemplateInputs` rejects non-hex.

**Custom apps** (`template/custom_apps.go`): scans `~/.config/aether/custom/<app>/{config.json,template,post-apply.sh}`; writes `themeDir/<app>-<template>`, creates dest symlink, runs `post-apply.sh` async (bash). `ReadCustomOverride` lets a custom file replace any built-in template by filename.

**VSCode extension:** `processVSCodeExtension` walks `templates/vscode-extension/`, substitutes `{key}` only, writes to `~/.vscode/extensions/local.theme-aether-1.0.0` (or export dir).

### 3. Live Reload & OS Hook Pipeline

**Omarchy is the Linux "OS hook".** When `omarchy` CLI present (`runtime.GOOS=="linux"` + `CommandExists`):
- `generateOmarchyTheme` stages a full theme dir (colors.v4.toml→colors.toml + v4 app files + backgrounds + preview + native colors + `.aether-managed` marker) then `replaceThemeDir` (backup→rename→activate→rollback-on-fail).
- `ActivateThemeWithInstall`: snapshots current background (SHA256) to `DataDir/background-recovery`, runs `omarchy theme bg set` + `omarchy theme set` (with `OMARCHY_THEME_SKIP_BACKGROUND=1`), restores previous background on failure.
- `rememberPreviousTheme` / `RevertTheme` (fallback `tokyo-night`) for undo of Omarchy theme.
- `SetBackground` = `omarchy theme bg set` (wallpaper-only change).
- `MarkManagedTheme`/`IsManagedThemeDir` (`.aether-managed` marker or "Generated by Aether" in colors.toml) so Aether only replaces its own themes.

**Standalone (no Omarchy):** `ApplyTheme` writes to `platform.ThemeDir()` (`~/.config/aether/theme`) + editor themes + custom apps + `light.mode` marker. **No daemon reload** — relies on each app's own file watcher / symlink.

**Theme watcher** (`theme/watcher.go`): polls `colors.toml` (omarchy current → aether theme) every **2s**, emits Wails `theme-colors-changed` event with parsed color map (bridges colorN↔semantic). This is the inbound "OS changed theme" signal.

**IPC server** (`ipc/`): Unix domain socket `~/.config/aether/aether.sock` (+ `.pid`), JSON line protocol. Commands: `status, extract, set-color, set-palette, adjust, set-mode, apply, toggle-light-mode, load-blueprint, apply-blueprint, list-blueprints, set-wallpaper, get-variables, pending-import`. `main.go` routes bare CLI subcommands to a running instance via `cli.RunIPC`. Emits `ipc-state-changed` Wails event after mutations.

**Other hooks:** `platform.EnsureURLHandler` registers `aether://` via xdg-mime (Linux). `SetupOverlayWindow` injects Hyprland windowrules via `hyprctl` (float/pin/no-anim/border0/fullscreen). `IsNvidiaWayland` sets `WEBKIT_DISABLE_COMPOSITING_MODE=1`. Legacy GTK stylesheet retirement (`legacy_gtk.go`) with marker `Aether Theme with Sharp Corners (Hyprland-inspired)`, backup+symlink-safe.

### 4. UI & Workflow Micro-Details

**Keyboard shortcuts** (`App.svelte` via `utils/keyboard.ts`, combo = ctrl/shift/alt+key; ignored in inputs except Escape):
- `Ctrl+Z` undo · `Ctrl+Shift+Z` redo · `Ctrl+Enter` apply · `Ctrl+J` save theme as new · `Ctrl+S` (toast: use Blueprints tab)
- `Shift+C` copy hex from active picker · `Shift+V` paste hex into active swatch (validates, routes to app-override / extended / palette)
- `Ctrl +/- / 0` zoom · `Ctrl+B` sidebar · `Ctrl+K` / `Shift+?` keymap · `Ctrl+P` command palette · `Esc` closes topmost overlay (palette→eyedropper→picker→keymap).

**Undo/redo:** `HistoryManager` (Go, cap 50, deep-copy) + frontend `history.svelte.ts`. Pushed on load/apply/import/reset.

**Preview states:** `PreviewExtractColors` (non-mutating per-mode thumbnails, cached); eyedropper via in-image canvas sampling (`mapEventToSource` object-cover/contain math); 800px `GetPreview` for slider; local/github preview lightboxes with prev/next.

**Presets/favorites/persistence:** Blueprints (`blueprint.Service`, JSON in `BlueprintDir`), Favorites (`favorites.json`), tags (`tags.json`), settings (`settings.json`, wallpaperFolder self-heal), wallhaven config, recent colors, card size, UI store. `favexport` zips favorites (background, progress events).

**Wallpaper↔theme sync:** `WallpaperBlur` derives a blurred variant (`CreateBlurredVariant`→`BlurDir`), keeps `OriginalWallpaperPath`; both copied into theme `backgrounds/` for cycler. `ApplyWallpaperOnly` changes bg without touching theme. Default wallpapers embedded (`assets/default-wallpapers/*.jpg`) installed to `<wallpaperFolder>/Aether` without overwrite.

**First-run / seeded state:** `newSeededState` = default Catppuccin palette, no wallpaper → empty editor walkthrough. `--tab` flag focuses a tab; pending `aether://` import loaded at startup.

**IPC "live edit" mirror:** `SyncState` (debounced) mirrors frontend editor state into Go so `aether status` reflects live edits pre-apply.

---

## PASS 2 — `waifer` Parity & Stub Detection

Waifer **retains the entire upstream Go core** (`internal/color`, `internal/extraction`, `internal/template`, `internal/theme` writer + omarchy, `internal/blueprint`, `favorites`, `wallhaven`, `wallpaper`, `icontheme`, `update`) and **adds a large native Windows layer** (`internal/winsys`, `internal/browsers`, `internal/harnesses`, `internal/opencode`, `internal/copilot`, `internal/repackager`, `internal/snapshot`, `internal/scheduler`, `internal/tray`, `internal/aetherdir`, `internal/sources`, `cmd/waifer-webui`). The Linux app templates were replaced by a data-driven target catalog (90+ targets, 7 categories) rendered through `aetherdir` + `winsys`.

### 2.1 Color Extraction & Palette Math

| Upstream behavior | Waifer status |
|---|---|
| OKLab median-cut, CatmullRom sampling, chroma boost, 48 buckets | `[PARITY]` — `internal/extraction/*` byte-for-byte near-identical |
| All 23 modes (normal/auto, mono, chromatic, analogous, pastel, colorful, muted, bright, material, complementary/triadic/split/tetradic, 9 moods, high-contrast, duotone) | `[PARITY]` — every `palette_*.go` present |
| 12-step adjustment pipeline, OKLab/OKLCH/HSL/contrast math | `[PARITY]` — `internal/color/*` present; **+`semantic.go`** (new semantic-role resolver) `[EXCEEDED]` |
| WCAG AA/AAA contrast clamping, `NormalizeBrightness`, comment color | `[PARITY]` |
| Color cache (md5, CacheVersion, per-mode suffix) | `[PARITY]` — `cache.go` present |
| Multi-image blended extraction | `[PARITY]` — `extractor_multi.go` present |
| Yaru icon hue mapping | `[PARITY]` retained (used by icon-theme export) |

### 2.2 Template Engine & Config Generation

| Upstream behavior | Waifer status |
|---|---|
| `{key}` / `.strip` / `.rgb` / `.rgbs` / `.rgba[:a]` / `.yaru` placeholders | `[PARITY]` — `template/engine.go` present |
| Atomic write (temp `O_EXCL` + Sync + Rename) | `[EXCEEDED]` — same, **plus** `FilesEqual` short-circuit + `WriteGeneratedText` (no forced flush) |
| Per-app overrides + `RecomputeDerived` pin preservation | `[PARITY]` |
| Custom apps (`~/.config/aether/custom/<app>/{config.json,template,post-apply.sh}`) | `[PARITY]` — `custom_apps.go` present; post-apply reimagined as Windows `on-apply.ps1/.bat` (`aetherdir/hooks.go`) `[EXCEEDED]` |
| Embedded Linux app templates (foot/kitty/hyprland/mako/waybar/wofi/walker/swayosd/warp/btop/chromium/hyprlock/ghostty) | `[EXCEEDED]` via replacement — not shipped as files; rendered natively per-target by `winsys` palette renderer + `aetherdir` starter templates (`.tpl` with `// target:` headers) |
| VSCode extension generation | `[PARITY]` — `processVSCodeExtension` + `applier_vscode.go` (expanded) |
| Omarchy v4 theme bundle generation (colors.v4.toml, backgrounds, preview, `.aether-managed`) | `[PARITY]` — full `generateOmarchyTheme`/`replaceThemeDir` retained (for export/cross-platform) |

### 2.3 Live Reload & OS Hook Pipeline

| Upstream behavior | Waifer native counterpart | Status |
|---|---|---|
| Omarchy CLI activation + background snapshot/restore | `internal/omarchy/*` retained; Windows uses `winsys` + `snapshot` | `[EXCEEDED]` |
| `omarchy theme bg set` wallpaper-only | `winsys/wallpaper_windows.go` + `SystemParametersInfoW` | `[EXCEEDED]` |
| Hyprland `hyprctl` overlay windowrules | N/A on Windows; GlazeWM/YASB/Windhawk native theming | `[EXCEEDED]` |
| Theme watcher 2s colors.toml poll → `theme-colors-changed` | `theme/watcher.go` retained | `[PARITY]` |
| IPC Unix socket + CLI routing | Named-pipe IPC (`ipc/socketpath_windows.go`, `alive_windows.go` using `OpenProcess`/`WaitForSingleObject`) | `[EXCEEDED]` |
| `aether://` URL handler (xdg-mime) | **Not registered on Windows** — `platform/protocol.go` still `runtime.GOOS!="linux"→nil`; `waifer://` is parsed (`cli/url_handler.go`) but never wired to `HKCU\Software\Classes` | `[MISSING]` / `[STUBBED]` |
| Legacy GTK stylesheet retirement | `theme/legacy_gtk.go` retained (Linux path) | `[PARITY]` |
| — (no upstream) DWM accent/border, light-dark, `SetSysColors`, `WM_SETTINGCHANGE` broadcasts | `winsys/system_windows.go`, `registry_values.go`, `dwm_windows.go` | `[EXCEEDED]` |
| — (no upstream) Flicker-free WM/bar reload | `winsys/glazewm_windows.go` (in-place v3 `window_effects`/`gaps` block replace, preserves keybindings), `yasb_windows.go` | `[EXCEEDED]` |
| — (no upstream) Browser live theming | `internal/browsers/*` (Chromium policy, Firefox, WebUI extension), `winsys/cdp.go` | `[EXCEEDED]` |
| — (no upstream) Snapshot/rollback (5-deep, manifest, path-safe) | `internal/snapshot/snapshot.go` | `[EXCEEDED]` |
| — (no upstream) Versioned apply queue + timing | `theme/apply_pipeline.go` | `[EXCEEDED]` |

### 2.4 UI & Workflow Micro-Details

| Upstream behavior | Waifer status |
|---|---|
| Keyboard shortcuts (Ctrl+Z/Y/Enter/J, Shift+C/V, zoom, Ctrl+B/K/P, Esc) | `[PARITY]` — frontend retained (`App.svelte`, `keyboard.ts`) |
| Undo/redo (Go `HistoryManager` cap 50 + frontend store) | `[PARITY]` |
| Preview states (per-mode cached thumbs, eyedropper canvas, 800px preview, lightboxes) | `[PARITY]` (WebView2 instead of webkit2gtk) |
| Blueprints / favorites / tags / settings / wallhaven / recent colors | `[PARITY]` — all services present |
| Favorites zip export (background + progress events) | `[PARITY]` — `favexport` present |
| Wallpaper↔theme sync + blurred variant + default wallpapers | `[PARITY]` — `wallpaper_variant.go`, `default_wallpapers.go` present |
| First-run seeded state, `--tab`, pending `aether://` import at startup | `[PARITY]` — pending import present; deep-link **registration** missing on Windows |
| `SyncState` live-edit mirror for IPC status | `[PARITY]` |
| — (no upstream) System tray, MCP stdio server, headless `--theme/--wallpaper/--list`, local palette LLM (llama.cpp), repackager, scheduler | `[EXCEEDED]` |

### 2.5 Pass 2 verdict

- **Overwhelmingly `[EXCEEDED]`/`[PARITY]`:** the port did not merely translate — it re-architected the "apply to desktop" layer into a native Windows subsystem far beyond upstream.
- **The only true `[MISSING]`/`[STUBBED]` gap:** the `waifer://` (and legacy `aether://`) **URL-scheme registration** is Linux-only; Windows has the handler code but no OS registration, so browser deep-links to import/apply themes silently do nothing.
- **Minor `[STUBBED]` candidates to verify in Pass 3:** any palette target marked `supported=false` in `targets_catalog.go` (detected-but-not-themed by design — the UI discloses this, so not a regression), and the retained-but-Linux-only `legacy_gtk`/`omarchy` paths (harmless dead code on Windows).

---

## PASS 3 — Native Windows 11 Integration Blueprint

> Most of the upstream "OS hook" surface is **already implemented natively** in `internal/winsys`. For those, this section documents the exact mechanism (grounded in the code) and notes refinements. The **one true gap** — `waifer://` scheme registration — gets a concrete implementation blueprint.

### 3.1 OS & Window Chrome — *already native; one gap to fill*

**Already implemented (`winsys/registry_values.go`, `system_windows.go`, `dwm_windows.go`):**
- **Registry transaction (atomic):** all shell values built as a `[]registryValue` slice and committed together via `writeThemeRegistry` — personalization (`AppsUseLightTheme`, `SystemUsesLightTheme`, `EnableTransparency`, `ColorPrevalence`), DWM accent, Control Panel colors, and the 32-byte Explorer `AccentPalette`.
- **DWM byte order (critical):** `ColorizationColor`/`ColorizationAfterglow` = `0xAARRGGBB` (`argbColor`, alpha `0xC4`); `AccentColor`/`AccentColorInactive`/`AccentColorMenu`/`StartColorMenu` = `0xFFBBGGRR` (`abgrColor` / COLORREF). Inactive title bars blend accent 35% toward background so unfocused windows recede.
- **Broadcast:** `notifyColorChange()` → `SendMessageTimeoutW(HWND_BROADCAST, WM_SETTINGCHANGE, 0, area, SMTO_ABORTIFHUNG, 25ms)` for `ImmersiveColorSet`, `ImmersiveColorPrevalence`, `WindowMetrics`, `WindowsThemeElement`; `notifyThemeChange()` for `Theme`. `SetSysColors` (COLOR_HIGHLIGHT/HIGHLIGHTTEXT/HOTLIGHT) repaints legacy Win32 controls. No Explorer restart.
- **Native titlebar/border injection:** `dwm_windows.go` (`ModeDWMChrome`) + `IncludeGlobalChrome` paints caption/border on every captioned window.

**GAP — `waifer://` URL-scheme registration (`[MISSING]`).** `platform.EnsureURLHandler` no-ops on non-Linux. Native Windows fix (new `protocol_windows.go`):
```
HKCU\Software\Classes\waifer\shell\open\command  (default) = "<quoted exe>" --handle-url "%1"
HKCU\Software\Classes\waifer\URL Protocol        (default) = ""            ; marks it a URL protocol
HKCU\Software\Classes\waifer\DefaultIcon         (default) = "<exe>,0"
; optional: HKCU\Software\Classes\waifer\Capabilities\URLHandler = "waifer"
```
Write via `golang.org/x/sys/windows/registry` (`reg.CreateKey`, `SetValueEx`). Register at `startup` (replace the current no-op call) and on `upgrade`. Also register the legacy `aether://` scheme for back-compat. This is the single highest-value missing wire.

### 3.2 Window Manager & Bar — *already native (flicker-free)*

**GlazeWM (`glazewm_windows.go`):** edits only Waifer-owned blocks (`window_effects.focused_window/other_windows.border.color`, `gaps`) in `%USERPROFILE%\.glzr\glazewm\config.yaml` via `replaceTopLevelBlock` (line-range replace, preserves keybindings/gaps/window_rules, preserves CRLF + trailing newline, idempotent via managed `# waifer:` comments). v3 gap schema emitted as quoted `"3px"` (v3.10+ enum requirement); v2 `focused_border_color`/`inner_gaps` silently ignored → handled. `.aether-backup` created once. Atomic `writeFileAtomic`. **No process kill, no focus loss** — GlazeWM hot-reloads its own config.
**YASB (`yasb_windows.go`):** rewrites `config.yaml`/`styles.css` colors in place, atomic.
**Refinement:** after writing GlazeWM config, optionally `glazewm` command (`wm command ...`) is unnecessary and avoided — the daemon watches the file. Keep it that way to avoid flicker.

### 3.3 Browsers — *already native (multiple strategies)*

- **Chromium family (Chrome/Edge/Brave/Vivaldi/Opera/Chromium):** `internal/browsers` + `winsys` write `BrowserThemeColor` (and related) under `Software\Policies\<vendor>` (`registry_values.go` policy keys) → frame matches the palette accent/background without a high-contrast override. PWA/extension path in `chromium_pwa.go`.
- **Firefox (+ Zen/LibreWolf/Floorp/Waterfox):** `internal/browsers/firefox.go` + `winsys/firefox.go` inject a `userChrome.css`/manifest into the profile.
- **WebUI extension (`internal/browsers/webui.go`, `winsys` WebUI target, `ModeWebExtension`):** generates a tiny theme extension whose manifest/CSS pins the new-tab/background to the **main desktop background color**, explicitly avoiding `prefers-contrast`/high-contrast overrides. `claude-web` uses the same path.
- **Refinement:** ensure the injected CSS uses the exact `background`/`surface` tokens (not a darkened approximation) so the browser chrome blends with the wallpaper; keep the existing policy path as primary (no extension install friction).

### 3.4 Terminals & Editors — *already native*

- **Windows Terminal (`terminal_windows.go`):** single-writer of `settings.json`; parses JSONC, `.aether-backup` once, `terminalMu` serializes read-modify-write, **profile-safety guards** (`ErrTerminalProfilesMissing/Empty/AllHidden`) refuse writes that would hide all profiles; upserts the `Waifer` scheme + theme, sets `profiles.defaults.colorScheme`, strips per-profile overrides (honors `colorSchemeLocked`). File-watcher auto-reloads — no restart.
- **Alacritty / WezTerm / Rio / Mintty / Kitty / Ghostty / Warp:** palette rendered to each app's config path (`targets_catalog.go` `cfg(...)`, `aetherdir` `.tpl` starters).
- **OpenCode / Hermes / Pi / Claude Code / Jan / Aider:** `internal/harnesses/*` + `internal/opencode/injector.go` (v2 template) + `winsys/opencode_theme_windows.go` write each harness's theme file; OpenCode hot-reloads.
- **Obsidian (`obsidian_windows.go`):** writes `<vault>\.obsidian\snippets\aether.css` (+ graph snippet), enables via `appearance.json` `enabledCssSnippets`; atomic; **CSS hot-reload** is native to Obsidian. `restoreObsidianTheme` removes snippets on clear.
- **VS Code / Cursor / VSCodium / Windsurf / Zed / Neovim / Vim / Helix / Lapce / Sublime / Notepad++:** template-rendered per target.

### 3.5 Atomic File Ops & Rollback — *already native (exceeds upstream)*

- **Atomic replace:** `platform.writeAtomic` = sibling `.aether-<hex>.tmp` (`O_CREATE|O_EXCL`) → `Sync` → `os.Rename` (→ `MoveFileEx` with `MOVEFILE_REPLACE_EXISTING` on Windows). `FilesEqual` short-circuits unchanged writes (preserves mtime/metadata); `WriteGeneratedText` skips forced flush for reproducible exports.
- **Snapshot/rollback (`internal/snapshot`):** `Capture` copies the fixed known-target set (YASB/GlazeWM/Windhawk `.reg` exports) into `%LOCALAPPDATA%\Waifer\snapshots\<id>` with a `manifest.json`; 5-deep retention (`prune`); `Rollback` validates every manifest path against the known-target list (`relForPath`, `safeRel`, canonical compare) before an atomic `atomicWrite` — a tampered manifest cannot overwrite arbitrary files. Registry-backed Windhawk styler mods are recorded for audit (can't be file-copied).
- **Omarchy bundle rollback:** `replaceThemeDir` backup→rename→activate→rollback retained.
- **Refinement (optional):** extend snapshot coverage to the full `allTargets()` set as new palette targets are added, and expose a "Rollback last apply" UI action wired to `snapshot.Rollback(id)`.

---

## PASS 4 — Prioritized Implementation Roadmap

Ranked for slice-by-slice execution. Because the port already exceeds upstream on nearly every axis, this roadmap is short and targeted — the audit's value is the **single real gap** plus a few hardening items, not a large build list.

### Tier 1 — High Impact / Quick Win
- [ ] **Register `waifer://` (and legacy `aether://`) URL scheme on Windows.** New `internal/platform/protocol_windows.go` writing `HKCU\Software\Classes\waifer\...` (`shell\open\command` = `"<exe>" --handle-url "%1"`, `URL Protocol` empty value, `DefaultIcon`). Call from `startup` (replace the current Linux-only no-op) and from `upgrade`. *Closes the only `[MISSING]` behavior; makes browser "apply this theme" links work.* (Pass 3.1)
- [ ] **Wire `Main`/`SingleInstance` deep-link handoff.** When a `waifer://` link is opened while Waifer is closed, the `--handle-url` path already stages a pending import (`loadPendingImport`) — verify the registered command routes through it and surfaces the confirm dialog (silent=false). (Pass 2.4/3.1)
- [ ] **Expose "Rollback last apply" in the UI** wired to `snapshot.Rollback(latest.ID)`; show the 5-deep snapshot list from `snapshot.List()`. *Turns the existing (exceeded) snapshot engine into a user-facing undo.* (Pass 3.5)

### Tier 2 — Hardening / Parity Cleanup
- [ ] **Audit `supported=false` catalog targets** (komorebi, zebar, workspacer, fancywm, seelen-ui, ghostty/kitty/warp, arc, sidekick, zen/librewolf/floorp/waterfox/tor, goose/openhands/codex/gemini/cline/roo/continue/lm-studio/bionic/anythingllm/librechat, logseq/siyuan/appflowy/anytype/zettlr, armcord/element/qbittorrent/mpv/btop/bottom/starship/oh-my-posh/lazygit/fastfetch). For each, either ship a renderer or keep the honest "detected, not themed" UI label. Prioritize the popular ones (ghostty, kitty, warp, zen, lm-studio, btop, starship). (Pass 2.5)
- [ ] **Extend `snapshot.allTargets()`** to cover every newly-rendered palette target so rollback is complete. (Pass 3.5)
- [ ] **Browser CSS token exactness:** confirm WebUI/Firefox injected CSS uses the exact `background`/`surface` hex (not a darkened blend) and never emits `prefers-contrast: more` overrides. (Pass 3.3)
- [ ] **Dead-code note (no action):** retained Linux-only `legacy_gtk.go`, omarchy activation, and `IsNvidiaWayland` paths are inert on Windows; leave for cross-platform export parity.

### Tier 3 — Deep Native OS Integration (already strong; polish only)
- [ ] **Global DWM chrome** (`IncludeGlobalChrome`, `dwm_windows.go`) — already paints caption/border on all captioned windows; verify it skips Waifer's own frameless window and elevated/UWP windows cleanly. (Pass 3.1)
- [ ] **GlazeWM/YASB focus preservation** — already flicker-free (in-place block replace, no process restart); no change unless a new WM is added. (Pass 3.2)
- [ ] **Terminal JSONC lock resilience** — already has `terminalMu` + `.aether-backup` + profile-safety; optionally add retry-with-backoff on `os.Rename` if the Windows Terminal watcher holds the file (per AGENTS.md Rule 3). (Pass 3.4)
- [ ] **Per-monitor / HDR / high-contrast awareness** — optional future: read `HKCU\...\Themes\Personalize` high-contrast state and skip accent injection when `HighContrast` is active, so Waifer never fights an OS high-contrast override. (Pass 3.3)

### Definition of done
- `waifer://apply?...` links apply a theme from a cold start (Tier 1).
- One-click rollback restores the previous YASB/GlazeWM/Windhawk state (Tier 1).
- Every *themed* target either renders or is honestly labeled (Tier 2).
- No source in `aether-omarchy-ref` or `waifer` modified by this audit (this document only).

---

*End of audit. Four passes complete: upstream inventory → parity/stub classification → native Windows blueprint → prioritized roadmap.*