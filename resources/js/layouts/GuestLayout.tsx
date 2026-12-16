import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Brand } from '@/components/Brand';
import { Toaster } from '@/components/Toast';

export default function GuestLayout({ children }: { children: ReactNode }) {
    const { name } = usePage().props;

    return (
        <div className="flex min-h-dvh flex-col items-center gap-10 px-4 py-12 sm:py-20">
            <Brand name={name} />
            <main className="flex w-full max-w-xl flex-col gap-8">{children}</main>
            <Toaster />
        </div>
    );
}
