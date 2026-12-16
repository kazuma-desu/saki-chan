import { Link } from '@inertiajs/react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import type { ReactNode } from 'react';

import type { Paginator } from '@/types/models';

const cell = 'flex size-9 items-center justify-center rounded-md tabular-nums pointer-coarse:size-11';

function Step({ href, label, children }: { href: string | null; label: string; children: ReactNode }) {
    return href ? (
        <Link href={href} aria-label={label} className={`${cell} text-muted hover:bg-fg/8 hover:text-fg`}>
            {children}
        </Link>
    ) : (
        <span aria-hidden className={`${cell} text-subtle opacity-50`}>
            {children}
        </span>
    );
}

export function Pagination({ page }: { page: Paginator<unknown> }) {
    if (page.last_page <= 1) {
        return null;
    }

    const pages = page.links.slice(1, -1);
    const activeAt = pages.findIndex((link) => link.active);

    return (
        <nav aria-label="Pagination" className="flex flex-wrap items-center justify-between gap-4">
            <p className="text-muted tabular-nums">
                {page.from}-{page.to} of {page.total}
            </p>
            <div className="flex flex-wrap items-center gap-1">
                <Step href={page.prev_page_url} label="Previous page">
                    <ChevronLeft aria-hidden className="size-4" />
                </Step>
                {pages.map((link, at) =>
                    link.url ? (
                        <Link
                            key={link.url}
                            href={link.url}
                            aria-label={`Page ${link.label}`}
                            aria-current={link.active ? 'page' : undefined}
                            className={`${cell} ${link.active ? 'bg-accent font-medium text-on-accent' : 'text-muted hover:bg-fg/8 hover:text-fg'}`}
                        >
                            {link.label}
                        </Link>
                    ) : (
                        <span key={at < activeAt ? 'gap-before' : 'gap-after'} aria-hidden className={cell}>
                            ...
                        </span>
                    ),
                )}
                <Step href={page.next_page_url} label="Next page">
                    <ChevronRight aria-hidden className="size-4" />
                </Step>
            </div>
        </nav>
    );
}
