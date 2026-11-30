<script lang="ts">
    import {onMount} from 'svelte';
    import {
        isAppIncluded,
        toggleAppInclusion,
        setAppsIncluded,
    } from '$lib/stores/settings.svelte';
    import {setTargetsVisible, setActiveTab} from '$lib/stores/ui.svelte';
    import {getIsWindows} from '$lib/stores/platform.svelte';
    import {getTargets, scanTargets} from '$lib/stores/targets.svelte';
    import CloseIcon from '$lib/components/shared/CloseIcon.svelte';
    import {
        SPECIAL_APP_FLAGS,
        SPECIAL_APP_ORDER,
        ALWAYS_INCLUDED_APPS,
        appLabel,
    } from '$lib/constants/apps';
    import {
        CATEGORY_ORDER,
        CATEGORY_PILL_LABELS,
        categoryCounts,
        groupByCategory,
        groupToggleSelection,
    } from '$lib/constants/targets';

    // Windows shows seven category pills over the scanned catalog; other
    // platforms keep one pill per template.
    let templateApps = $state<string[]>([]);
    let isWindows = $derived(getIsWindows());
    let groups = $derived(groupByCategory(getTargets()));

    onMount(async () => {
        scanTargets();
        try {
            const {GetTemplateColors} = await import(
                '../../../../wailsjs/go/main/App'
            );
            const all = Object.keys((await GetTemplateColors()) || {});
            const rest = all
                .filter(k => !(k in SPECIAL_APP_FLAGS) && !ALWAYS_INCLUDED_APPS.has(k))
                .sort();
            templateApps = [...SPECIAL_APP_ORDER, ...rest];
        } catch {
            templateApps = [...SPECIAL_APP_ORDER];
        }
    });

    const pillClass = (on: boolean) =>
        `h-6 border px-[9px] text-[11.5px] transition-colors duration-100 ${
            on
                ? 'bg-accent-muted border-accent text-accent'
                : 'border-border text-fg-secondary hover:text-fg-primary hover:border-border-focus'
        }`;
</script>

<div
    class="bg-bg-secondary border-border flex shrink-0 items-center gap-3 border-t px-4 py-2"
>
    <span
        class="text-fg-dimmed shrink-0 text-[10px] font-semibold uppercase tracking-[0.14em]"
        title="Apps Waifer themes on Apply"
    >
        Targets
    </span>
    <div class="flex min-w-0 flex-1 flex-wrap items-center gap-1">
        {#if isWindows}
            {#each CATEGORY_ORDER as category}
                {@const list = groups.get(category) ?? []}
                {@const counts = categoryCounts(list, key => isAppIncluded(key))}
                <button
                    type="button"
                    onclick={() =>
                        setAppsIncluded(
                            groupToggleSelection(list, key => isAppIncluded(key))
                        )}
                    oncontextmenu={e => {
                        e.preventDefault();
                        setActiveTab('settings');
                    }}
                    class={pillClass(counts.active > 0)}
                    title={`${counts.active} of ${counts.installed} installed ${CATEGORY_PILL_LABELS[category]} targets on (${counts.total} known). Click to toggle the group; right-click for per-app settings.`}
                    aria-pressed={counts.active > 0}
                    disabled={counts.installed === 0}
                >
                    {CATEGORY_PILL_LABELS[category]}
                    <span class="ml-1 tabular-nums opacity-70">
                        {counts.active}/{counts.installed}
                    </span>
                </button>
            {/each}
        {:else}
            {#each templateApps as app}
                {@const on = isAppIncluded(app)}
                <button
                    type="button"
                    onclick={() => toggleAppInclusion(app)}
                    class={pillClass(on)}
                    title={on
                        ? `${appLabel(app)} will use Waifer's template override`
                        : `${appLabel(app)} will use the default generated template unless it has color overrides`}
                    aria-pressed={on}
                >
                    {appLabel(app)}
                </button>
            {/each}
        {/if}
    </div>
    <button
        type="button"
        class="text-fg-dimmed hover:text-fg-primary hover:bg-bg-hover flex h-6 w-6 shrink-0 items-center justify-center transition-colors"
        onclick={() => setTargetsVisible(false)}
        title="Hide targets"
        aria-label="Hide targets"
    >
        <CloseIcon size="h-3.5 w-3.5" />
    </button>
</div>
