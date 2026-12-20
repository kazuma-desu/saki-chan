import { useSyncExternalStore } from 'react';

export type Area = 'local' | 'session';

const changed = 'saki:reader-storage';
const memory = new Map<string, string>();

function subscribe(notify: () => void) {
    window.addEventListener('storage', notify);
    window.addEventListener(changed, notify);

    return () => {
        window.removeEventListener('storage', notify);
        window.removeEventListener(changed, notify);
    };
}

function area(name: Area): Storage {
    return name === 'local' ? localStorage : sessionStorage;
}

export function readStored(key: string, from: Area = 'local'): string | null {
    try {
        return area(from).getItem(key) ?? memory.get(`${from}:${key}`) ?? null;
    } catch {
        return memory.get(`${from}:${key}`) ?? null;
    }
}

export function writeStored(key: string, value: string | null, to: Area = 'local') {
    try {
        if (value === null) {
            area(to).removeItem(key);
        } else {
            area(to).setItem(key, value);
        }
    } catch {
        // Private browsing or a full quota: keep the value for this page instead of losing it.
    }
    if (value === null) {
        memory.delete(`${to}:${key}`);
    } else {
        memory.set(`${to}:${key}`, value);
    }
    window.dispatchEvent(new Event(changed));
}

export function storedKeys(prefix: string): string[] {
    try {
        return Object.keys(localStorage).filter((key) => key.startsWith(prefix));
    } catch {
        return [];
    }
}

export function parseJSON<T>(raw: string | null, fallback: T): T {
    try {
        return raw === null ? fallback : (JSON.parse(raw) as T);
    } catch {
        return fallback;
    }
}

export function useStored(key: string, from: Area = 'local'): string | null {
    return useSyncExternalStore(
        subscribe,
        () => readStored(key, from),
        () => null,
    );
}
