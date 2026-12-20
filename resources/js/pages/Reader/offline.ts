import { useMemo, useSyncExternalStore } from 'react';

import { xsrfToken } from '@/lib/csrf';

import { parseJSON, readStored, storedKeys, useStored, writeStored } from './storage';

export interface OfflineCopy {
    id: number;
    series: string;
    title: string;
    pages: number;
    pagesHash: string | null;
    bytes: number;
    savedAt: string;
}

interface PendingPosition {
    page: number;
    read_at: string;
}

const worker = '/offline-sw.js';
const cachePrefix = 'saki-offline-';
const profileCachePrefix = `${cachePrefix}p`;
const assetCache = `${cachePrefix}assets`;
const indexPrefix = 'saki:offline:';
const pendingPrefix = 'saki:pending-progress:';

const profileCache = (profileId: number) => `${profileCachePrefix}${profileId}`;
const indexKey = (profileId: number) => `${indexPrefix}${profileId}`;
const pendingKey = (profileId: number) => `${pendingPrefix}${profileId}`;

export function offlineSupported(): boolean {
    return (
        typeof window !== 'undefined' && window.isSecureContext && 'serviceWorker' in navigator && 'caches' in window
    );
}

export function useOfflineCopies(profileId: number): OfflineCopy[] {
    const raw = useStored(indexKey(profileId));

    return useMemo(() => parseJSON<OfflineCopy[]>(raw, []), [raw]);
}

function writeIndex(profileId: number, copies: OfflineCopy[]) {
    writeStored(indexKey(profileId), copies.length ? JSON.stringify(copies) : null);
}

function subscribeOnline(notify: () => void) {
    window.addEventListener('online', notify);
    window.addEventListener('offline', notify);

    return () => {
        window.removeEventListener('online', notify);
        window.removeEventListener('offline', notify);
    };
}

export function useOnline(): boolean {
    return useSyncExternalStore(
        subscribeOnline,
        () => navigator.onLine,
        () => true,
    );
}

async function registration(): Promise<ServiceWorkerRegistration | undefined> {
    const found = await navigator.serviceWorker.getRegistration('/');

    return found?.active?.scriptURL.endsWith(worker) ? found : undefined;
}

// The worker only serves saved copies to the profile it was last told about, so every reader visit re-announces it.
export async function announceProfile(profileId: number) {
    if (!offlineSupported()) {
        return;
    }
    (await registration())?.active?.postMessage({ type: 'profile', id: profileId });
}

export async function saveOffline(
    profileId: number,
    copy: Omit<OfflineCopy, 'bytes' | 'savedAt'>,
    onProgress: (done: number) => void,
    signal: AbortSignal,
): Promise<void> {
    await navigator.serviceWorker.register(worker, { scope: '/' });
    const ready = await navigator.serviceWorker.ready;
    ready.active?.postMessage({ type: 'profile', id: profileId });
    void navigator.storage?.persist?.();

    const base = `/releases/${copy.id}`;
    const cache = await caches.open(profileCache(profileId));
    try {
        const reader = await fetch(`${base}/read`, {
            credentials: 'same-origin',
            headers: { Accept: 'text/html' },
            signal,
        });
        if (!reader.ok || reader.redirected) {
            throw new Error(`The reader page was refused with status ${reader.status}.`);
        }
        const html = await reader.clone().text();
        const assets = new Set(Array.from(html.matchAll(/(?:src|href)="(\/build\/[^"]+)"/g), (match) => match[1]));
        for (const entry of performance.getEntriesByType('resource')) {
            const url = new URL(entry.name);
            if (
                url.origin === location.origin &&
                url.pathname.startsWith('/build/') &&
                /\.(js|css)$/.test(url.pathname)
            ) {
                assets.add(url.pathname);
            }
        }
        await (await caches.open(assetCache)).addAll([...assets]);

        let bytes = html.length;
        let done = 0;
        const queue = Array.from({ length: copy.pages }, (_, index) => index);
        const download = async () => {
            for (let index = queue.shift(); index !== undefined; index = queue.shift()) {
                const url = `${base}/pages/${index}`;
                const response = await fetch(url, { credentials: 'same-origin', signal });
                if (!response.ok || !response.headers.get('Content-Type')?.startsWith('image/')) {
                    throw new Error(`Page ${index + 1} was refused with status ${response.status}.`);
                }
                bytes += (await response.clone().blob()).size;
                await cache.put(url, response);
                onProgress(++done);
            }
        };
        const results = await Promise.allSettled([download(), download(), download()]);
        const failure = results.find((result) => result.status === 'rejected');
        if (failure) throw failure.reason;
        // The reader page goes in last, so an interrupted download is never offered as readable.
        await cache.put(`${base}/read`, reader);

        const others = parseJSON<OfflineCopy[]>(readStored(indexKey(profileId)), []).filter(
            (saved) => saved.id !== copy.id,
        );
        writeIndex(profileId, [...others, { ...copy, bytes, savedAt: new Date().toISOString() }]);
    } catch (error) {
        await dropRelease(cache, copy.id);
        writeIndex(
            profileId,
            parseJSON<OfflineCopy[]>(readStored(indexKey(profileId)), []).filter((item) => item.id !== copy.id),
        );
        throw error;
    }
}

async function dropRelease(cache: Cache, releaseId: number) {
    const prefix = `${location.origin}/releases/${releaseId}/`;
    const keys = await cache.keys();
    await Promise.all(keys.filter((request) => request.url.startsWith(prefix)).map((request) => cache.delete(request)));
}

export async function removeOffline(profileId: number, releaseId: number) {
    await dropRelease(await caches.open(profileCache(profileId)), releaseId);
    writeIndex(
        profileId,
        parseJSON<OfflineCopy[]>(readStored(indexKey(profileId)), []).filter((copy) => copy.id !== releaseId),
    );
    await retireWhenUnused();
}

export async function removeProfileOffline(profileId: number) {
    await caches.delete(profileCache(profileId));
    writeIndex(profileId, []);
    await retireWhenUnused();
}

export async function removeAllOffline() {
    const names = await caches.keys();
    await Promise.all(names.filter((name) => name.startsWith(cachePrefix)).map((name) => caches.delete(name)));
    storedKeys(indexPrefix).forEach((key) => writeStored(key, null));
    await retireWhenUnused();
}

async function retireWhenUnused() {
    const names = await caches.keys();
    const copies = await Promise.all(
        names
            .filter((name) => name.startsWith(profileCachePrefix))
            .map(async (name) => (await caches.open(name)).keys()),
    );
    if (copies.some((keys) => keys.length > 0)) {
        return;
    }
    await Promise.all(names.filter((name) => name.startsWith(cachePrefix)).map((name) => caches.delete(name)));
    await (await registration())?.unregister();
}

export async function storageUse(): Promise<number | null> {
    return (await navigator.storage?.estimate?.())?.usage ?? null;
}

export function pendingPosition(profileId: number, releaseId: number): PendingPosition | undefined {
    return parseJSON<Record<string, PendingPosition>>(readStored(pendingKey(profileId)), {})[releaseId];
}

export function queuePosition(profileId: number, releaseId: number, page: number | null) {
    const pending = parseJSON<Record<string, PendingPosition>>(readStored(pendingKey(profileId)), {});
    if (page === null) {
        delete pending[releaseId];
    } else {
        pending[releaseId] = { page, read_at: new Date().toISOString() };
    }
    writeStored(pendingKey(profileId), Object.keys(pending).length ? JSON.stringify(pending) : null);
}

export function putProgress(
    profileId: number,
    releaseId: number,
    body: { page: number; read_at?: string },
    keepalive = false,
) {
    return fetch(`/releases/${releaseId}/progress`, {
        method: 'PUT',
        credentials: 'same-origin',
        keepalive,
        headers: {
            'Content-Type': 'application/json',
            Accept: 'application/json',
            'X-XSRF-TOKEN': xsrfToken(),
            'X-Requested-With': 'XMLHttpRequest',
        },
        body: JSON.stringify({ ...body, profile_id: profileId }),
    });
}

export async function flushPositions(profileId: number) {
    const pending = parseJSON<Record<string, PendingPosition>>(readStored(pendingKey(profileId)), {});
    for (const [releaseId, position] of Object.entries(pending)) {
        try {
            const response = await putProgress(profileId, Number(releaseId), position);
            if ((!response.redirected && response.ok) || response.status === 404 || response.status === 422) {
                const latest = pendingPosition(profileId, Number(releaseId));
                if (latest?.read_at === position.read_at) {
                    queuePosition(profileId, Number(releaseId), null);
                }
            }
        } catch {
            return;
        }
    }
}
