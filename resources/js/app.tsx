import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { configureEcho } from '@laravel/echo-react';

import { xsrfToken } from '@/lib/csrf';

const {
    VITE_REVERB_APP_KEY: key,
    VITE_REVERB_HOST: wsHost,
    VITE_REVERB_PORT: port,
    VITE_REVERB_SCHEME: scheme,
} = import.meta.env;

if (key) {
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
        key,
        wsHost,
        wsPort: Number(port) || 80,
        wssPort: Number(port) || 443,
        forceTLS: scheme === 'https',
        enabledTransports: ['ws', 'wss'],
        // Plain-HTTP LAN origins get no Sec-Fetch-Site header, so channel auth must carry the token itself.
        channelAuthorization: {
            endpoint: '/broadcasting/auth',
            transport: 'ajax',
            headersProvider: () => ({ 'X-XSRF-TOKEN': xsrfToken() }),
        },
    });
}

void createInertiaApp({
    serverHead: true,
    progress: {
        color: 'var(--color-accent)',
    },
});
