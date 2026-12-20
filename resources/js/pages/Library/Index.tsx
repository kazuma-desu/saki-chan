import { Link, router } from '@inertiajs/react';
import { Search } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Button, buttonClass } from '@/components/Button';
import { Checkbox, inputClass } from '@/components/Field';
import { LibraryBulkEdit } from '@/components/LibraryBulkEdit';
import { Empty, PageHeader } from '@/components/Page';
import { Pagination } from '@/components/Pagination';
import { SeriesCard, SeriesGrid } from '@/components/SeriesCard';
import AppLayout from '@/layouts/AppLayout';
import { formatNumber, plural } from '@/lib/format';
import type { Paginator, Series } from '@/types/models';

interface Filters {
    q: string;
    artist: string;
    year: string;
    recent: boolean;
    reading: string;
    tag: string;
    state: string;
    language: string;
    favorites: boolean;
    sort: string;
}

interface Props {
    series: Paginator<Series>;
    filters: Filters;
    tags: string[];
    languages: string[];
    years: number[];
}

const states = [
    ['unmatched', 'Unmatched'],
    ['review', 'Needs review'],
    ['matched', 'Matched'],
    ['no_match', 'No match'],
];

const sorts = [
    ['', 'Sort by title'],
    ['recent', 'Sort by recently added'],
    ['year', 'Sort by year'],
];

const selectClass = `${inputClass} flex-1 basis-40 sm:flex-none`;

function query(filters: Filters): Record<string, string | number> {
    return Object.fromEntries(
        Object.entries(filters)
            .filter(([, value]) => value !== '' && value !== false)
            .map(([key, value]) => [key, value === true ? 1 : value]),
    );
}

export default function Index({ series, filters, tags, languages, years }: Props) {
    const [draft, setDraft] = useState(filters);
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    const filtered = Object.keys(query(filters)).some((key) => key !== 'sort');

    useEffect(() => () => clearTimeout(timer.current), []);

    function visit(next: Filters) {
        router.get('/library', query(next), { preserveState: true, preserveScroll: true, replace: true });
    }

    function apply(changes: Partial<Filters>) {
        const next = { ...draft, ...changes };
        clearTimeout(timer.current);
        setDraft(next);
        visit(next);
    }

    function type(value: string) {
        const next = { ...draft, q: value };
        clearTimeout(timer.current);
        setDraft(next);
        timer.current = setTimeout(() => visit(next), 300);
    }

    return (
        <>
            <PageHeader
                title={filters.artist || 'Library'}
                description={`${formatNumber(series.total)} series`}
                actions={
                    <>
                        <LibraryBulkEdit series={series.data} />
                        {filters.artist ? (
                            <Button onClick={() => apply({ artist: '' })}>Clear artist</Button>
                        ) : (
                            <Link href="/artists" className={buttonClass()}>
                                Browse artists
                            </Link>
                        )}
                    </>
                }
            />

            <div role="search" className="flex flex-wrap items-center gap-3">
                <div className="relative min-w-0 flex-1 basis-64">
                    <Search
                        aria-hidden
                        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-subtle"
                    />
                    <input
                        type="search"
                        aria-label="Search series"
                        placeholder="Search titles"
                        value={draft.q}
                        maxLength={200}
                        onChange={(event) => type(event.target.value)}
                        className={`${inputClass} w-full pl-9`}
                    />
                </div>
                <select
                    aria-label="Tag"
                    value={draft.tag}
                    onChange={(event) => apply({ tag: event.target.value })}
                    className={selectClass}
                >
                    <option value="">All tags</option>
                    {tags.map((tag) => (
                        <option key={tag}>{tag}</option>
                    ))}
                </select>
                <select
                    aria-label="Match state"
                    value={draft.state}
                    onChange={(event) => apply({ state: event.target.value })}
                    className={selectClass}
                >
                    <option value="">Any match state</option>
                    {states.map(([value, label]) => (
                        <option key={value} value={value}>
                            {label}
                        </option>
                    ))}
                </select>
                <select
                    aria-label="Language"
                    value={draft.language}
                    onChange={(event) => apply({ language: event.target.value })}
                    className={selectClass}
                >
                    <option value="">All languages</option>
                    {languages.map((language) => (
                        <option key={language}>{language}</option>
                    ))}
                </select>
                <select
                    aria-label="Publication year"
                    value={draft.year}
                    onChange={(event) => apply({ year: event.target.value })}
                    className={selectClass}
                >
                    <option value="">All years</option>
                    {years.map((year) => (
                        <option key={year}>{year}</option>
                    ))}
                </select>
                <select
                    aria-label="Reading status"
                    value={draft.reading}
                    onChange={(event) => apply({ reading: event.target.value })}
                    className={selectClass}
                >
                    <option value="">Any reading status</option>
                    <option value="unread">Unread</option>
                    <option value="reading">In progress</option>
                    <option value="finished">Completed</option>
                </select>
                <select
                    aria-label="Sort order"
                    value={draft.sort}
                    onChange={(event) => apply({ sort: event.target.value })}
                    className={selectClass}
                >
                    {sorts.map(([value, label]) => (
                        <option key={value} value={value}>
                            {label}
                        </option>
                    ))}
                </select>
                <Checkbox
                    label="Added in the last 30 days"
                    checked={draft.recent}
                    onChange={(event) => apply({ recent: event.target.checked })}
                />
                <Checkbox
                    label="Favorites only"
                    checked={draft.favorites}
                    onChange={(event) => apply({ favorites: event.target.checked })}
                />
            </div>

            {series.data.length > 0 ? (
                <>
                    <SeriesGrid>
                        {series.data.map((entry) => (
                            <li key={entry.id}>
                                <SeriesCard series={entry}>
                                    <span className="flex flex-wrap gap-x-3 text-xs text-muted tabular-nums">
                                        {entry.year && <span>{entry.year}</span>}
                                        <span>{plural(entry.releases_count ?? 0, 'release')}</span>
                                    </span>
                                </SeriesCard>
                            </li>
                        ))}
                    </SeriesGrid>
                    <Pagination page={series} />
                </>
            ) : filtered ? (
                <Empty title="No series match these filters">
                    <Link href="/library" className={buttonClass()}>
                        Clear filters
                    </Link>
                </Empty>
            ) : (
                <Empty title="No series yet">
                    <p>Series appear here when a library scan finishes.</p>
                    <Link href="/jobs" className={buttonClass()}>
                        Check scan progress
                    </Link>
                </Empty>
            )}
        </>
    );
}

Index.layout = AppLayout;
