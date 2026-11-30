// Target catalog helpers shared by the Targets strip, Settings and onboarding.
// The catalog itself comes from the Go side (ScanSystemTargets).

export type TargetMode = 'template' | 'dwm-chrome' | 'web-extension' | 'cdp';

export interface TargetInfo {
    id: string;
    name: string;
    category: string;
    installed: boolean;
    mode: string;
    supported: boolean;
    via?: string;
    configPath?: string;
}

export const CATEGORY_ORDER = [
    'os',
    'wm',
    'terminals',
    'editors',
    'browsers',
    'harnesses',
    'apps',
] as const;

export type TargetCategory = (typeof CATEGORY_ORDER)[number];

// Short labels for the editor strip pills.
export const CATEGORY_PILL_LABELS: Record<string, string> = {
    os: 'OS',
    wm: 'WM & Bars',
    terminals: 'Terminals',
    editors: 'Editors',
    browsers: 'Browsers & Web',
    harnesses: 'Harnesses & AI',
    apps: 'Apps & Tools',
};

// Longer headings for Settings and onboarding.
export const CATEGORY_LABELS: Record<string, string> = {
    ...CATEGORY_PILL_LABELS,
    apps: 'Apps, Notes & CLI Tools',
};

export const MODE_LABELS: Record<string, string> = {
    template: 'Template',
    'dwm-chrome': 'DWM Chrome',
    'web-extension': 'Web Extension',
    cdp: 'CDP',
};

/** The settings key whose switch themes this target. */
export function controlKey(target: TargetInfo): string {
    return target.via || target.id;
}

export function groupByCategory(
    targets: readonly TargetInfo[]
): Map<string, TargetInfo[]> {
    const groups = new Map<string, TargetInfo[]>();
    for (const category of CATEGORY_ORDER) groups.set(category, []);
    for (const target of targets) {
        groups.get(target.category)?.push(target);
    }
    return groups;
}

/** Installed first, then alphabetical; keeps Settings lists scannable. */
export function sortInstalledFirst(targets: readonly TargetInfo[]): TargetInfo[] {
    return [...targets].sort(
        (a, b) =>
            Number(b.installed) - Number(a.installed) ||
            a.name.localeCompare(b.name)
    );
}

export interface CategoryCounts {
    active: number;
    installed: number;
    total: number;
}

export function categoryCounts(
    targets: readonly TargetInfo[],
    isIncluded: (key: string) => boolean
): CategoryCounts {
    let active = 0;
    let installed = 0;
    for (const target of targets) {
        if (target.installed) installed++;
        if (target.installed && target.supported && isIncluded(controlKey(target))) {
            active++;
        }
    }
    return {active, installed, total: targets.length};
}

/** Distinct switch keys for the installed, themable targets in a list. */
export function installedControlKeys(targets: readonly TargetInfo[]): string[] {
    const keys = new Set<string>();
    for (const target of targets) {
        if (target.installed && target.supported) keys.add(controlKey(target));
    }
    return [...keys];
}

/**
 * A group pill flips the whole category: when anything in it is on, it
 * turns all of it off; otherwise it turns on every installed target.
 */
export function groupToggleSelection(
    targets: readonly TargetInfo[],
    isIncluded: (key: string) => boolean
): Record<string, boolean> {
    const keys = installedControlKeys(targets);
    const anyOn = keys.some(isIncluded);
    return Object.fromEntries(keys.map(key => [key, !anyOn]));
}
