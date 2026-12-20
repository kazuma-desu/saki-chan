// Saki offline reading. Only releases a profile explicitly saves are cached, and a saved copy is only
// served to the profile that saved it, so another persona on the same device never sees it offline.

const assetCache = 'saki-offline-assets';
const metaCache = 'saki-offline-meta';
const profileKey = '/__saki/offline-profile';
const profileCache = (id) => `saki-offline-p${id}`;

const readPath = /^\/releases\/\d+\/read$/;
const pagePath = /^\/releases\/\d+\/pages\/\d+$/;
const selectionPath = /^\/profiles\/(\d+)\/selection$/;
const pageData = /<script data-page="app" type="application\/json">([\s\S]*?)<\/script>/;

let profile;

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

async function currentProfile() {
    if (profile === undefined) {
        const saved = await (await caches.open(metaCache)).match(profileKey);
        profile = saved ? JSON.parse(await saved.text()) : null;
    }

    return profile;
}

async function setProfile(id) {
    profile = id;
    const meta = await caches.open(metaCache);
    if (id === null) {
        await meta.delete(profileKey);
    } else {
        await meta.put(profileKey, new Response(JSON.stringify(id)));
    }
}

self.addEventListener('message', (event) => {
    const { type, id } = event.data ?? {};
    if (type === 'profile' && (Number.isInteger(id) || id === null)) {
        event.waitUntil(setProfile(id));
    }
});

async function savedCopies() {
    const id = await currentProfile();
    if (id === null || !(await caches.has(profileCache(id)))) {
        return undefined;
    }

    return caches.open(profileCache(id));
}

async function savedCopy(url) {
    const cache = await savedCopies();

    return cache?.match(url.origin + url.pathname, { ignoreSearch: true, ignoreVary: true });
}

async function followSession(request, id) {
    const response = await fetch(request);
    if (id === null || response.ok || response.redirected || response.type === 'opaqueredirect') {
        await setProfile(id);
    }

    return response;
}

async function asset(request) {
    if (!(await caches.has(assetCache))) {
        return fetch(request);
    }
    const cache = await caches.open(assetCache);
    const hit = await cache.match(request);
    if (hit) {
        return hit;
    }
    const response = await fetch(request);
    if (response.ok) {
        await cache.put(request, response.clone());
    }

    return response;
}

async function page(request, url) {
    return (await online(request)) ?? (await savedCopy(url)) ?? Response.error();
}

async function online(request) {
    try {
        const response = await fetch(request);

        return response.status < 500 ? response : undefined;
    } catch {
        return undefined;
    }
}

async function reader(request, url) {
    const response = await online(request);
    if (response) {
        return response;
    }
    const hit = await savedCopy(url);
    const inertia = request.headers.get('X-Inertia') === 'true';
    if (!inertia) {
        return hit ?? offlinePage();
    }
    const data = hit && pageData.exec(await hit.text());
    if (!data) {
        return new Response('', { status: 409, headers: { 'X-Inertia-Location': url.href } });
    }

    return new Response(data[1], {
        headers: { 'Content-Type': 'application/json', 'X-Inertia': 'true', Vary: 'X-Inertia' },
    });
}

async function navigate(request) {
    return (await online(request)) ?? offlinePage();
}

const escape = (text) => String(text).replace(/[&<>"']/g, (character) => `&#${character.charCodeAt(0)};`);

async function offlinePage() {
    const cache = await savedCopies();
    const items = [];
    for (const key of cache ? await cache.keys() : []) {
        const path = new URL(key.url).pathname;
        if (!readPath.test(path)) {
            continue;
        }
        const data = pageData.exec(await (await cache.match(key)).text());
        const props = data ? JSON.parse(data[1]).props : {};
        items.push(
            `<li><a href="${escape(path)}">${escape(props.series?.title ?? 'Saved release')}</a> <span>${escape(props.work?.title ?? '')}</span></li>`,
        );
    }
    const list = items.length
        ? `<ul>${items.join('')}</ul>`
        : '<p>Nothing is saved for offline reading for the active profile on this device.</p>';
    const html = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="color-scheme" content="dark"><title>Offline - Saki</title><style>body{margin:0;padding:2rem 1rem;background:#0d0c0b;color:#ece8e1;font:16px/1.5 system-ui,sans-serif}main{max-width:36rem;margin:auto}a{color:inherit}li{padding:.5rem 0}span{color:#a39e96}</style></head><body><main><h1>You're offline</h1><p>Saki can't reach the server. These releases are saved on this device for the active profile:</p>${list}</main></body></html>`;

    return new Response(html, {
        status: 503,
        headers: { 'Content-Type': 'text/html; charset=utf-8', 'Cache-Control': 'no-store' },
    });
}

self.addEventListener('fetch', (event) => {
    const { request } = event;
    const url = new URL(request.url);
    if (url.origin !== self.location.origin) {
        return;
    }
    if (request.method === 'POST') {
        const selected = selectionPath.exec(url.pathname);
        if (selected) {
            event.respondWith(followSession(request, Number(selected[1])));
        } else if (url.pathname === '/logout') {
            event.respondWith(followSession(request, null));
        }

        return;
    }
    if (request.method !== 'GET') {
        return;
    }
    if (url.pathname.startsWith('/build/')) {
        event.respondWith(asset(request));
    } else if (pagePath.test(url.pathname)) {
        event.respondWith(page(request, url));
    } else if (readPath.test(url.pathname)) {
        event.respondWith(reader(request, url));
    } else if (request.mode === 'navigate') {
        event.respondWith(navigate(request));
    }
});
