<script lang="ts">
    import {onMount} from 'svelte';
    import {fade} from 'svelte/transition';
    import {
        getSettings,
        updateSettings,
        setAppsIncluded,
    } from '$lib/stores/settings.svelte';
    import {
        getTargets,
        getTargetsScanning,
        scanTargets,
    } from '$lib/stores/targets.svelte';
    import {
        CATEGORY_ORDER,
        CATEGORY_LABELS,
        controlKey,
        groupByCategory,
        type TargetInfo,
    } from '$lib/constants/targets';
    import {localDateKey} from '$lib/constants/gratitude';

    let {onclose}: {onclose: () => void} = $props();

    let step = $state<1 | 2>(1);
    let selection = $state<Record<string, boolean>>({});
    let groups = $derived(groupByCategory(getTargets()));

    const MODE_TAGS: Record<string, string> = {
        'dwm-chrome': 'DWM Chrome Only',
        'web-extension': 'Web Extension',
        cdp: 'CDP',
    };

    onMount(() => {
        // Scan while the welcome card is read; it takes well under a second.
        scanTargets(true).then(targets => {
            const saved = getSettings().includedApps ?? {};
            const next: Record<string, boolean> = {};
            for (const t of targets) {
                if (!t.installed || !t.supported) continue;
                const key = controlKey(t);
                next[key] = saved[key] ?? true;
            }
            selection = next;
        });
    });

    function themable(list: TargetInfo[]) {
        const seen = new Set<string>();
        return list.filter(t => {
            if (!t.installed || !t.supported) return false;
            const key = controlKey(t);
            if (t.via && seen.has(key)) return false;
            seen.add(key);
            return true;
        });
    }

    function finish(save: boolean) {
        if (save) setAppsIncluded(selection);
        // Today's gratitude note is folded into the welcome, so the daily
        // card starts tomorrow.
        updateSettings({
            onboardingCompleted: true,
            lastDailyGratitudeDate: localDateKey(),
        });
        onclose();
    }

    function onKeydown(e: KeyboardEvent) {
        if (e.key === 'Escape') finish(false);
    }

    const chip = (on: boolean) =>
        `border px-2 py-0.5 text-[11.5px] transition-colors ${
            on
                ? 'bg-accent-muted border-accent text-accent'
                : 'border-border text-fg-secondary hover:border-border-focus'
        }`;
</script>

<svelte:window onkeydown={onKeydown} />

<div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/60"
    transition:fade={{duration: 120}}
    role="dialog"
    aria-modal="true"
    aria-labelledby="onboarding-title"
>
    <div
        class="bg-bg-secondary border-border text-fg-primary flex max-h-[85vh] w-[min(640px,92vw)] flex-col border p-6"
    >
        {#if step === 1}
            <p class="text-accent mb-1 text-[10px] font-semibold uppercase tracking-[0.14em]">
                Welcome
            </p>
            <h2 id="onboarding-title" class="mb-3 text-[18px] font-semibold">
                Thank you for trying Waifer
            </h2>
            <p class="text-fg-secondary mb-3 text-[13px] leading-relaxed">
                Waifer turns your wallpaper into one cohesive theme for Windows
                and the apps you use every day.
            </p>
            <p class="text-fg-secondary mb-5 text-[13px] leading-relaxed">
                It exists thanks to <strong class="text-fg-primary">Bjarne Øverli (bjarneo)</strong>,
                who created <strong class="text-fg-primary">Aether</strong>
                (<span class="text-fg-dimmed">github.com/omacom/aether</span>) for
                <strong class="text-fg-primary">Omarchy</strong>. His vision, and
                the Omarchy community's care for beautiful desktops, inspired
                everything here. Thank you, Bjarne.
            </p>
            <p class="text-fg-dimmed mb-5 text-[12px]" aria-live="polite">
                {getTargetsScanning()
                    ? 'Looking for installed apps on this PC…'
                    : `Found ${getTargets().filter(t => t.installed).length} installed apps.`}
            </p>
            <div class="mt-auto flex justify-end gap-2">
                <button
                    type="button"
                    class="border-border text-fg-secondary hover:text-fg-primary h-8 border px-3.5 text-[12px]"
                    onclick={() => finish(false)}
                >
                    Skip
                </button>
                <button
                    type="button"
                    class="bg-accent text-accent-fg hover:bg-accent-hover h-8 px-3.5 text-[12px] font-semibold disabled:opacity-60"
                    onclick={() => (step = 2)}
                    disabled={getTargetsScanning()}
                >
                    Next
                </button>
            </div>
        {:else}
            <h2 id="onboarding-title" class="mb-1 text-[16px] font-semibold">
                Your setup
            </h2>
            <p class="text-fg-secondary mb-4 text-[12px]">
                Detected apps are on by default. Click one to leave it out. You
                can change any of this later in Settings.
            </p>
            <div class="min-h-0 flex-1 overflow-y-auto pr-1">
                {#each CATEGORY_ORDER as category}
                    {@const list = groups.get(category) ?? []}
                    {@const items = themable(list)}
                    {@const detectedOnly = list.filter(t => t.installed && !t.supported).length}
                    <div class="mb-3">
                        <h3 class="text-fg-dimmed mb-1.5 text-[10px] font-semibold uppercase tracking-[0.14em]">
                            {CATEGORY_LABELS[category]}
                            <span class="tabular-nums">· {items.length}</span>
                        </h3>
                        <div class="flex flex-wrap gap-1">
                            {#each items as t (t.id)}
                                {@const key = controlKey(t)}
                                <button
                                    type="button"
                                    class={chip(selection[key] ?? false)}
                                    aria-pressed={selection[key] ?? false}
                                    onclick={() => (selection = {...selection, [key]: !selection[key]})}
                                >
                                    {t.name}
                                    {#if MODE_TAGS[t.mode]}
                                        <span class="ml-1 opacity-70">· {MODE_TAGS[t.mode]}</span>
                                    {/if}
                                </button>
                            {:else}
                                <span class="text-fg-dimmed text-[11.5px]">Nothing detected</span>
                            {/each}
                            {#if detectedOnly > 0}
                                <span
                                    class="text-fg-dimmed self-center text-[11px]"
                                    title="Detected, but Waifer can't theme these yet"
                                >
                                    +{detectedOnly} detected only
                                </span>
                            {/if}
                        </div>
                    </div>
                {/each}
            </div>
            <div class="mt-4 flex justify-end gap-2">
                <button
                    type="button"
                    class="border-border text-fg-secondary hover:text-fg-primary h-8 border px-3.5 text-[12px]"
                    onclick={() => finish(false)}
                >
                    Skip
                </button>
                <button
                    type="button"
                    class="bg-accent text-accent-fg hover:bg-accent-hover h-8 px-3.5 text-[12px] font-semibold"
                    onclick={() => finish(true)}
                >
                    Save Setup & Enter Waifer
                </button>
            </div>
        {/if}
    </div>
</div>
