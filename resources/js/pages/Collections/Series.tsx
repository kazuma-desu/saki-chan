import { Form, Link } from '@inertiajs/react';

import { ActionButton, Button, buttonClass, textLinkClass } from '@/components/Button';
import { inputClass } from '@/components/Field';
import { Empty, PageHeader } from '@/components/Page';
import { Pagination } from '@/components/Pagination';
import { SeriesCard, SeriesGrid } from '@/components/SeriesCard';
import AppLayout from '@/layouts/AppLayout';
import type { Collection, Paginator, Series } from '@/types/models';

interface Props {
    collection: Collection;
    series: Paginator<Series>;
    search: string;
}

export default function AddSeries({ collection, series, search }: Props) {
    const path = `/collections/${collection.id}/series`;
    return (
        <>
            <PageHeader
                title={`Add to ${collection.name}`}
                description="Only series outside this collection are shown."
                actions={
                    <Link href="/collections" className={buttonClass('primary')}>
                        Done
                    </Link>
                }
            />
            <Form key={search} action={path} method="get" role="search" className="flex max-w-xl items-center gap-3">
                <input
                    type="search"
                    aria-label="Search series"
                    name="q"
                    maxLength={200}
                    placeholder="Search titles"
                    defaultValue={search}
                    className={`${inputClass} min-w-0 flex-1`}
                />
                <Button type="submit">Search</Button>
                {search && (
                    <Link href={path} className={textLinkClass}>
                        Clear
                    </Link>
                )}
            </Form>
            {series.data.length ? (
                <SeriesGrid>
                    {series.data.map((entry) => (
                        <li key={entry.id} className="flex flex-col justify-between gap-3">
                            <SeriesCard series={entry} />
                            <ActionButton href={path} data={{ series_id: entry.id }} aria-label={`Add ${entry.title}`}>
                                Add
                            </ActionButton>
                        </li>
                    ))}
                </SeriesGrid>
            ) : (
                <Empty title={search ? 'No more matches' : 'No more series to add'}>
                    {(search || series.current_page > 1) && (
                        <Link href={path} className={textLinkClass}>
                            Browse from the start
                        </Link>
                    )}
                </Empty>
            )}
            <Pagination page={series} />
        </>
    );
}

AddSeries.layout = AppLayout;
