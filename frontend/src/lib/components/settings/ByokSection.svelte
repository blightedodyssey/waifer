<script lang="ts">
    import {onMount} from 'svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {getApiKey, setApiKey} from '$lib/stores/wallhaven.svelte';
    import type {copilot} from '../../../../wailsjs/go/models';

    // Tier 2: optional bring-your-own-key providers. Keys are saved only on
    // this PC (byok.json / wallhaven.json); the cloud LLM and pixel-art keys
    // never come back to the UI, only a "…last4" hint.
    let status = $state<copilot.BYOKStatus | null>(null);
    let wallhavenKey = $state('');
    let llm = $state({provider: '', baseURL: '', model: '', key: ''});
    let pixel = $state({provider: '', key: ''});

    const input =
        'border-border bg-bg-primary text-fg-primary focus:border-border-focus h-8 w-full border px-2 text-[12px] outline-none';
    const button =
        'border-border text-fg-secondary hover:text-fg-primary hover:border-border-focus h-8 shrink-0 border px-3 text-[12px]';

    async function api() {
        return import('../../../../wailsjs/go/main/App');
    }

    function load(next: copilot.BYOKStatus) {
        status = next;
        llm = {provider: next.cloudLLM.provider, baseURL: next.cloudLLM.baseURL ?? '', model: next.cloudLLM.model ?? '', key: ''};
        pixel = {provider: next.pixelArt.provider, key: ''};
    }

    onMount(async () => {
        try {
            load(await (await api()).GetBYOKStatus());
        } catch {}
    });

    async function save(target: 'cloudLLM' | 'pixelArt', clear = false) {
        const form = target === 'cloudLLM' ? llm : pixel;
        const update: Record<string, unknown> = {target, ...form};
        // Blank field keeps the stored key; Clear removes it.
        if (clear) update.key = '';
        else if (!form.key) delete update.key;
        try {
            load(await (await api()).SaveBYOK(update as unknown as copilot.BYOKUpdate));
            showToast(clear ? 'Key removed' : 'Saved on this PC');
        } catch (e: any) {
            showToast(String(e?.message || e || 'Save failed'), 6000);
        }
    }

    function saveWallhaven(clear = false) {
        setApiKey(clear ? '' : wallhavenKey.trim());
        wallhavenKey = '';
        showToast(clear ? 'Wallhaven key removed' : 'Wallhaven key saved on this PC');
    }

    const hint = (s?: copilot.KeyStatus) => (s?.hasKey ? `Key saved (${s.keyHint})` : 'No key saved');
    const wallhavenHint = $derived(getApiKey() ? `Key saved (…${getApiKey().slice(-4)})` : 'No key saved');
</script>

<details class="border-border bg-bg-secondary mt-6 border p-3">
    <summary class="text-fg-primary cursor-pointer text-[13px] font-medium">
        Optional: your own API keys
    </summary>
    <p class="text-fg-dimmed mb-3 mt-2 text-[11px]">
        Not needed for anything in Waifer. Keys are stored only on this PC and
        are sent only to the provider you pick.
    </p>

    <h3 class="text-fg-secondary mb-1 mt-3 text-[12px] font-semibold">Wallhaven API key</h3>
    <p class="text-fg-dimmed mb-1.5 text-[11px]">Unlocks your collections and higher rate limits. {wallhavenHint}.</p>
    <div class="flex gap-2">
        <input class={input} type="password" placeholder="Paste key" bind:value={wallhavenKey} autocomplete="off" />
        <button type="button" class={button} onclick={() => saveWallhaven()} disabled={!wallhavenKey.trim()}>Save</button>
        <button type="button" class={button} onclick={() => saveWallhaven(true)} disabled={!getApiKey()}>Clear</button>
    </div>

    <h3 class="text-fg-secondary mb-1 mt-4 text-[12px] font-semibold">Cloud LLM palette fallback</h3>
    <p class="text-fg-dimmed mb-1.5 text-[11px]">
        Used only when the local model can't run (e.g. low VRAM). Only your mood prompt is sent. {hint(status?.cloudLLM)}.
    </p>
    <div class="grid grid-cols-2 gap-2">
        <select class={input} bind:value={llm.provider}>
            <option value="">Off</option>
            <option value="openrouter">OpenRouter</option>
            <option value="gemini">Gemini</option>
            <option value="openai">OpenAI</option>
            <option value="custom">OpenAI-compatible (custom)</option>
        </select>
        <input class={input} placeholder="Model (optional)" bind:value={llm.model} />
        {#if llm.provider === 'custom'}
            <input class="{input} col-span-2" placeholder="https://host/v1" bind:value={llm.baseURL} />
        {/if}
        <input class="{input} col-span-2" type="password" placeholder="API key (blank keeps the saved one)" bind:value={llm.key} autocomplete="off" />
    </div>
    <div class="mt-2 flex gap-2">
        <button type="button" class={button} onclick={() => save('cloudLLM')}>Save</button>
        <button type="button" class={button} onclick={() => save('cloudLLM', true)} disabled={!status?.cloudLLM.hasKey}>Clear key</button>
    </div>

    <h3 class="text-fg-secondary mb-1 mt-4 text-[12px] font-semibold">Pixel-art generator key</h3>
    <p class="text-fg-dimmed mb-1.5 text-[11px]">
        Stored for palette-quantized pixel wallpapers (Pixellab or Retro Diffusion). {hint(status?.pixelArt)}.
    </p>
    <div class="grid grid-cols-2 gap-2">
        <select class={input} bind:value={pixel.provider}>
            <option value="">Off</option>
            <option value="pixellab">Pixellab</option>
            <option value="retro-diffusion">Retro Diffusion</option>
        </select>
        <input class={input} type="password" placeholder="API key (blank keeps the saved one)" bind:value={pixel.key} autocomplete="off" />
    </div>
    <div class="mt-2 flex gap-2">
        <button type="button" class={button} onclick={() => save('pixelArt')}>Save</button>
        <button type="button" class={button} onclick={() => save('pixelArt', true)} disabled={!status?.pixelArt.hasKey}>Clear key</button>
    </div>
</details>
