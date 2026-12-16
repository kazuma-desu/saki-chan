import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Cover } from '@/components/Cover';

interface SeriesCardProps {
    series: { id: number; title: string };
    href?: string;
    children?: ReactNode;
}

export function SeriesCard({ series, href = `/series/${series.id}`, children }: SeriesCardProps) {
    return (
        <Link href={href} className="group flex min-w-0 flex-col gap-2 rounded-sm">
            <Cover series={series} />
            <span className="line-clamp-2 font-medium wrap-anywhere group-hover:underline">{series.title}</span>
            {children}
        </Link>
    );
}

export function SeriesGrid({ children }: { children: ReactNode }) {
    return (
        <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(8.5rem,100%),1fr))] gap-x-4 gap-y-6">{children}</ul>
    );
}
