<script lang="ts">
    import {getSettings, getSettingsLoaded, updateSettings} from '$lib/stores/settings.svelte';
    import {getOnboardingOpen, setOnboardingOpen} from '$lib/stores/ui.svelte';
    import {getIsWindows} from '$lib/stores/platform.svelte';
    import {localDateKey, shouldShowDailyGratitude} from '$lib/constants/gratitude';
    import OnboardingModal from './OnboardingModal.svelte';
    import DailyGratitudeCard from './DailyGratitudeCard.svelte';

    // Decides once per launch, after saved settings load: first run opens
    // onboarding; later launches may show today's gratitude card.
    let decided = false;
    let dailyDate = $state('');

    $effect(() => {
        if (decided || !getSettingsLoaded() || !getIsWindows()) return;
        decided = true;
        const settings = getSettings();
        if (!settings.onboardingCompleted) {
            setOnboardingOpen(true);
            return;
        }
        const today = localDateKey();
        if (shouldShowDailyGratitude(settings, today)) {
            dailyDate = today;
            updateSettings({lastDailyGratitudeDate: today});
        }
    });
</script>

{#if getOnboardingOpen()}
    <OnboardingModal onclose={() => setOnboardingOpen(false)} />
{:else if dailyDate}
    <DailyGratitudeCard date={dailyDate} ondismiss={() => (dailyDate = '')} />
{/if}
