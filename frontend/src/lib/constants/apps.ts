type SpecialAppFlag = 'includeZed' | 'includeVscode' | 'includeNeovim';

// These legacy flags still drive editor-specific install steps. Keep them in
// sync with the explicit app inclusion set.
export const SPECIAL_APP_FLAGS: Record<string, SpecialAppFlag> = {
    zed: 'includeZed',
    vscode: 'includeVscode',
    neovim: 'includeNeovim',
};

export const SPECIAL_APP_KEYS = new Set(Object.keys(SPECIAL_APP_FLAGS));

// Order in which specials should appear in UI lists.
export const SPECIAL_APP_ORDER: readonly string[] = ['neovim', 'zed', 'vscode'];

export const WINDOWS_SHELL_TARGETS = [
    'system', 'browser', 'webui-apps', 'yasb', 'glazewm',
    'opencode', 'hermes', 'pi', 'claude-code', 'jan', 'aider',
] as const;

// Templates that are always written and never user-togglable. Hidden from
// the Apps sidebar and the Targets strip. colors.toml is the canonical
// machine-readable export consumed by external tools, so opting out of it
// would silently break integrations.
export const ALWAYS_INCLUDED_APPS = new Set(['colors']);

// Pretty labels for known templates. Anything not listed falls back to a
// title-cased version of the key.
const APP_LABELS: Record<string, string> = {
    zed: 'Zed',
    vscode: 'VS Code',
    neovim: 'Neovim',
    alacritty: 'Alacritty',
    btop: 'Btop',
    chromium: 'Chromium',
    colors: 'Colors (.toml)',
    foot: 'Foot',
    ghostty: 'Ghostty',
    hyprland: 'Hyprland',
    hyprlock: 'Hyprlock',
    icons: 'Icons',
    kitty: 'Kitty',
    mako: 'Mako',
    swayosd: 'SwayOSD',
    vencord: 'Vencord',
    walker: 'Walker',
    warp: 'Warp',
    waybar: 'Waybar',
    'windows-terminal': 'Windows Terminal',
    yasb: 'YASB',
    glazewm: 'GlazeWM',
    system: 'Windows System Theme',
    wofi: 'Wofi',
    zellij: 'Zellij',
    'win11-start-menu': 'Start Menu',
    'win11-notifications': 'Notifications',
    'win11-taskbar': 'Taskbar',
    'win11-file-explorer': 'File Explorer',
    browser: 'Browser',
    'webui-apps': 'WebUI Apps',
    opencode: 'OpenCode',
    hermes: 'Hermes',
    pi: 'Pi',
    'claude-code': 'Claude Code',
    jan: 'Jan',
    aider: 'Aider',
    'claude-desktop': 'Claude Desktop',
    'chatgpt-desktop': 'ChatGPT Desktop',
    'claude-web': 'Claude Web',
};

export function appLabel(key: string): string {
    return APP_LABELS[key] ?? key.charAt(0).toUpperCase() + key.slice(1);
}
