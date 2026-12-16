import { router, usePage } from '@inertiajs/react';
import { CircleCheck, Info, TriangleExclamationPoint, X } from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';

import { Button } from '@/components/Button';

const actionErrors = ['batch', 'run', 'release', 'candidate'];

interface MessageProps {
    icon: LucideIcon;
    danger?: boolean;
    onDismiss: () => void;
    children: ReactNode;
}

function Message({ icon: Icon, danger = false, onDismiss, children }: MessageProps) {
    return (
        <div
            role={danger ? 'alert' : 'status'}
            className="pointer-events-auto flex w-full items-start gap-3 rounded-lg border border-line bg-raised py-3 pr-2 pl-4 shadow-pop"
        >
            <Icon aria-hidden className={`mt-2.5 size-4 shrink-0 ${danger ? 'text-danger' : 'text-success'}`} />
            <p className="min-w-0 flex-1 py-2 wrap-anywhere">{children}</p>
            <Button variant="ghost" size="icon" aria-label="Dismiss" onClick={onDismiss}>
                <X aria-hidden className="size-4" />
            </Button>
        </div>
    );
}

export function Toaster() {
    const { flash, props } = usePage();
    const [toast, setToast] = useState(() => (typeof flash.toast === 'string' ? flash.toast : null));
    const [dismissed, setDismissed] = useState<unknown>(null);

    useEffect(
        () =>
            router.on('flash', (event) => {
                const next = event.detail.flash.toast;
                if (typeof next === 'string') {
                    setToast(next);
                }
            }),
        [],
    );

    useEffect(() => {
        if (!toast) {
            return;
        }
        const timer = setTimeout(() => setToast(null), 6000);

        return () => clearTimeout(timer);
    }, [toast]);

    const failure = actionErrors.map((key) => props.errors[key]).find(Boolean);
    const status = typeof props.status === 'string' ? props.status : null;
    const noticeKey: unknown = failure ? props.errors : status;
    const notice = noticeKey === dismissed ? null : (failure ?? status);

    return (
        <div
            aria-live="polite"
            className="pointer-events-none fixed inset-x-4 bottom-4 z-50 flex flex-col items-end gap-2 sm:right-6 sm:bottom-6 sm:left-auto sm:w-96"
        >
            {notice && (
                <Message
                    icon={failure ? TriangleExclamationPoint : Info}
                    danger={Boolean(failure)}
                    onDismiss={() => setDismissed(noticeKey)}
                >
                    {notice}
                </Message>
            )}
            {toast && (
                <Message icon={CircleCheck} onDismiss={() => setToast(null)}>
                    {toast}
                </Message>
            )}
        </div>
    );
}
