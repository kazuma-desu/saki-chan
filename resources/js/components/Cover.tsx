import { useState } from 'react';

import { initials } from '@/lib/format';

interface CoverProps {
    series: { id: number; title: string };
    className?: string;
}

export function Cover({ series, className = '' }: CoverProps) {
    const [failed, setFailed] = useState(false);

    return (
        <div className={`aspect-2/3 overflow-hidden rounded-sm bg-raised ${className}`}>
            {failed ? (
                <div
                    aria-hidden
                    className="screentone flex size-full items-center justify-center font-serif text-3xl text-muted"
                >
                    {initials(series.title)}
                </div>
            ) : (
                <img
                    src={`/series/${series.id}/cover`}
                    alt=""
                    loading="lazy"
                    decoding="async"
                    onError={() => setFailed(true)}
                    className="size-full object-cover"
                />
            )}
        </div>
    );
}
