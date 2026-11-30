import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import {render, settle} from './setup';
import {
    GRATITUDE_DECK,
    gratitudeForDate,
    localDateKey,
    shouldShowDailyGratitude,
} from '../src/lib/constants/gratitude';
import {
    categoryCounts,
    groupToggleSelection,
    installedControlKeys,
    type TargetInfo,
} from '../src/lib/constants/targets';
import {
    getSettings,
    isAppIncluded,
    updateSettings,
} from '../src/lib/stores/settings.svelte';
import OnboardingModal from '../src/lib/components/onboarding/OnboardingModal.svelte';
import TargetAppsStrip from '../src/lib/components/layout/TargetAppsStrip.svelte';
import {SaveSettings} from '../wailsjs/go/main/App';

const catalog: TargetInfo[] = [
    {id: 'system', name: 'Windows System Theme', category: 'os', installed: true, mode: 'template', supported: true},
    {id: 'browser', name: 'All Browsers', category: 'browsers', installed: true, mode: 'template', supported: true},
    {id: 'chrome', name: 'Google Chrome', category: 'browsers', installed: true, mode: 'template', supported: true, via: 'browser'},
    {id: 'zen', name: 'Zen Browser', category: 'browsers', installed: true, mode: 'template', supported: false},
    {id: 'claude-web', name: 'Claude Web', category: 'browsers', installed: false, mode: 'web-extension', supported: true},
    {id: 'opencode', name: 'OpenCode', category: 'harnesses', installed: true, mode: 'template', supported: true},
    {id: 'claude-desktop', name: 'Claude Desktop', category: 'harnesses', installed: true, mode: 'dwm-chrome', supported: true},
    {id: 'goose', name: 'Goose', category: 'harnesses', installed: false, mode: 'template', supported: false},
];

vi.mock('../wailsjs/go/main/App', () => ({
    GetSettings: vi.fn().mockResolvedValue({}),
    SaveSettings: vi.fn().mockResolvedValue(undefined),
    ScanSystemTargets: vi.fn(async () => catalog),
    GetTemplateColors: vi.fn().mockResolvedValue({}),
}));
vi.mock('../src/lib/stores/platform.svelte', () => ({getIsWindows: () => true}));

// jsdom has no Web Animations; Svelte transitions only need a stub.
Element.prototype.animate ??= function () {
    return {onfinish: null, cancel() {}, finished: Promise.resolve()} as unknown as Animation;
};

beforeEach(async () => {
    await settle();
    updateSettings({includedApps: {}, onboardingCompleted: false});
    vi.mocked(SaveSettings).mockClear();
});

test('gratitude deck rotates daily without repeating on consecutive days', () => {
    expect(GRATITUDE_DECK.length).toBeGreaterThanOrEqual(30);
    expect(new Set(GRATITUDE_DECK).size).toBe(GRATITUDE_DECK.length);
    expect(GRATITUDE_DECK.some(m => m.includes('Bjarne'))).toBe(true);
    expect(gratitudeForDate('2026-11-30')).toBe(gratitudeForDate('2026-11-30'));
    const days = Array.from({length: GRATITUDE_DECK.length}, (_, i) =>
        gratitudeForDate(localDateKey(new Date(2026, 10, 1 + i)))
    );
    expect(new Set(days).size).toBe(GRATITUDE_DECK.length);
});

test('daily card shows once per local day, after onboarding, unless disabled', () => {
    expect(localDateKey(new Date(2026, 0, 5, 23, 59))).toBe('2026-01-05');
    const today = '2026-11-30';
    expect(shouldShowDailyGratitude({onboardingCompleted: false}, today)).toBe(false);
    expect(shouldShowDailyGratitude({onboardingCompleted: true}, today)).toBe(true);
    expect(
        shouldShowDailyGratitude({onboardingCompleted: true, lastDailyGratitudeDate: today}, today)
    ).toBe(false);
    expect(
        shouldShowDailyGratitude(
            {onboardingCompleted: true, lastDailyGratitudeDate: '2026-11-29'},
            today
        )
    ).toBe(true);
    expect(
        shouldShowDailyGratitude({onboardingCompleted: true, dailyGratitudeEnabled: false}, today)
    ).toBe(false);
});

test('group helpers count installed targets and toggle via shared keys', () => {
    const browsers = catalog.filter(t => t.category === 'browsers');
    expect(installedControlKeys(browsers)).toEqual(['browser']);
    const on = new Set<string>();
    expect(categoryCounts(browsers, k => on.has(k))).toEqual({active: 0, installed: 3, total: 4});
    expect(groupToggleSelection(browsers, k => on.has(k))).toEqual({browser: true});
    on.add('browser');
    // Chrome is themed through the shared browser key, so it counts as on.
    expect(categoryCounts(browsers, k => on.has(k)).active).toBe(2);
    expect(groupToggleSelection(browsers, k => on.has(k))).toEqual({browser: false});
});

test('onboarding pre-enables detected targets and saves them on confirm', async () => {
    const onclose = vi.fn();
    const {target} = render(OnboardingModal, {onclose});
    await settle();
    expect(target.textContent).toContain('Bjarne Øverli');
    expect(target.textContent).toContain('Aether');

    [...target.querySelectorAll('button')].find(b => b.textContent?.trim() === 'Next')!.click();
    flushSync();
    expect(target.textContent).toContain('DWM Chrome Only');
    expect(target.textContent).toContain('+1 detected only');

    [...target.querySelectorAll('button')].find(b => b.textContent?.includes('Save Setup'))!.click();
    await settle();
    expect(onclose).toHaveBeenCalled();
    const saved = getSettings();
    expect(saved.onboardingCompleted).toBe(true);
    expect(saved.lastDailyGratitudeDate).toBe(localDateKey());
    expect(saved.includedApps).toMatchObject({
        system: true,
        browser: true,
        opencode: true,
        'claude-desktop': true,
    });
    expect(saved.includedApps).not.toHaveProperty('goose');
    expect(saved.includedApps).not.toHaveProperty('zen');
});

test('category pill toggles the whole group and reflects per-app switches', async () => {
    const {target} = render(TargetAppsStrip, {});
    await settle();
    const pill = () =>
        [...target.querySelectorAll('button')].find(b => b.textContent?.includes('Harnesses & AI'))!;
    expect(target.querySelectorAll('button[aria-pressed]').length).toBe(7);

    updateSettings({includedApps: {opencode: true}});
    flushSync();
    expect(pill().textContent).toMatch(/1\/2/);

    pill().click(); // something is on -> group off
    flushSync();
    expect(isAppIncluded('opencode')).toBe(false);
    expect(pill().textContent).toMatch(/0\/2/);

    pill().click(); // nothing on -> every installed harness on
    flushSync();
    expect(isAppIncluded('opencode')).toBe(true);
    expect(isAppIncluded('claude-desktop')).toBe(true);
    expect(pill().textContent).toMatch(/2\/2/);
});
