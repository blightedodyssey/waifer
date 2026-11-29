# Waifer (Aether Windows) — AI Agent Instructions

Planning docs and session handoffs live outside this repo, in the Obsidian vault:

- **Vault rulebook (project)**: `H:/Obsidian Vault/10_Projects/Aether-Win-Clone/AGENTS.md`
- **Live session handoff**: `H:/Obsidian Vault/10_Projects/Waifer/handoff.md`
- **Archived plan/roadmap**: `H:/Obsidian Vault/40_Archives/_audit-backup-2026-11-26/Aether-Win-Clone/` (`PLAN.md`, `BUILD-ROADMAP.md`, `HANDOFF.md`)

## Mandatory Session Rules
1. **Read first**: the vault rulebook and `handoff.md` above, then this file.
2. **Handoff updates are staged**: vault project folders are human-owned. Write handoff updates to `H:/Obsidian Vault/.agentop/handoffs/Waifer/` for the user to merge, unless the user authorises a direct edit in chat.
3. **Keep repo clean**: never create or leave `PLAN.md` or `HANDOFF.md` in this repo.

## Tech Stack
- **Framework**: Wails v2 (`v2.16.0`) with WebView2 on Windows 11. `wails.exe` is at `%USERPROFILE%\go\bin\wails.exe`.
- **Backend**: Go (`go 1.25`, module `aether`), `golang.org/x/sys/windows` (Win32 syscalls & Registry), `golang.org/x/image`. Toolchain: `C:\Program Files\Go\bin\go.exe`.
- **Frontend**: Svelte 5 (Runes: `$state`, `$derived`, `$effect`, `$props`), TypeScript, Tailwind CSS v4, Vite.

## Build & Verify
- Frontend: `npm run build` in `frontend/`.
- Backend: `go test` for touched packages (e.g. `./internal/theme/ ./internal/bundle/ ./internal/scheduler/ ./internal/opencode/`) and `go vet ./...`. Do not run the legacy Linux-only suite.
- App: `wails build -platform windows/amd64` → `build\bin\waifer.exe`.

## Core Engineering Rules

### Rule 1: Wallpaper path resolution & test isolation
- Resolve the default wallpaper directory via `os.UserHomeDir()` → `filepath.Join(home, "Pictures", "Wallpapers")`; create it with `os.MkdirAll(dir, 0o755)` on startup and whenever it is resolved.
- Self-heal `wallpaperFolder` in `settings.json`: if empty, inside `AppData\Local\Temp` (e.g. leftover `TestInstallDefaultWallpapers...` paths), or missing on disk, reset it to `Pictures\Wallpapers` and save.
- Any Go test that calls `SaveSettings` or touches config/cache paths **must** set `t.Setenv("APPDATA", t.TempDir())` and `t.Setenv("LOCALAPPDATA", t.TempDir())`, so tests never overwrite the user's real settings.

### Rule 2: Strict Go-to-UI error propagation
- Never swallow errors in `ApplyTheme`, `SaveAndApplyTheme`, `ExtractColors`, or `DownloadWallpaper`.
- Critical failures return a descriptive `error` so the Wails Promise rejects and the frontend shows a clear toast.
- Per-target non-fatal warnings (optional app not installed, locked config) go into `ApplyResult.Warnings` (`[]string`), are logged in Go, and are shown in the UI toast.

### Rule 3: Windows 11 system & app sync
- **Wallpaper**: copy to `%LOCALAPPDATA%\aether\wallpapers\current.<ext>`, set `HKCU\Control Panel\Desktop` (`WallpaperStyle = "10"`, `TileWallpaper = "0"`), then `SystemParametersInfoW(SPI_SETDESKWALLPAPER, 0, pathPtr, SPIF_UPDATEINIFILE | SPIF_SENDWININICHANGE)`.
- **DWM byte order**: `ColorizationColor` / `ColorizationAfterglow` use `0xAARRGGBB` (ARGB); `AccentColor`, `AccentColorInactive`, `AccentColorMenu`, `StartColorMenu` use `0xFFBBGGRR` (ABGR / COLORREF).
- Broadcast `WM_SETTINGCHANGE` (`"ImmersiveColorSet"`, `"ImmersiveColorPrevalence"`, `"WindowMetrics"`) via `SendMessageTimeoutW` with `SMTO_ABORTIFHUNG`.
- **JSONC safety**: parse user `settings.json` files (Windows Terminal, VS Code, Cursor, Zed) with `parseJSONC`, create a `.aether-backup` before the first modification, and retry-with-backoff on write to avoid Windows Terminal file-watcher lock collisions.

### Rule 4: Omarchy Aether Libadwaita UI aesthetic
- Frameless Wails window (`Frameless: true`) with an integrated header bar (`--wails-draggable:drag` on the header, `no-drag` on interactive children), segmented pill tabs, and custom window controls.
- Dark/light surface layering via `--color-bg-primary`, `--color-bg-secondary`, `--color-bg-surface`, `--color-bg-elevated`, `--color-border`, `--color-accent`, updated live when a theme is extracted or applied.
- Bind the 12 adjustment sliders to both the 16-color palette computation and real-time CSS filters on the wallpaper preview card.
