<script lang="ts">
    import {onMount} from 'svelte';
    import {
        getSettings,
        updateSettings,
        isAppIncluded,
        setAppIncluded,
        setAppsIncluded,
    } from '$lib/stores/settings.svelte';
    import {setOnboardingOpen} from '$lib/stores/ui.svelte';
    import {
        getTargets,
        getTargetsScanning,
        scanTargets,
    } from '$lib/stores/targets.svelte';
    import Switch from '$lib/components/shared/Switch.svelte';
    import {
        CATEGORY_ORDER,
        CATEGORY_LABELS,
        MODE_LABELS,
        categoryCounts,
        controlKey,
        groupByCategory,
        installedControlKeys,
        sortInstalledFirst,
        type TargetInfo,
    } from '$lib/constants/targets';

    let showUninstalled = $state(false);
    let groups = $derived(groupByCategory(getTargets()));
    let viaNames = $derived(
        Object.fromEntries(getTargets().map(t => [t.id, t.name]))
    );

    onMount(() => {
        scanTargets();
    });

    function visible(list: TargetInfo[]): TargetInfo[] {
        const sorted = sortInstalledFirst(list);
        return showUninstalled ? sorted : sorted.filter(t => t.installed);
    }

    function selectAllInstalled() {
        const keys = installedControlKeys(getTargets());
        setAppsIncluded(Object.fromEntries(keys.map(k => [k, true])));
    }

    const badge =
        'border-border text-fg-dimmed border px-1.5 py-px text-[10px] uppercase tracking-[0.08em]';
</script>

<section aria-labelledby="app-targets-heading" class="mt-9">
    <h2
        id="app-targets-heading"
        class="text-fg-dimmed mb-2.5 text-[10px] font-semibold uppercase tracking-[0.14em]"
    >
        App targets
    </h2>
    <p class="text-fg-secondary mb-4 text-[12px]">
        Choose which apps Waifer updates when you apply a theme. Installed
        apps are listed first. Existing config files are backed up to
        <code>.waifer.bak</code> before Waifer first changes them.
    </p>
    <div class="mb-4 flex flex-wrap items-center gap-2">
        <button
            type="button"
            class="bg-accent text-accent-fg hover:bg-accent-hover h-8 px-3.5 text-[12px] font-semibold transition-colors"
            onclick={selectAllInstalled}
        >
            Select All Installed
        </button>
        <button
            type="button"
            class="border-border text-fg-secondary hover:text-fg-primary hover:border-border-focus h-8 border px-3.5 text-[12px] transition-colors disabled:opacity-60"
            onclick={() => setOnboardingOpen(true)}
            disabled={getTargetsScanning()}
        >
            Re-run Setup Scan
        </button>
        <label class="text-fg-secondary ml-auto flex items-center gap-2 text-[12px]">
            Show Uninstalled
            <Switch
                checked={showUninstalled}
                onchange={v => (showUninstalled = v)}
                label="Show Uninstalled"
                size="sm"
            />
        </label>
    </div>
    <div class="border-border bg-bg-secondary mb-6 flex items-center justify-between border p-3">
        <div>
            <span class="text-fg-primary text-[13px] font-medium">Daily Gratitude Card</span>
            <p class="text-fg-dimmed text-[11px]">
                A short thank-you note the first time you open Waifer each day.
            </p>
        </div>
        <Switch
            checked={getSettings().dailyGratitudeEnabled !== false}
            onchange={v => updateSettings({dailyGratitudeEnabled: v})}
            label="Daily Gratitude Card"
        />
    </div>

    {#each CATEGORY_ORDER as category}
        {@const list = groups.get(category) ?? []}
        {@const shown = visible(list)}
        {@const counts = categoryCounts(list, key => isAppIncluded(key))}
        <h3 class="text-fg-secondary mb-2 mt-5 flex items-baseline gap-2 text-[12px] font-semibold">
            {CATEGORY_LABELS[category]}
            <span class="text-fg-dimmed text-[11px] font-normal tabular-nums">
                {counts.active} on · {counts.installed} installed · {counts.total} known
            </span>
        </h3>
        {#if shown.length === 0}
            <p class="text-fg-dimmed text-[11px]">
                Nothing detected. Turn on Show Uninstalled to see every supported app.
            </p>
        {/if}
        <div class="grid gap-1.5">
            {#each shown as target (target.id)}
                {@const key = controlKey(target)}
                <div
                    class="border-border bg-bg-secondary flex items-center gap-2 border px-3 py-2 {target.installed
                        ? ''
                        : 'opacity-60'}"
                    title={target.configPath || ''}
                >
                    <span class="text-fg-primary text-[13px] font-medium">{target.name}</span>
                    <span class={badge}>{MODE_LABELS[target.mode] ?? target.mode}</span>
                    {#if !target.supported}
                        <span class={badge}>Detected only</span>
                    {:else if target.via}
                        <span class={badge}>via {viaNames[target.via] ?? target.via}</span>
                    {/if}
                    {#if !target.installed}
                        <span class="text-fg-dimmed text-[11px]">not installed</span>
                    {/if}
                    <span class="ml-auto"></span>
                    {#if target.supported}
                        <Switch
                            checked={isAppIncluded(key)}
                            onchange={v => setAppIncluded(key, v)}
                            label={target.name}
                            size="sm"
                        />
                    {/if}
                </div>
            {/each}
        </div>
    {/each}
</section>
