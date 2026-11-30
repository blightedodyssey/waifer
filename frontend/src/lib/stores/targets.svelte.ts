import type {TargetInfo} from '$lib/constants/targets';

// Catalog of every target with its install state, from ScanSystemTargets.
let targets = $state<TargetInfo[]>([]);
let scanning = $state(false);
let scanned = $state(false);
let pending: Promise<TargetInfo[]> | null = null;

export function getTargets(): TargetInfo[] {
    return targets;
}

export function getTargetsScanning(): boolean {
    return scanning;
}

export function getTargetsScanned(): boolean {
    return scanned;
}

/** Runs the system scan once; pass force to re-scan (e.g. Re-run Setup). */
export function scanTargets(force = false): Promise<TargetInfo[]> {
    if (pending) return pending;
    if (scanned && !force) return Promise.resolve(targets);
    scanning = true;
    pending = import('../../../wailsjs/go/main/App')
        .then(({ScanSystemTargets}) => ScanSystemTargets())
        .then(result => {
            targets = (result ?? []) as TargetInfo[];
            return targets;
        })
        .catch(() => targets)
        .finally(() => {
            scanning = false;
            scanned = true;
            pending = null;
        });
    return pending;
}
