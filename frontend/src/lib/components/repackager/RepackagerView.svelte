<script lang="ts">
    import {onMount, tick} from 'svelte';
    import {
        DeletePackagedApp,
        LaunchPackagedApp,
        ListPackagedApps,
        OpenPackagedAppFolder,
        OpenPackagedAppsFolder,
        PackageWebUI,
        PickWebUIIcon,
        RebuildPackagedApp,
    } from '../../../../wailsjs/go/main/App';
    import {EventsOn} from '../../../../wailsjs/runtime/runtime';
    import {isAppIncluded, setAppIncluded} from '$lib/stores/settings.svelte';
    import {showToast} from '$lib/stores/ui.svelte';

    type PackagedApp = Awaited<ReturnType<typeof ListPackagedApps>>[number];
    const inputClass = 'border-border bg-bg-primary text-fg-primary placeholder:text-fg-dimmed focus:border-accent w-full rounded-md border px-3 py-2 outline-none';
    const actionClass = 'border-border hover:border-accent hover:text-accent rounded-md border px-2.5 py-1.5 text-[11px] disabled:opacity-50';
    let name = $state('');
    let url = $state('');
    let command = $state('');
    let args = $state('');
    let workDir = $state('');
    let iconPath = $state('');
    let desktopShortcut = $state(false);
    let apps = $state<PackagedApp[]>([]);
    let loading = $state(true);
    let busy = $state('');
    let confirmRemoval = $state('');
    let error = $state('');
    let log = $state<string[]>([]);
    let logPanel = $state<HTMLDivElement>();
    let liveTheme = $derived(isAppIncluded('webui-apps'));

    onMount(() => {
        const unsubscribe = EventsOn('repackager:log', async (line: string) => {
            log = [...log.slice(-79), line];
            await tick();
            if (logPanel) logPanel.scrollTop = logPanel.scrollHeight;
        });
        void refresh().catch(reportError).finally(() => (loading = false));
        return unsubscribe;
    });

    function reportError(value: unknown) {
        error = value instanceof Error ? value.message : String(value);
    }

    async function refresh() {
        apps = await ListPackagedApps() ?? [];
    }

    async function run(label: string, action: () => Promise<unknown>, reload = false) {
        if (busy) return;
        busy = label;
        error = '';
        try {
            await action();
            if (reload) await refresh();
        } catch (value) {
            reportError(value);
        } finally {
            busy = '';
        }
    }

    async function packageApp() {
        log = [];
        await run('package', async () => {
            const app = await PackageWebUI({
                name: name.trim(),
                url: url.trim(),
                command: command.trim(),
                args: args.split(/\r?\n/).filter(line => line.length > 0),
                workDir: workDir.trim(),
                iconPath,
                desktopShortcut,
            });
            showToast(`Packaged ${app.name}`);
            name = url = command = workDir = args = iconPath = '';
            desktopShortcut = false;
        }, true);
    }
</script>

<div class="h-full overflow-y-auto">
    <div class="mx-auto flex max-w-5xl flex-col gap-6 px-5 py-7 sm:px-8">
        <header class="border-border flex flex-wrap items-end justify-between gap-3 border-b pb-4">
            <div>
                <h1 class="text-fg-primary text-2xl font-semibold tracking-tight">Repackager</h1>
                <p class="text-fg-secondary mt-1 text-xs">Give a web app its own Windows window and profile.</p>
            </div>
            <button class={actionClass} type="button" disabled={!!busy} onclick={() => void run('folder', OpenPackagedAppsFolder)}>Open apps folder</button>
        </header>

        <div class="grid items-start gap-5 md:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)]">
            <form class="border-border bg-bg-secondary flex flex-col gap-4 rounded-lg border p-4 text-xs"
                onsubmit={event => { event.preventDefault(); void packageApp(); }}>
                <h2 class="text-fg-primary text-sm font-semibold">New app</h2>
                <label class="text-fg-secondary flex flex-col gap-1.5">
                    App name
                    <input class={inputClass} bind:value={name} required maxlength="64" placeholder="My workspace" disabled={!!busy} />
                </label>
                <label class="text-fg-secondary flex flex-col gap-1.5">
                    Target URL
                    <input class={inputClass} type="url" bind:value={url} required placeholder="https://app.example.com" disabled={!!busy} />
                </label>
                <details class="border-border border-t pt-3">
                    <summary class="text-fg-secondary cursor-pointer select-none">Local start command and icon</summary>
                    <div class="mt-3 flex flex-col gap-3">
                        <label class="text-fg-secondary flex flex-col gap-1.5">
                            Local executable
                            <input class={inputClass} bind:value={command} placeholder="C:\apps\server.exe" disabled={!!busy} />
                        </label>
                        <label class="text-fg-secondary flex flex-col gap-1.5">
                            Arguments, one per line
                            <textarea class={inputClass} bind:value={args} rows="2" disabled={!!busy || !command.trim()}></textarea>
                        </label>
                        <label class="text-fg-secondary flex flex-col gap-1.5">
                            Working directory
                            <input class={inputClass} bind:value={workDir} disabled={!!busy || !command.trim()} />
                        </label>
                        <div class="flex min-w-0 items-center gap-2">
                            <button class={actionClass} type="button" disabled={!!busy} onclick={() => void run('icon', async () => {
                                const picked = await PickWebUIIcon();
                                if (picked) iconPath = picked;
                            })}>Choose .ico…</button>
                            {#if iconPath}
                                <span class="text-fg-secondary min-w-0 flex-1 truncate" title={iconPath}>{iconPath.split(/[\\/]/).pop()}</span>
                                <button class={actionClass} type="button" disabled={!!busy} onclick={() => (iconPath = '')}>Clear</button>
                            {/if}
                        </div>
                    </div>
                </details>
                <label class="text-fg-secondary flex items-center gap-2">
                    <input type="checkbox" class="accent-accent" bind:checked={desktopShortcut} disabled={!!busy} />
                    Create desktop shortcut
                </label>
                <button class="bg-accent text-accent-fg hover:bg-accent-hover self-start rounded-md px-4 py-2 font-semibold disabled:opacity-50"
                    disabled={!!busy || !name.trim() || !url.trim()}>
                    {busy === 'package' ? 'Packaging…' : 'Package app'}
                </button>
            </form>

            <div class="flex min-w-0 flex-col gap-4">
                <section class="border-border bg-bg-secondary flex items-start justify-between gap-3 rounded-lg border p-4">
                    <div>
                        <h2 class="text-fg-primary text-sm font-semibold">Live theme</h2>
                        <p class="text-fg-secondary mt-1 text-xs">Apply a Waifer theme to update packaged windows and publish color tokens to their pages.</p>
                    </div>
                    <button class={actionClass} type="button" aria-pressed={liveTheme}
                        onclick={() => setAppIncluded('webui-apps', !liveTheme)}>
                        {liveTheme ? 'Enabled' : 'Enable'}
                    </button>
                </section>
                {#if error}
                    <p class="text-destructive border-destructive rounded-lg border p-3 text-xs" role="alert">{error}</p>
                {/if}
                {#if log.length > 0}
                    <section class="border-border bg-bg-primary rounded-lg border p-3">
                        <h2 class="text-fg-primary mb-2 text-xs font-semibold">Packaging log</h2>
                        <div class="text-fg-secondary max-h-36 overflow-y-auto break-all font-mono text-[11px]" bind:this={logPanel} role="log">
                            {#each log as line}<p>{line}</p>{/each}
                        </div>
                    </section>
                {/if}
            </div>
        </div>

        <section class="flex flex-col gap-3">
            <h2 class="text-fg-primary text-sm font-semibold">Packaged apps <span class="text-fg-dimmed ml-1 font-mono">{apps.length}</span></h2>
            {#if loading}
                <p class="text-fg-secondary text-xs" role="status">Loading apps…</p>
            {:else if apps.length === 0}
                <p class="text-fg-secondary border-border rounded-lg border border-dashed p-4 text-xs">Your packaged apps will appear here.</p>
            {:else}
                <div class="grid gap-3 sm:grid-cols-2">
                    {#each apps as app (app.slug)}
                        <article class="border-border bg-bg-secondary flex min-w-0 flex-col gap-3 rounded-lg border p-4">
                            <div class="flex min-w-0 items-center gap-3">
                                <div class="bg-accent-muted text-accent grid h-9 w-9 shrink-0 place-items-center rounded-md font-semibold" aria-hidden="true">{app.name.slice(0, 1).toUpperCase()}</div>
                                <div class="min-w-0">
                                    <p class="text-fg-primary truncate text-sm font-semibold">{app.name}</p>
                                    <p class="text-fg-secondary truncate text-xs" title={app.url}>{app.url}</p>
                                </div>
                            </div>
                            <div class="flex flex-wrap gap-1.5 text-xs">
                                {#if confirmRemoval === app.slug}
                                    <button class={actionClass} type="button" disabled={!!busy} onclick={() => void run('remove', async () => {
                                        await DeletePackagedApp(app.slug);
                                        confirmRemoval = '';
                                    }, true)}>Confirm removal</button>
                                    <button class={actionClass} type="button" onclick={() => (confirmRemoval = '')}>Cancel</button>
                                {:else}
                                    <button class={actionClass + ' text-accent'} type="button" disabled={!!busy} onclick={() => void run('launch', () => LaunchPackagedApp(app.slug))}>Launch</button>
                                    <button class={actionClass} type="button" disabled={!!busy} onclick={() => void run('rebuild', () => RebuildPackagedApp(app.slug), true)}>Rebuild</button>
                                    <button class={actionClass} type="button" disabled={!!busy} onclick={() => void run('folder', () => OpenPackagedAppFolder(app.slug))}>Open folder</button>
                                    <button class={actionClass} type="button" disabled={!!busy} onclick={() => (confirmRemoval = app.slug)}>Remove</button>
                                {/if}
                            </div>
                        </article>
                    {/each}
                </div>
            {/if}
        </section>
    </div>
</div>
