<script lang="ts">
    import {onMount} from 'svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {setWallpaperPath} from '$lib/stores/theme.svelte';
    import Switch from '$lib/components/shared/Switch.svelte';
    import type {sources} from '../../../../wailsjs/go/models';

    // Tier 1: keyless feeds. Each stays off (and offline) until switched on;
    // switching on syncs it at once.
    let feeds = $state<sources.Status[]>([]);
    let busy = $state<Record<string, boolean>>({});

    async function api() {
        return import('../../../../wailsjs/go/main/App');
    }

    onMount(async () => {
        try {
            feeds = (await (await api()).ListSourceFeeds()) ?? [];
        } catch {}
    });

    function replace(next: sources.Status) {
        feeds = feeds.map(f => (f.id === next.id ? next : f));
    }

    async function run(id: string, action: () => Promise<sources.Status>) {
        busy = {...busy, [id]: true};
        try {
            const next = await action();
            replace(next);
            if (next.error) showToast(`${next.name}: ${next.error}`, 6000);
        } catch (e: any) {
            showToast('Feed update failed: ' + (e?.message || e || ''), 6000);
        } finally {
            busy = {...busy, [id]: false};
        }
    }

    const toggle = (id: string, on: boolean) =>
        run(id, async () => (await api()).SetSourceFeedEnabled(id, on));
    const sync = (id: string) =>
        run(id, async () => (await api()).SyncSourceFeed(id));

    async function useWallpaper(item: sources.Item) {
        if (!item.id || !item.url) return;
        try {
            const path = await (await api()).DownloadWallhaven(item.id, item.url);
            setWallpaperPath(path);
            showToast('Wallpaper downloaded — click Extract to build a palette');
        } catch (e: any) {
            showToast('Download failed: ' + (e?.message || e || ''), 6000);
        }
    }

    const when = (ms?: number) => (ms ? new Date(ms).toLocaleTimeString() : '');
</script>

<section aria-labelledby="sources-heading" class="mt-9">
    <h2
        id="sources-heading"
        class="text-fg-dimmed mb-2.5 text-[10px] font-semibold uppercase tracking-[0.14em]"
    >
        Sources · Keyless feeds
    </h2>
    <p class="text-fg-secondary mb-4 text-[12px]">
        Waifer works offline by default, with the built-in local palette model.
        These optional feeds need no account or key. Each stays off, and makes
        no network requests, until you switch it on.
    </p>
    <div class="grid gap-2">
        {#each feeds as feed (feed.id)}
            <div class="border-border bg-bg-secondary border p-3">
                <div class="flex items-center gap-2">
                    <span class="text-fg-primary text-[13px] font-medium">{feed.name}</span>
                    {#if feed.local}
                        <span class="border-border text-fg-dimmed border px-1.5 py-px text-[10px] uppercase tracking-[0.08em]">Local only</span>
                    {/if}
                    <span class="ml-auto"></span>
                    {#if feed.enabled}
                        <button
                            type="button"
                            class="text-fg-secondary hover:text-fg-primary h-6 px-2 text-[11.5px] disabled:opacity-60"
                            onclick={() => sync(feed.id)}
                            disabled={busy[feed.id]}
                        >
                            {busy[feed.id] ? 'Syncing…' : 'Sync now'}
                        </button>
                    {/if}
                    <Switch
                        checked={feed.enabled}
                        onchange={v => toggle(feed.id, v)}
                        label={feed.name}
                        disabled={busy[feed.id]}
                    />
                </div>
                <p class="text-fg-dimmed mt-1 text-[11px]">
                    {feed.description} Contacts: {feed.hosts.join(', ')}.
                </p>
                {#if feed.enabled && (feed.detail || feed.error)}
                    <p class="mt-1.5 text-[11px] {feed.error ? 'text-warning' : 'text-fg-secondary'}">
                        {feed.error || feed.detail}{feed.lastSync ? ` · ${when(feed.lastSync)}` : ''}
                    </p>
                {/if}
                {#if feed.enabled && feed.items?.length}
                    {#if feed.id === 'wallhaven-public'}
                        <div class="mt-2 grid grid-cols-6 gap-1">
                            {#each feed.items.slice(0, 12) as item (item.id)}
                                <button
                                    type="button"
                                    class="aspect-video overflow-hidden"
                                    title="Use this wallpaper"
                                    onclick={() => useWallpaper(item)}
                                >
                                    <img src={item.thumb} alt={item.title} class="h-full w-full object-cover" loading="lazy" />
                                </button>
                            {/each}
                        </div>
                    {:else if feed.id === 'color-harmony'}
                        <div class="mt-2 grid gap-1">
                            {#each feed.items as item (item.id)}
                                <div class="flex items-center gap-2 text-[11px]">
                                    <span class="text-fg-dimmed w-20">{item.title}</span>
                                    {#each item.colors ?? [] as c}
                                        <button
                                            type="button"
                                            class="border-border h-5 w-5 border"
                                            style="background:{c}"
                                            title="Copy {c}"
                                            onclick={() => navigator.clipboard?.writeText(c)}
                                        ></button>
                                    {/each}
                                </div>
                            {/each}
                        </div>
                    {:else if feed.id === 'github-packs'}
                        <p class="text-fg-dimmed mt-1.5 text-[11px]">
                            {feed.items.slice(0, 8).map(i => i.title.split(' / ').pop()).join(' · ')}{feed.items.length > 8 ? ' …' : ''}
                            — browse them in the GitHub tab.
                        </p>
                    {/if}
                {/if}
            </div>
        {/each}
    </div>
</section>
