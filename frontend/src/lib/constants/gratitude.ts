// Daily first-open gratitude card. One message per local calendar day,
// rotating through the deck in order so consecutive days never repeat.

export const GRATITUDE_DECK: readonly string[] = [
    'Thank you for opening Waifer today. Your desktop is a small studio — make something you love looking at.',
    'Waifer exists because Bjarne Øverli built Aether and shared it freely. Open source is a gift that keeps giving.',
    'A nod to the Omarchy community: people who care about how their tools feel make everyone’s tools better.',
    'Good palettes are found, not forced. Let the wallpaper lead today.',
    'Thanks for trying, tweaking and sticking around. Every theme you apply is a little act of craft.',
    'Somewhere a maintainer fixed a bug at midnight so your terminal could look this good. Thank you, maintainers.',
    'Small adjustments, big calm. A one-degree hue shift can change a whole afternoon.',
    'Credit where it’s due: Aether by bjarneo lit the path. Waifer just carries the lantern to Windows.',
    'Your setup is yours. Nothing here phones home — just you, your colors and your desk.',
    'Contrast is kindness to your future, tired eyes. Be generous with it.',
    'Thank you for being here. Software is better with people who notice details.',
    'Today’s reminder: you don’t need a perfect theme, just one that makes you want to sit down and work.',
    'To everyone who writes READMEs, files thoughtful issues and answers questions: you are the glue. Thank you.',
    'Borrow a color from the sky outside your window today. It’s free and it’s already tested.',
    'Craft is choosing the same accent across twenty apps and caring that it matches. Nice work.',
    'Gratitude to the Omarchy folks for proving a desktop can be both beautiful and fast.',
    'Thanks for giving Waifer a spot on your PC. We’ll try to earn it every day.',
    'Muted can be bold. Try a quieter palette and see what stands out.',
    'Every open-source project started with someone deciding to share. Thank you, Bjarne, for sharing Aether.',
    'Take a breath before the next commit. Your tools will wait.',
    'A cohesive desktop is a calm desktop. Calm is a productivity feature.',
    'Thank you for the bug reports, ideas and patience. They shape what Waifer becomes.',
    'If a color makes you smile, keep it. That’s the whole rulebook.',
    'Hats off to the people who make fonts, icons and color tools free for everyone.',
    'Make one thing a little more beautiful today. A theme counts.',
    'You’re part of a long line of tinkerers who believed their computer could feel like home.',
    'Light mode, dark mode, any mode — the best one is the one you enjoy.',
    'Grateful for open standards that let one palette travel across terminals, editors and browsers.',
    'Quiet thanks to everyone keeping old configs working while building new things.',
    'Your wallpaper is a story. Waifer just helps the rest of the desktop listen.',
    'Thank you for choosing tools you can understand and change. That freedom matters.',
    'Slow down, pick a color, and enjoy the craft. See you tomorrow.',
];

/** Local calendar date as YYYY-MM-DD (not UTC, so the day flips at midnight). */
export function localDateKey(date: Date = new Date()): string {
    const y = date.getFullYear();
    const m = String(date.getMonth() + 1).padStart(2, '0');
    const d = String(date.getDate()).padStart(2, '0');
    return `${y}-${m}-${d}`;
}

/** The message for a given YYYY-MM-DD, stable for the whole day. */
export function gratitudeForDate(dateKey: string): string {
    const [y, m, d] = dateKey.split('-').map(Number);
    const dayNumber = Math.floor(Date.UTC(y, (m || 1) - 1, d || 1) / 86_400_000);
    const index = ((dayNumber % GRATITUDE_DECK.length) + GRATITUDE_DECK.length) % GRATITUDE_DECK.length;
    return GRATITUDE_DECK[index];
}

export interface GratitudeSettings {
    onboardingCompleted?: boolean;
    dailyGratitudeEnabled?: boolean;
    lastDailyGratitudeDate?: string;
}

/** Show once per local day, after onboarding, unless turned off. */
export function shouldShowDailyGratitude(
    settings: GratitudeSettings,
    today: string
): boolean {
    if (!settings.onboardingCompleted) return false;
    if (settings.dailyGratitudeEnabled === false) return false;
    return settings.lastDailyGratitudeDate !== today;
}
