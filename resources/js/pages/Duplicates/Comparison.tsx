import { useState } from 'react';

import { Button } from '@/components/Button';
import { inputClass } from '@/components/Field';
import type { Release } from '@/types/models';

function PageImage({ release, page }: { release: Release; page: number }) {
    const [size, setSize] = useState('Loading page…');
    return (
        <figure className="flex min-w-0 flex-col gap-2">
            <figcaption className="text-xs wrap-anywhere">
                {release.library?.name} / {release.path}
                <span className="block text-muted tabular-nums" aria-live="polite">
                    {size}
                </span>
            </figcaption>
            <img
                src={`/releases/${release.id}/pages/${page}`}
                alt={`${release.path}, page ${page + 1}`}
                className="max-h-[65dvh] w-full object-contain object-top"
                onLoad={({ currentTarget }) =>
                    setSize(`${currentTarget.naturalWidth} × ${currentTarget.naturalHeight} px`)
                }
                onError={() => setSize('Page unavailable')}
            />
        </figure>
    );
}

export function Comparison({ releases }: { releases: Release[] }) {
    const [open, setOpen] = useState(false);
    const [page, setPage] = useState(0);
    const [first, setFirst] = useState<number>();
    const [second, setSecond] = useState<number>();
    const ready = releases.filter((r) => r.status === 'ready' && r.page_count > 0);
    const left = ready.find((r) => r.id === first) ?? ready[0];
    const others = ready.filter((r) => r.id !== left?.id);
    const right = others.find((r) => r.id === second) ?? others[0];
    if (!left || !right) return null;
    const last = Math.min(left.page_count, right.page_count) - 1;
    const index = Math.min(page, last);

    return (
        <div className="flex flex-col gap-3 px-4 py-3">
            <div className="flex flex-wrap items-center gap-2">
                <Button size="sm" aria-expanded={open} onClick={() => setOpen(!open)}>
                    {open ? 'Close comparison' : 'Compare pages'}
                </Button>
                {open && (
                    <>
                        <Button size="sm" disabled={index === 0} onClick={() => setPage(index - 1)}>
                            Previous
                        </Button>
                        <span className="text-xs tabular-nums">
                            Page {index + 1} of {last + 1}
                        </span>
                        <Button size="sm" disabled={index === last} onClick={() => setPage(index + 1)}>
                            Next
                        </Button>
                    </>
                )}
            </div>
            {open && (
                <>
                    {last > 0 && (
                        <input
                            type="range"
                            aria-label="Comparison page"
                            min={1}
                            max={last + 1}
                            value={index + 1}
                            onChange={(event) => setPage(event.target.valueAsNumber - 1)}
                            className="min-h-6 accent-accent"
                        />
                    )}
                    {ready.length > 2 && (
                        <div className="grid grid-cols-2 gap-3">
                            <select
                                className={inputClass}
                                aria-label="Left release"
                                value={left.id}
                                onChange={(e) => setFirst(Number(e.target.value))}
                            >
                                {ready.map((r) => (
                                    <option key={r.id} value={r.id}>
                                        {r.library?.name} / {r.path}
                                    </option>
                                ))}
                            </select>
                            <select
                                className={inputClass}
                                aria-label="Right release"
                                value={right.id}
                                onChange={(e) => setSecond(Number(e.target.value))}
                            >
                                {others.map((r) => (
                                    <option key={r.id} value={r.id}>
                                        {r.library?.name} / {r.path}
                                    </option>
                                ))}
                            </select>
                        </div>
                    )}
                    <div className="grid grid-cols-2 gap-3">
                        {[left, right].map((release) => (
                            <PageImage key={`${release.id}-${index}`} release={release} page={index} />
                        ))}
                    </div>
                </>
            )}
        </div>
    );
}
