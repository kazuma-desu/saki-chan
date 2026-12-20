import { useMemo } from 'react';

import { useStored, writeStored } from './storage';

export type Mode = 'single' | 'spread' | 'scroll';
export type Fit = 'height' | 'width' | 'original';

export interface Prefs {
    mode: Mode;
    direction: 'ltr' | 'rtl';
    fit: Fit;
    width: number;
    brightness: number;
    contrast: number;
    coverAlone: boolean;
}

export const defaults: Prefs = {
    mode: 'single',
    direction: 'rtl',
    fit: 'height',
    width: 100,
    brightness: 100,
    contrast: 100,
    coverAlone: true,
};

export const modes: Mode[] = ['single', 'spread', 'scroll'];
export const fits: Fit[] = ['height', 'width', 'original'];

function percent(value: unknown, low: number, high: number, fallback: number): number {
    return typeof value === 'number' && Number.isFinite(value)
        ? Math.min(high, Math.max(low, Math.round(value)))
        : fallback;
}

export function parsePrefs(raw: string | null): Prefs {
    try {
        const saved = JSON.parse(raw ?? '{}') as Partial<Record<keyof Prefs, unknown>>;

        return {
            mode: modes.includes(saved.mode as Mode) ? (saved.mode as Mode) : defaults.mode,
            direction: saved.direction === 'ltr' ? 'ltr' : defaults.direction,
            fit: fits.includes(saved.fit as Fit) ? (saved.fit as Fit) : defaults.fit,
            width: percent(saved.width, 30, 100, defaults.width),
            brightness: percent(saved.brightness, 50, 150, defaults.brightness),
            contrast: percent(saved.contrast, 50, 150, defaults.contrast),
            coverAlone: typeof saved.coverAlone === 'boolean' ? saved.coverAlone : defaults.coverAlone,
        };
    } catch {
        return defaults;
    }
}

// Preferences are remembered per profile and series on this device; the old per-series key seeds them once.
export function usePrefs(profileId: number, seriesId: number): [Prefs, (changes: Partial<Prefs>) => void] {
    const key = `saki:reader:${profileId}:${seriesId}`;
    const own = useStored(key);
    const legacy = useStored(`saki:reader:${seriesId}`);
    const prefs = useMemo(() => parsePrefs(own ?? legacy), [own, legacy]);

    return [prefs, (changes) => writeStored(key, JSON.stringify({ ...prefs, ...changes }))];
}

export function useAutoContinue(profileId: number): [boolean, (on: boolean) => void] {
    const key = `saki:reader-continue:${profileId}`;

    return [useStored(key) === 'on', (on) => writeStored(key, on ? 'on' : null)];
}

export function cycle<T>(list: T[], current: T): T {
    return list[(list.indexOf(current) + 1) % list.length];
}

export function spreadsOf(count: number, aspects: Record<number, number>, coverAlone: boolean): number[][] {
    const spreads: number[][] = [];
    const wide = (index: number) => (aspects[index] ?? 0) > 1;
    let index = 0;
    if (coverAlone && count > 0) {
        spreads.push([0]);
        index = 1;
    }
    while (index < count) {
        if (wide(index) || index + 1 >= count || wide(index + 1)) {
            spreads.push([index]);
            index++;
        } else {
            spreads.push([index, index + 1]);
            index += 2;
        }
    }

    return spreads;
}
