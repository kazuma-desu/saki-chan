import { Form, Link } from '@inertiajs/react';

import { Button, textLinkClass } from '@/components/Button';
import { Cover } from '@/components/Cover';
import { inputClass } from '@/components/Field';
import { Empty, PageHeader } from '@/components/Page';
import { Pagination } from '@/components/Pagination';
import AppLayout from '@/layouts/AppLayout';
import { formatNumber, plural } from '@/lib/format';
import type { Paginator } from '@/types/models';

interface Artist {
    id: number;
    name: string;
    roles: string;
    series_count: number;
    cover_id: number;
}

export default function Index({ artists, search }: { artists: Paginator<Artist>; search: string }) {
    return (
        <>
            <PageHeader title="Artists" description={plural(artists.total, 'creator')} />
            <Form
                key={search}
                action="/artists"
                method="get"
                role="search"
                className="flex max-w-xl items-center gap-3"
            >
                <input
                    type="search"
                    name="q"
                    aria-label="Search artists"
                    placeholder="Search by name"
                    maxLength={255}
                    defaultValue={search}
                    className={`${inputClass} min-w-0 flex-1`}
                />
                <Button type="submit" variant="primary">
                    Search
                </Button>
                {search && (
                    <Link href="/artists" className={textLinkClass}>
                        Clear
                    </Link>
                )}
            </Form>
            {artists.data.length ? (
                <ul className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                    {artists.data.map((artist) => (
                        <li key={artist.id}>
                            <Link
                                href={`/library?artist=${encodeURIComponent(artist.name)}`}
                                className="flex h-full items-center gap-4 rounded-lg border border-line bg-surface p-3 hover:bg-raised"
                            >
                                <Cover series={{ id: artist.cover_id, title: artist.name }} className="w-16 shrink-0" />
                                <div className="min-w-0 wrap-anywhere">
                                    <h2 className="text-lg font-semibold">{artist.name}</h2>
                                    <p className="capitalize text-muted">{artist.roles}</p>
                                    <p className="mt-2 text-xs text-muted">
                                        {formatNumber(artist.series_count)} series
                                    </p>
                                </div>
                            </Link>
                        </li>
                    ))}
                </ul>
            ) : (
                <Empty title={search ? 'No matching artists' : 'No artist credits yet'}>
                    {search
                        ? 'Try another name or clear the search.'
                        : 'Credits appear when you scan named works or match metadata.'}
                </Empty>
            )}
            <Pagination page={artists} />
        </>
    );
}

Index.layout = AppLayout;
