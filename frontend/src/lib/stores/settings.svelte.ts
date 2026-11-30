import type {Settings} from '$lib/types/theme';
import {SPECIAL_APP_FLAGS} from '$lib/constants/apps';

const defaults: Settings = {
    wallpaperFolder: '',
    includeZed: false,
    includeVscode: false,
    includeNeovim: false,
    selectedNeovimConfig: '',
    includedApps: {},
};

let settings = $state<Settings>({...defaults});
let settingsLoaded = $state(false);

// Load saved settings on startup
loadSettings();

// Reload when the backend changes settings.json (e.g. the MCP
// set_target_group tool). Outside the Wails webview there is no runtime.
import('../../../wailsjs/runtime/runtime')
    .then(({EventsOn}) => EventsOn('settings-changed', () => loadSettings()))
    .catch(() => {});

async function loadSettings() {
    try {
        const {GetSettings} = await import('../../../wailsjs/go/main/App');
        const saved = await GetSettings();
        let cleanedLegacySettings = false;
        if (saved && typeof saved === 'object') {
            const cleaned = {...saved};
            if ('includeGtk' in cleaned) {
                delete cleaned.includeGtk;
                cleanedLegacySettings = true;
            }
            if ('excludedApps' in cleaned) {
                delete cleaned.excludedApps;
                cleanedLegacySettings = true;
            }
            settings = {...defaults, ...cleaned};
            settings = {
                ...settings,
                includedApps: settings.includedApps ?? {},
            };
            if (
                settings.selectedNeovimConfig &&
                settings.includedApps?.neovim === undefined
            ) {
                settings = {
                    ...settings,
                    includeNeovim: true,
                    includedApps: {
                        ...(settings.includedApps ?? {}),
                        neovim: true,
                    },
                };
                cleanedLegacySettings = true;
            }
        }
        if (cleanedLegacySettings) persist();
    } catch {}
    settingsLoaded = true;
}

/** True once saved settings have been read (or failed to read). */
export function getSettingsLoaded(): boolean {
    return settingsLoaded;
}

function persist() {
    import('../../../wailsjs/go/main/App')
        .then(({SaveSettings}) => {
            SaveSettings(settings);
        })
        .catch(() => {});
}

export function getSettings(): Settings {
    return settings;
}

export function updateSettings(partial: Partial<Settings>): void {
    settings = {...settings, ...partial};
    persist();
}

export function isAppIncluded(app: string, config = settings): boolean {
    const explicit = config.includedApps?.[app];
    if (explicit !== undefined) return explicit;
    if (app === 'vencord') return config.includedApps?.discord ?? false;
    const flag = SPECIAL_APP_FLAGS[app];
    if (flag) return config[flag];
    return app === 'icons' || app === 'windows-terminal' || app === 'system';
}

export function setAppIncluded(app: string, enabled: boolean): void {
    const current = {...(settings.includedApps ?? {})};
    current[app] = enabled;

    const flag = SPECIAL_APP_FLAGS[app];
    updateSettings({
        includedApps: current,
        ...(flag ? {[flag]: enabled} : {}),
    });
}

/** Sets several targets at once with a single save. */
export function setAppsIncluded(selection: Record<string, boolean>): void {
    const current = {...(settings.includedApps ?? {}), ...selection};
    const flags: Partial<Settings> = {};
    for (const [app, enabled] of Object.entries(selection)) {
        const flag = SPECIAL_APP_FLAGS[app];
        if (flag) flags[flag] = enabled;
    }
    updateSettings({includedApps: current, ...flags});
}

export function toggleAppInclusion(app: string): void {
    setAppIncluded(app, !isAppIncluded(app));
}
