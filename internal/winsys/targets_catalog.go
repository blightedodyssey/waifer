package winsys

// targets_catalog.go is the data-driven registry of every app Waifer knows
// about. Each entry says how to detect the app (config paths, executables on
// PATH, Windows "Uninstall" display names) and how Waifer themes it. Entries
// with supported=false are detected and listed, but Waifer does not write
// anything for them yet, so the UI can say so instead of overclaiming.

// Target categories, in display order.
const (
	CategoryOS        = "os"
	CategoryWM        = "wm"
	CategoryTerminals = "terminals"
	CategoryEditors   = "editors"
	CategoryBrowsers  = "browsers"
	CategoryHarnesses = "harnesses"
	CategoryApps      = "apps"
)

// TargetCategories lists the seven categories in display order.
var TargetCategories = []string{
	CategoryOS, CategoryWM, CategoryTerminals, CategoryEditors,
	CategoryBrowsers, CategoryHarnesses, CategoryApps,
}

// Theming modes reported to the UI.
const (
	ModeTemplate     = "template"
	ModeDWMChrome    = "dwm-chrome"
	ModeWebExtension = "web-extension"
	ModeCDP          = "cdp"
)

// TargetInfo is one discovered target, as returned by ScanSystemTargets.
type TargetInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Installed bool   `json:"installed"`
	Mode      string `json:"mode"`
	// Supported is false for targets Waifer detects but does not theme yet.
	Supported bool `json:"supported"`
	// Via names the target whose switch themes this one (e.g. every
	// Chromium browser is themed by the shared "browser" target).
	Via        string `json:"via,omitempty"`
	ConfigPath string `json:"configPath,omitempty"`
}

// targetSpec is the static description of one catalog entry. Path probes use
// the tokens $APPDATA, $LOCALAPPDATA, $PROGRAMFILES, $PROGRAMFILES86 and ~.
type targetSpec struct {
	id, name, category, mode string
	supported                bool
	via                      string
	always                   bool // installed on every Windows machine
	config                   string
	paths, exes, uninstall   []string
}

func spec(id, name, category, mode string) targetSpec {
	return targetSpec{id: id, name: name, category: category, mode: mode}
}

func (s targetSpec) ok() targetSpec                 { s.supported = true; return s }
func (s targetSpec) through(via string) targetSpec  { s.via = via; s.supported = true; return s }
func (s targetSpec) everywhere() targetSpec         { s.always = true; return s }
func (s targetSpec) cfg(path string) targetSpec     { s.config = path; return s }
func (s targetSpec) at(paths ...string) targetSpec  { s.paths = paths; return s }
func (s targetSpec) bin(exes ...string) targetSpec  { s.exes = exes; return s }
func (s targetSpec) reg(names ...string) targetSpec { s.uninstall = names; return s }

const (
	tpl = ModeTemplate
	dwm = ModeDWMChrome
	web = ModeWebExtension
	cdp = ModeCDP
)

var targetCatalog = []targetSpec{
	// OS
	spec("system", "Windows System Theme", CategoryOS, tpl).ok().everywhere().cfg(`$LOCALAPPDATA\Microsoft\Windows\Themes\Waifer.theme`),
	spec("dwm-chrome", "Global DWM Window Chrome", CategoryOS, dwm).ok().everywhere(),
	spec("wallpaper", "Desktop Wallpaper", CategoryOS, tpl).through("system").everywhere(),

	// WM & Bars
	spec("glazewm", "GlazeWM", CategoryWM, tpl).ok().at(`~\.glzr\glazewm`).bin("glazewm.exe").reg("GlazeWM"),
	spec("yasb", "YASB", CategoryWM, tpl).ok().at(`~\.config\yasb`, `$APPDATA\yasb`).bin("yasb.exe").reg("YASB"),
	spec("komorebi", "komorebi", CategoryWM, tpl).at(`~\komorebi.json`, `~\.config\komorebi`).bin("komorebi.exe").reg("komorebi"),
	spec("zebar", "Zebar", CategoryWM, tpl).at(`~\.glzr\zebar`).bin("zebar.exe").reg("Zebar"),
	spec("workspacer", "Workspacer", CategoryWM, tpl).at(`~\.workspacer`, `$PROGRAMFILES\workspacer`).reg("workspacer"),
	spec("fancywm", "FancyWM", CategoryWM, tpl).at(`$LOCALAPPDATA\Packages\2203VeselinKaraganev.FancyWM_9x2ndwrcmyd2c`).reg("FancyWM"),
	spec("rainmeter", "Rainmeter", CategoryWM, tpl).ok().at(`$APPDATA\Rainmeter`).bin("Rainmeter.exe").reg("Rainmeter").cfg(`~\Documents\Rainmeter\Skins\Waifer\@Resources\colors.inc`),
	spec("seelen-ui", "Seelen UI", CategoryWM, tpl).at(`$APPDATA\com.seelen.seelen-ui`).reg("Seelen UI"),

	// Terminals
	spec("windows-terminal", "Windows Terminal", CategoryTerminals, tpl).ok().everywhere(),
	spec("alacritty", "Alacritty", CategoryTerminals, tpl).ok().at(`$APPDATA\alacritty`).bin("alacritty.exe").reg("Alacritty").cfg(`$APPDATA\alacritty\aether-colors.toml`),
	spec("wezterm", "WezTerm", CategoryTerminals, tpl).ok().at(`~\.wezterm.lua`, `~\.config\wezterm`).bin("wezterm.exe").reg("WezTerm").cfg(`~\.config\wezterm\colors\waifer.toml`),
	spec("rio", "Rio", CategoryTerminals, tpl).ok().at(`$LOCALAPPDATA\rio`).bin("rio.exe").reg("Rio").cfg(`$LOCALAPPDATA\rio\themes\waifer.toml`),
	spec("ghostty", "Ghostty", CategoryTerminals, tpl).at(`~\.config\ghostty`).bin("ghostty.exe"),
	spec("kitty", "Kitty", CategoryTerminals, tpl).at(`~\.config\kitty`).bin("kitty.exe"),
	spec("hyper", "Hyper", CategoryTerminals, tpl).at(`$APPDATA\Hyper`, `~\.hyper.js`).reg("Hyper"),
	spec("tabby", "Tabby", CategoryTerminals, tpl).at(`$APPDATA\tabby`).reg("Tabby"),
	spec("warp", "Warp", CategoryTerminals, tpl).at(`$LOCALAPPDATA\warp`).bin("warp.exe").reg("Warp"),
	spec("fluent-terminal", "Fluent Terminal", CategoryTerminals, tpl).reg("Fluent Terminal"),
	spec("mintty", "Mintty / Git Bash", CategoryTerminals, tpl).ok().at(`$PROGRAMFILES\Git\usr\bin\mintty.exe`).bin("mintty.exe").reg("Git").cfg(`$APPDATA\mintty\themes\waifer`),

	// Editors
	spec("zed", "Zed", CategoryEditors, tpl).ok().at(`$APPDATA\Zed`, `~\.config\zed`).bin("zed.exe").reg("Zed"),
	spec("vscode", "VS Code", CategoryEditors, tpl).ok().at(`$APPDATA\Code`, `~\.vscode`).bin("code.cmd").reg("Microsoft Visual Studio Code"),
	spec("cursor", "Cursor", CategoryEditors, tpl).through("vscode").at(`$APPDATA\Cursor`, `~\.cursor`).reg("Cursor"),
	spec("vscodium", "VSCodium", CategoryEditors, tpl).at(`$APPDATA\VSCodium`, `~\.vscode-oss`).bin("codium.cmd").reg("VSCodium"),
	spec("windsurf", "Windsurf", CategoryEditors, tpl).at(`$APPDATA\Windsurf`, `~\.windsurf`).reg("Windsurf"),
	spec("notepad-plus-plus", "Notepad++", CategoryEditors, tpl).ok().at(`$APPDATA\Notepad++`).bin("notepad++.exe").reg("Notepad++").cfg(`$APPDATA\Notepad++\themes\waifer.xml`),
	spec("neovim", "Neovim", CategoryEditors, tpl).ok().at(`$LOCALAPPDATA\nvim`, `~\.config\nvim`).bin("nvim.exe").reg("Neovim"),
	spec("vim", "Vim", CategoryEditors, tpl).ok().at(`~\_vimrc`, `~\vimfiles`).bin("vim.exe", "gvim.exe").reg("Vim ").cfg(`~\vimfiles\colors\waifer.vim`),
	spec("helix", "Helix", CategoryEditors, tpl).ok().at(`$APPDATA\helix`).bin("hx.exe").reg("Helix").cfg(`$APPDATA\helix\themes\waifer.toml`),
	spec("lapce", "Lapce", CategoryEditors, tpl).ok().at(`$LOCALAPPDATA\Lapce`, `$APPDATA\lapce`).bin("lapce.exe").reg("Lapce").cfg(`$LOCALAPPDATA\Lapce\themes\waifer.toml`),
	spec("sublime-text", "Sublime Text", CategoryEditors, tpl).ok().at(`$APPDATA\Sublime Text`).bin("subl.exe").reg("Sublime Text").cfg(`$APPDATA\Sublime Text\Packages\User\waifer.sublime-color-scheme`),
	spec("kate", "Kate", CategoryEditors, tpl).at(`$LOCALAPPDATA\kate`).bin("kate.exe").reg("Kate"),

	// Browsers & Web
	spec("browser", "All Browsers (shared theme)", CategoryBrowsers, tpl).ok(),
	spec("chrome", "Google Chrome", CategoryBrowsers, tpl).through("browser").at(`$LOCALAPPDATA\Google\Chrome\User Data`),
	spec("chromium", "Chromium", CategoryBrowsers, tpl).through("browser").at(`$LOCALAPPDATA\Chromium\User Data`),
	spec("ungoogled-chromium", "Ungoogled Chromium", CategoryBrowsers, tpl).through("browser").reg("Ungoogled Chromium"),
	spec("brave", "Brave", CategoryBrowsers, tpl).through("browser").at(`$LOCALAPPDATA\BraveSoftware\Brave-Browser\User Data`),
	spec("edge", "Microsoft Edge", CategoryBrowsers, tpl).through("browser").at(`$LOCALAPPDATA\Microsoft\Edge\User Data`),
	spec("vivaldi", "Vivaldi", CategoryBrowsers, tpl).through("browser").at(`$LOCALAPPDATA\Vivaldi\User Data`),
	spec("opera", "Opera", CategoryBrowsers, tpl).through("browser").at(`$APPDATA\Opera Software\Opera Stable`),
	spec("opera-gx", "Opera GX", CategoryBrowsers, tpl).through("browser").at(`$APPDATA\Opera Software\Opera GX Stable`),
	spec("arc", "Arc", CategoryBrowsers, tpl).at(`$LOCALAPPDATA\Packages\TheBrowserCompany.Arc_ttt1ap7aakyb4`).reg("Arc"),
	spec("sidekick", "Sidekick", CategoryBrowsers, tpl).at(`$LOCALAPPDATA\Sidekick`).reg("Sidekick"),
	spec("firefox", "Mozilla Firefox", CategoryBrowsers, tpl).through("browser").at(`$APPDATA\Mozilla\Firefox`),
	spec("zen", "Zen Browser", CategoryBrowsers, tpl).at(`$APPDATA\zen`).reg("Zen Browser"),
	spec("librewolf", "LibreWolf", CategoryBrowsers, tpl).at(`$APPDATA\librewolf`).reg("LibreWolf"),
	spec("floorp", "Floorp", CategoryBrowsers, tpl).at(`$APPDATA\Floorp`).reg("Floorp"),
	spec("waterfox", "Waterfox", CategoryBrowsers, tpl).at(`$APPDATA\Waterfox`).reg("Waterfox"),
	spec("tor-browser", "Tor Browser", CategoryBrowsers, tpl).at(`~\Desktop\Tor Browser`).reg("Tor Browser"),
	spec("claude-web", "Claude Web (claude.ai + PWA)", CategoryBrowsers, web).ok(),
	spec("webui-apps", "WebUI Theme Sync (extension)", CategoryBrowsers, web).ok(),

	// Harnesses & AI
	spec("opencode", "OpenCode", CategoryHarnesses, tpl).ok().at(`~\.config\opencode`).bin("opencode.exe", "opencode.cmd"),
	spec("hermes", "Hermes (CLI + Desktop)", CategoryHarnesses, tpl).ok().at(`~\.hermes`).bin("hermes.exe"),
	spec("pi", "Pi", CategoryHarnesses, tpl).ok().at(`~\.pi`).bin("pi.cmd"),
	spec("claude-code", "Claude Code", CategoryHarnesses, tpl).ok().at(`~\.claude`).bin("claude.exe", "claude.cmd"),
	spec("aider", "Aider", CategoryHarnesses, tpl).ok().at(`~\.aider.conf.yml`).bin("aider.exe"),
	spec("jan", "Jan", CategoryHarnesses, tpl).ok().at(`$APPDATA\Jan`).reg("Jan"),
	spec("goose", "Goose", CategoryHarnesses, tpl).at(`$APPDATA\Block\goose`, `~\.config\goose`).bin("goose.exe").reg("Goose"),
	spec("openhands", "OpenHands", CategoryHarnesses, tpl).at(`~\.openhands`).bin("openhands.exe"),
	spec("codex-cli", "Codex CLI", CategoryHarnesses, tpl).at(`~\.codex`).bin("codex.cmd", "codex.exe"),
	spec("gemini-cli", "Gemini CLI", CategoryHarnesses, tpl).at(`~\.gemini`).bin("gemini.cmd"),
	spec("cline", "Cline", CategoryHarnesses, tpl).at(`$APPDATA\Code\User\globalStorage\saoudrizwan.claude-dev`),
	spec("roo-code", "Roo Code", CategoryHarnesses, tpl).at(`$APPDATA\Code\User\globalStorage\rooveterinaryinc.roo-cline`),
	spec("continue", "Continue", CategoryHarnesses, tpl).at(`~\.continue`),
	spec("lm-studio", "LM Studio", CategoryHarnesses, tpl).at(`~\.lmstudio`, `$LOCALAPPDATA\Programs\LM Studio`).reg("LM Studio"),
	spec("bionic", "Bionic", CategoryHarnesses, tpl).reg("Bionic"),
	spec("anythingllm", "AnythingLLM", CategoryHarnesses, tpl).at(`$APPDATA\anythingllm-desktop`).reg("AnythingLLM"),
	spec("librechat", "LibreChat", CategoryHarnesses, tpl).at(`~\LibreChat`),
	spec("chatgpt-desktop", "ChatGPT Desktop", CategoryHarnesses, cdp).ok().at(`$LOCALAPPDATA\Microsoft\WindowsApps\chatgpt-desktop.exe`),
	spec("claude-desktop", "Claude Desktop", CategoryHarnesses, dwm).ok().at(`$LOCALAPPDATA\AnthropicClaude`, `$LOCALAPPDATA\Microsoft\WindowsApps\claude-desktop.exe`),

	// Apps, Notes & CLI Tools
	spec("obsidian", "Obsidian", CategoryApps, tpl).ok().at(`$APPDATA\obsidian`).reg("Obsidian"),
	spec("logseq", "Logseq", CategoryApps, tpl).at(`~\.logseq`).reg("Logseq"),
	spec("joplin", "Joplin", CategoryApps, tpl).ok().at(`~\.config\joplin-desktop`).reg("Joplin").cfg(`~\.config\joplin-desktop\userstyle.css`),
	spec("siyuan", "SiYuan", CategoryApps, tpl).at(`~\.siyuan`, `$APPDATA\SiYuan`).reg("SiYuan"),
	spec("appflowy", "AppFlowy", CategoryApps, tpl).at(`$APPDATA\AppFlowy`).reg("AppFlowy"),
	spec("anytype", "Anytype", CategoryApps, tpl).at(`$APPDATA\anytype`).reg("Anytype"),
	spec("zettlr", "Zettlr", CategoryApps, tpl).at(`$APPDATA\Zettlr`).reg("Zettlr"),
	spec("vencord", "Discord / Vencord", CategoryApps, tpl).ok().at(`$APPDATA\discord`, `$APPDATA\Vencord`).reg("Discord"),
	spec("vesktop", "Vesktop", CategoryApps, tpl).ok().at(`$APPDATA\Vesktop`).reg("Vesktop").cfg(`$APPDATA\Vesktop\themes\waifer.theme.css`),
	spec("armcord", "ArmCord", CategoryApps, tpl).at(`$APPDATA\ArmCord`).reg("ArmCord"),
	spec("element", "Element Desktop", CategoryApps, tpl).at(`$APPDATA\Element`).reg("Element"),
	spec("spotify", "Spotify (Spicetify)", CategoryApps, tpl).ok().at(`$APPDATA\spicetify`).bin("spicetify.exe").cfg(`$APPDATA\spicetify\Themes\Waifer\color.ini`),
	spec("qbittorrent", "qBittorrent", CategoryApps, tpl).at(`$APPDATA\qBittorrent`).reg("qBittorrent"),
	spec("mpv", "mpv", CategoryApps, tpl).at(`$APPDATA\mpv`).bin("mpv.exe"),
	spec("btop", "Btop", CategoryApps, tpl).bin("btop.exe", "btop4win.exe"),
	spec("bottom", "Bottom (btm)", CategoryApps, tpl).at(`$APPDATA\bottom`).bin("btm.exe"),
	spec("starship", "Starship", CategoryApps, tpl).at(`~\.config\starship.toml`).bin("starship.exe"),
	spec("oh-my-posh", "Oh My Posh", CategoryApps, tpl).bin("oh-my-posh.exe").reg("Oh My Posh"),
	spec("lazygit", "Lazygit", CategoryApps, tpl).at(`$APPDATA\lazygit`, `$LOCALAPPDATA\lazygit`).bin("lazygit.exe"),
	spec("yazi", "Yazi", CategoryApps, tpl).ok().at(`$APPDATA\yazi\config`).bin("yazi.exe").cfg(`$APPDATA\yazi\config\theme.toml`),
	spec("fastfetch", "Fastfetch", CategoryApps, tpl).at(`~\.config\fastfetch`).bin("fastfetch.exe"),
}

// CatalogTargets returns every known target with installed=false; the
// Windows scanner fills in presence.
func CatalogTargets() []TargetInfo {
	out := make([]TargetInfo, 0, len(targetCatalog))
	for _, s := range targetCatalog {
		out = append(out, s.info(false))
	}
	return out
}

func (s targetSpec) info(installed bool) TargetInfo {
	return TargetInfo{
		ID: s.id, Name: s.name, Category: s.category, Mode: s.mode,
		Supported: s.supported, Via: s.via, Installed: installed || s.always,
		ConfigPath: s.config,
	}
}
