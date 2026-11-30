<script lang="ts">
    import {fly} from 'svelte/transition';
    import {getPalette} from '$lib/stores/theme.svelte';
    import {gratitudeForDate} from '$lib/constants/gratitude';

    let {date, ondismiss}: {date: string; ondismiss: () => void} = $props();

    const message = $derived(gratitudeForDate(date));
    // Drawn in the active palette: background, foreground and blue accent.
    const palette = $derived(getPalette());
    const style = $derived(
        `background:${palette[0]};color:${palette[7]};border-color:${palette[4]};`
    );
</script>

<svelte:window onkeydown={e => e.key === 'Escape' && ondismiss()} />

<button
    type="button"
    class="fixed bottom-16 right-5 z-40 max-w-[360px] border-l-[3px] p-4 text-left shadow-lg"
    {style}
    transition:fly={{y: 12, duration: 180}}
    onclick={ondismiss}
    title="Dismiss (Esc)"
    aria-label="Daily gratitude note. Click or press Escape to dismiss."
>
    <span
        class="mb-1 block text-[10px] font-semibold uppercase tracking-[0.14em]"
        style="color:{palette[4]}"
    >
        Today's note
    </span>
    <span class="block text-[13px] leading-relaxed">{message}</span>
</button>
