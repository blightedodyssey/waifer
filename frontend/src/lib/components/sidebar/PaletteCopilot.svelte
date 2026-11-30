<script lang="ts">
    import {onMount, untrack} from 'svelte';
    import Segmented from '$lib/components/shared/Segmented.svelte';
    import {
        getLightMode,
        getThemeRevision,
        setPalette,
        setExtendedColors,
        setNativeColors,
        setLightMode,
    } from '$lib/stores/theme.svelte';
    import {setLiveApply} from '$lib/stores/ui.svelte';
    import {
        GenerateMoodPalette,
        RefineMoodPalette,
        GetPaletteRuntimeStatus,
        DownloadPaletteModel,
    } from '../../../../wailsjs/go/main/App';

    type Palette = Awaited<ReturnType<typeof GenerateMoodPalette>>;
    const modes = [
        {value: 'dark', label: 'Dark'},
        {value: 'light', label: 'Light'},
    ] as const;
    const suggestions = ['Violet and gold', 'Nord', 'Muted cyberpunk'];

    let prompt = $state('');
    let mode = $state<'dark' | 'light'>(untrack(getLightMode) ? 'light' : 'dark');
    let preview = $state<Palette | null>(null);
    let previewSource = $state<'quick' | 'qwen'>('quick');
    let refinement = $state<Palette | null>(null);
    let runtime = $state<Awaited<ReturnType<typeof GetPaletteRuntimeStatus>> | null>(null);
    let working = $state<'generate' | 'refine' | 'download' | ''>('');
    let message = $state('');
    let mounted = false;

    onMount(() => {
        mounted = true;
        void GetPaletteRuntimeStatus().then(value => (runtime = value)).catch(() => {});
        return () => { mounted = false; };
    });

    function usePalette(result: Palette, source: typeof previewSource) {
        setLiveApply(false);
        setPalette(result.palette);
        setExtendedColors(result.extendedColors ?? {});
        setNativeColors({});
        setLightMode(mode === 'light');
        preview = result;
        previewSource = source;
        refinement = null;
        message = '';
    }

    async function generate(source: 'prompt' | 'preset' | 'refine') {
        const description = prompt.trim();
        if (!description || working) return;
        working = source === 'refine' ? 'refine' : 'generate';
        message = '';
        let quickPreview = false;
        try {
            const light = mode === 'light';
            if (source !== 'refine') {
                const quick = await GenerateMoodPalette(description, light);
                if (!mounted) return;
                usePalette(quick, 'quick');
                quickPreview = true;
            }
            if (source === 'preset' || !runtime?.available) return;

            const revision = getThemeRevision();
            const result = await RefineMoodPalette(description, light);
            if (!mounted) return;
            if (source === 'refine' || revision !== getThemeRevision()) {
                refinement = result;
            } else {
                usePalette(result, 'qwen');
            }
        } catch (error) {
            const detail = error instanceof Error ? error.message : String(error);
            message = quickPreview ? 'Keeping the quick palette. ' + detail : detail;
        } finally {
            working = '';
        }
    }

    async function installModel() {
        working = 'download';
        message = '';
        try {
            runtime = await DownloadPaletteModel();
            message = 'Local model ready';
        } catch (error) {
            message = error instanceof Error ? error.message : String(error);
        } finally {
            working = '';
        }
    }
</script>

<section class="border-border flex flex-col gap-3 border-b px-4 py-3.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
        <span class="text-fg-primary text-[12px] font-semibold">Palette Copilot</span>
        <Segmented options={modes} value={mode} onchange={value => {
            if (!working) {
                mode = value;
                refinement = null;
            }
        }} label="Copilot palette mode" />
    </div>
    <form class="flex gap-1.5" onsubmit={event => {
        event.preventDefault();
        void generate('prompt');
    }}>
        <input
            class="border-border bg-bg-primary text-fg-primary placeholder:text-fg-dimmed focus:border-accent min-w-0 flex-1 border px-2 py-1.5 text-[12px] outline-none"
            aria-label="Describe a palette or mood"
            placeholder="Describe a palette or mood…"
            maxlength="240"
            bind:value={prompt}
            disabled={!!working}
            oninput={() => (refinement = null)}
        />
        <button class="bg-accent text-accent-fg px-2.5 text-[11px] font-semibold disabled:opacity-50" disabled={!prompt.trim() || !!working}>
            {working === 'generate' ? '…' : 'Generate'}
        </button>
    </form>
    <div class="flex flex-wrap gap-1">
        {#each suggestions as suggestion}
            <button
                type="button"
                class="border-border text-fg-dimmed hover:border-accent hover:text-accent rounded-full border px-2 py-0.5 text-[10px] disabled:opacity-50"
                disabled={!!working}
                onclick={() => {
                    prompt = suggestion;
                    void generate('preset');
                }}
            >{suggestion}</button>
        {/each}
    </div>
    {#if preview}
        <div class="flex flex-col gap-1.5">
            <div class="border-border flex h-3 overflow-hidden rounded-sm border" aria-hidden="true">
                {#each preview.palette as swatch}
                    <span class="flex-1" style:background-color={swatch}></span>
                {/each}
            </div>
            <span class="text-fg-dimmed text-[10px]" role="status">
                {previewSource === 'qwen' ? 'Qwen' : preview.name === 'Mood palette' ? 'Quick palette' : preview.name} · In editor
            </span>
        </div>
    {/if}
    {#if working === 'generate' && runtime?.available}
        <p class="text-fg-secondary text-[11px]" role="status">Qwen is reading your prompt…</p>
    {/if}
    {#if refinement}
        <div class="border-border flex items-center gap-2 border p-1.5">
            <div class="flex h-3 min-w-0 flex-1 overflow-hidden" aria-hidden="true">
                {#each refinement.palette as swatch}
                    <span class="flex-1" style:background-color={swatch}></span>
                {/each}
            </div>
            <button class="text-accent text-[11px] font-medium" type="button" onclick={() => refinement && usePalette(refinement, 'qwen')}>Use refinement</button>
        </div>
    {:else if runtime?.available && prompt.trim()}
        <button class="text-accent self-start text-[11px] disabled:opacity-50" type="button" disabled={!!working} onclick={() => void generate('refine')}>
            {working === 'refine' ? 'Refining locally…' : 'Refine with local model'}
        </button>
    {:else if runtime && runtime.downloadSizeBytes > 0}
        <button class="text-fg-secondary hover:text-accent self-start text-[11px] disabled:opacity-50" type="button" disabled={!!working} onclick={installModel}>
            {working === 'download' ? 'Installing local model…' : `Install local model (${Math.ceil(runtime.downloadSizeBytes / 1_000_000)} MB)`}
        </button>
    {/if}
    {#if message}
        <p class="text-fg-secondary break-words text-[11px]" role="status">{message}</p>
    {/if}
</section>
