import {beforeEach, expect, test, vi} from 'vitest';
import PaletteCopilot from '../src/lib/components/sidebar/PaletteCopilot.svelte';
import {getPalette, setPalette} from '../src/lib/stores/theme.svelte';
import {
    GenerateMoodPalette,
    GetPaletteRuntimeStatus,
    RefineMoodPalette,
} from '../wailsjs/go/main/App';
import {button, deferred, render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    GenerateMoodPalette: vi.fn(),
    GetPaletteRuntimeStatus: vi.fn(),
    RefineMoodPalette: vi.fn(),
    DownloadPaletteModel: vi.fn(),
}));

const quick = {name: 'Mood palette', palette: Array(16).fill('#121212'), extendedColors: {}};
const model = {name: 'Model palette', palette: Array(16).fill('#203020'), extendedColors: {}};

beforeEach(() => {
    vi.mocked(GetPaletteRuntimeStatus).mockResolvedValue({
        available: true, modelInstalled: true, runtimeInstalled: true, downloadSizeBytes: 0,
    });
    vi.mocked(GenerateMoodPalette).mockResolvedValue(quick);
});

async function submitPrompt(target: HTMLElement, prompt: string) {
    const input = target.querySelector('input')!;
    input.value = prompt;
    input.dispatchEvent(new Event('input', {bubbles: true}));
    await settle();
    button(target, 'Generate').click();
    await settle();
}

test('Generate previews immediately and runs Qwen on each typed description', async () => {
    const completion = deferred<typeof model>();
    vi.mocked(RefineMoodPalette).mockReturnValueOnce(completion.promise);
    const {target} = render(PaletteCopilot, {});
    await settle();

    await submitPrompt(target, 'storm over a river');
    expect(GenerateMoodPalette).toHaveBeenCalledWith('storm over a river', expect.any(Boolean));
    expect(getPalette()).toEqual(quick.palette);
    expect(RefineMoodPalette).toHaveBeenCalledWith('storm over a river', expect.any(Boolean));
    completion.resolve(model);
    await settle();
    expect(getPalette()).toEqual(model.palette);
    expect(target.textContent).toContain('Qwen · In editor');

    const other = {...model, palette: Array(16).fill('#482820')};
    vi.mocked(RefineMoodPalette).mockResolvedValueOnce(other);
    await submitPrompt(target, 'desert dusk');
    expect(RefineMoodPalette).toHaveBeenLastCalledWith('desert dusk', expect.any(Boolean));
    expect(getPalette()).toEqual(other.palette);
});

test('a model failure leaves the instant palette visible and explains the fallback', async () => {
    vi.mocked(RefineMoodPalette).mockRejectedValueOnce(new Error('model unavailable'));
    const {target} = render(PaletteCopilot, {});
    await settle();
    await submitPrompt(target, 'autumn in Kyoto');
    expect(getPalette()).toEqual(quick.palette);
    expect(target.textContent).toContain('Keeping the quick palette');
    expect(target.textContent).toContain('model unavailable');
});

test('a completed model result does not overwrite edits made while it was running', async () => {
    const completion = deferred<typeof model>();
    vi.mocked(RefineMoodPalette).mockReturnValueOnce(completion.promise);
    const {target} = render(PaletteCopilot, {});
    await settle();
    await submitPrompt(target, 'morning fog');

    const edited = Array(16).fill('#555555');
    setPalette(edited);
    completion.resolve(model);
    await settle();
    expect(getPalette()).toEqual(edited);
    button(target, 'Use refinement').click();
    expect(getPalette()).toEqual(model.palette);
});
