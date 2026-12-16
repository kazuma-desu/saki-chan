import { useEffect, useId, useRef } from 'react';
import type { ReactNode } from 'react';

interface DialogProps {
    open: boolean;
    onClose: () => void;
    title: string;
    drawer?: boolean;
    children: ReactNode;
}

export function Dialog({ open, onClose, title, drawer = false, children }: DialogProps) {
    const ref = useRef<HTMLDialogElement>(null);
    const titleId = useId();

    useEffect(() => {
        const dialog = ref.current;
        if (open && !dialog?.open) {
            dialog?.showModal();
        }
        if (!open && dialog?.open) {
            dialog.close();
        }
    }, [open]);

    return (
        <dialog
            ref={ref}
            aria-labelledby={titleId}
            onClose={onClose}
            onClick={(event) => event.target === ref.current && onClose()}
            className={`m-0 size-full max-h-none max-w-none bg-transparent text-left text-fg backdrop:bg-black/70 open:grid ${drawer ? 'justify-items-start' : 'place-items-center p-4'}`}
        >
            {open && (
                <div
                    className={
                        drawer
                            ? 'scrollbar-thin flex h-full w-72 max-w-full flex-col gap-6 overflow-y-auto border-r border-line bg-surface p-4'
                            : 'scrollbar-thin flex max-h-full w-full max-w-lg flex-col gap-4 overflow-y-auto rounded-lg border border-line bg-surface p-6 shadow-pop'
                    }
                >
                    <h2 id={titleId} className={drawer ? 'sr-only' : 'font-serif text-2xl'}>
                        {title}
                    </h2>
                    {children}
                </div>
            )}
        </dialog>
    );
}
