import { Link } from '@inertiajs/react';
import { BookOpen } from 'lucide-react';

import { buttonClass } from '@/components/Button';
import { Empty, PageHeader, Panel, Section } from '@/components/Page';
import { ProgressBar } from '@/components/Progress';
import { SeriesCard, SeriesGrid } from '@/components/SeriesCard';
import AppLayout from '@/layouts/AppLayout';
import { plural, workLabel } from '@/lib/format';
import type { Bookmark, Favorite, ReadingProgress, Series } from '@/types/models';

interface Props {
    reading: ReadingProgress[];
    recent: Series[];
    favorites: Favorite[];
    bookmarks: Bookmark[];
}

export default function Dashboard({ reading, recent, favorites, bookmarks }: Props) {
    const latest = reading[0];

    if (recent.length === 0) {
        return (
            <>
                <PageHeader title="Home" />
                <Empty title="Your library is empty">
                    <p>Add a library folder and Saki scans it in the background. Nothing on disk is changed.</p>
                    <div className="flex flex-wrap justify-center gap-2">
                        <Link href="/settings" className={buttonClass('primary')}>
                            Add a library
                        </Link>
                        <Link href="/jobs" className={buttonClass()}>
                            Watch scan progress
                        </Link>
                    </div>
                </Empty>
            </>
        );
    }

    return (
        <>
            <PageHeader
                title="Home"
                actions={
                    latest?.series && (
                        <Link
                            href={`/releases/${latest.release_id}/read`}
                            aria-label={`Continue reading ${latest.series.title}`}
                            className={buttonClass('primary')}
                        >
                            <BookOpen aria-hidden className="size-4" />
                            Continue reading
                        </Link>
                    )
                }
            />

            <Section title="Continue reading">
                {reading.length === 0 ? (
                    <p className="measure text-muted">
                        Nothing in progress. Open a series from the library and it appears here with your place saved.
                    </p>
                ) : (
                    <SeriesGrid>
                        {reading.map(
                            (entry) =>
                                entry.series && (
                                    <li key={entry.id}>
                                        <SeriesCard series={entry.series} href={`/releases/${entry.release_id}/read`}>
                                            {entry.release?.work && (
                                                <span className="truncate text-xs text-muted">
                                                    {workLabel(entry.release.work)}
                                                </span>
                                            )}
                                            <ProgressBar
                                                value={entry.page + 1}
                                                max={entry.page_count}
                                                label={`Progress in ${entry.series.title}`}
                                            />
                                            <span className="text-xs text-subtle tabular-nums">
                                                Page {entry.page + 1} of {entry.page_count}
                                            </span>
                                        </SeriesCard>
                                    </li>
                                ),
                        )}
                    </SeriesGrid>
                )}
            </Section>

            <Section
                title="Recently added"
                actions={
                    <Link href="/library?sort=recent" className={buttonClass('ghost', 'sm')}>
                        Browse the library
                    </Link>
                }
            >
                <SeriesGrid>
                    {recent.map((series) => (
                        <li key={series.id}>
                            <SeriesCard series={series}>
                                <span className="text-xs text-muted tabular-nums">
                                    {plural(series.releases_count ?? 0, 'release')}
                                </span>
                            </SeriesCard>
                        </li>
                    ))}
                </SeriesGrid>
            </Section>

            {favorites.length > 0 && (
                <Section title="Favorites">
                    <SeriesGrid>
                        {favorites.map(
                            (favorite) =>
                                favorite.series && (
                                    <li key={favorite.id}>
                                        <SeriesCard series={favorite.series} />
                                    </li>
                                ),
                        )}
                    </SeriesGrid>
                </Section>
            )}

            {bookmarks.length > 0 && (
                <Section title="Bookmarks">
                    <Panel>
                        <ul className="divide-y divide-line">
                            {bookmarks.map((bookmark) => (
                                <li key={bookmark.id}>
                                    <Link
                                        href={`/releases/${bookmark.release_id}/read#p=${bookmark.page}`}
                                        className="flex flex-wrap items-baseline gap-x-4 gap-y-1 px-4 py-3 hover:bg-fg/8"
                                    >
                                        <span className="font-medium wrap-anywhere">
                                            {bookmark.release?.series?.title ?? 'Unknown series'}
                                        </span>
                                        <span className="text-muted tabular-nums">Page {bookmark.page + 1}</span>
                                        {bookmark.note && (
                                            <span className="min-w-0 flex-1 truncate text-muted">{bookmark.note}</span>
                                        )}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </Panel>
                </Section>
            )}
        </>
    );
}

Dashboard.layout = AppLayout;
