import { useState } from 'react';
import type { ReactNode } from 'react';

import { ActionButton, Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';

interface ConfirmButtonProps {
    label: ReactNode;
    title: string;
    confirmLabel: string;
    href: string;
    method?: 'post' | 'delete';
    children: ReactNode;
}

export function ConfirmButton({ label, title, confirmLabel, href, method = 'delete', children }: ConfirmButtonProps) {
    const [open, setOpen] = useState(false);

    return (
        <>
            <Button variant="danger" size="sm" onClick={() => setOpen(true)}>
                {label}
            </Button>
            <Dialog open={open} onClose={() => setOpen(false)} title={title}>
                <div className="flex flex-col gap-2 text-muted">{children}</div>
                <div className="flex flex-wrap justify-end gap-2">
                    <Button onClick={() => setOpen(false)}>Cancel</Button>
                    <ActionButton variant="danger" href={href} method={method} onFinish={() => setOpen(false)}>
                        {confirmLabel}
                    </ActionButton>
                </div>
            </Dialog>
        </>
    );
}
