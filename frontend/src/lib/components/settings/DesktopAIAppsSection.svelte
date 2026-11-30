<script lang="ts">
    import {isAppIncluded, setAppIncluded} from '$lib/stores/settings.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import Switch from '$lib/components/shared/Switch.svelte';

    const targets = [
        {key: 'claude-desktop', label: 'Claude Desktop'},
        {key: 'chatgpt-desktop', label: 'ChatGPT Desktop'},
        {key: 'claude-web', label: 'Claude Web (claude.ai in Chrome)'},
    ];

    let busy = $state(false);

    async function run(action: 'setup' | 'remove') {
        busy = true;
        try {
            const {SetupDesktopAIApps, RemoveDesktopAIAppsSetup} = await import(
                '../../../../wailsjs/go/main/App'
            );
            const done =
                action === 'setup'
                    ? await SetupDesktopAIApps()
                    : await RemoveDesktopAIAppsSetup();
            const tail = action === 'setup' ? ' Restart ChatGPT to finish.' : '';
            showToast((done ?? []).join('. ') + '.' + tail, 6000);
        } catch (e: any) {
            showToast('Desktop app setup failed: ' + (e?.message || e || ''), 6000);
        } finally {
            busy = false;
        }
    }
</script>

<section aria-labelledby="desktop-ai-heading" class="mt-9">
    <h2
        id="desktop-ai-heading"
        class="text-fg-dimmed mb-2.5 text-[10px] font-semibold uppercase tracking-[0.14em]"
    >
        Desktop AI apps
    </h2>
    <p class="text-fg-secondary mb-4 text-[12px]">
        Recolors Claude Desktop and ChatGPT Desktop window chrome on Apply.
        ChatGPT also gets a live stylesheet over a local-only (127.0.0.1) debug
        port; run setup once, then restart ChatGPT. Claude Web themes claude.ai
        and the Claude PWA through the Waifer WebUI Theme Sync extension. App
        files are never modified.
    </p>
    <div class="grid gap-2">
        {#each targets as target}
            <div
                class="border-border bg-bg-secondary flex items-center justify-between border p-3"
            >
                <span class="text-fg-primary text-[13px] font-medium">
                    {target.label}
                </span>
                <Switch
                    checked={isAppIncluded(target.key)}
                    onchange={v => setAppIncluded(target.key, v)}
                    label={target.label}
                />
            </div>
        {/each}
    </div>
    <div class="mt-3 flex gap-2">
        <button
            type="button"
            class="bg-accent text-accent-fg hover:bg-accent-hover h-8 shrink-0 px-3.5 text-[12px] font-semibold transition-colors disabled:opacity-60"
            onclick={() => run('setup')}
            disabled={busy}
            title="Expose loopback-only debug ports on next launch"
        >
            Set up live theming
        </button>
        <button
            type="button"
            class="border-border text-fg-secondary hover:text-fg-primary hover:border-border-focus h-8 shrink-0 border px-3.5 text-[12px] transition-colors disabled:opacity-60"
            onclick={() => run('remove')}
            disabled={busy}
            title="Remove the debug-port policy and launcher shortcut"
        >
            Undo setup
        </button>
    </div>
</section>
