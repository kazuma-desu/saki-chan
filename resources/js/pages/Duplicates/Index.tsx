import { Link, usePage } from '@inertiajs/react';
import { ShieldCheck } from 'lucide-react';
import { useState } from 'react';
import type { ReactNode } from 'react';

import { Badge, StatusBadge } from '@/components/Badge';
import { ActionButton, Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { Empty, PageHeader, Panel, Section } from '@/components/Page';
import { Time } from '@/components/Time';
import AppLayout from '@/layouts/AppLayout';
import { basename, formatBytes, plural } from '@/lib/format';
import type { Release } from '@/types/models';

import { Comparison } from './Comparison';
import { FileAction } from './FileAction';
import type { Detail } from './FileAction';

interface Group {
    pages_hash: string;
    exact: boolean;
    releases: Release[];
}

interface Props {
    groups: Group[] | null;
    quarantined: Release[];
    details: Record<number, Detail>;
    shorter: Release[];
}

function ReleaseFacts({ release, detail, children }: { release: Release; detail?: Detail; children?: ReactNode }) {
    const { profile } = usePage().props;
    return (
        <div className="flex min-w-0 flex-1 basis-72 flex-col gap-2">
            <p className="font-mono text-xs wrap-anywhere">{release.path}</p>
            <div className="flex flex-wrap items-center gap-2 text-xs text-muted tabular-nums">
                <StatusBadge status={release.status} />
                {release.preferred && <Badge tone="accent">Preferred</Badge>}
                {release.library && <span>{release.library.name}</span>}
                <span>{formatBytes(release.size)}</span>
                <span>{plural(release.page_count, 'page')}</span>
                <span>{release.kind}</span>
                <span>{release.language ?? 'Unknown language'}</span>
                {release.work && <span>{release.work.title}</span>}
            </div>
            {profile && detail && (
                <p className="text-xs text-muted">
                    {profile.name}:{' '}
                    {detail.progress
                        ? detail.progress.completed
                            ? 'Completed'
                            : `Page ${detail.progress.page + 1}`
                        : 'Unread'}
                    {' · '}
                    {plural(detail.bookmarks, 'bookmark')}
                </p>
            )}
            {detail?.blocked && <p className="text-xs wrap-anywhere text-danger">{detail.blocked}</p>}
            {children}
        </div>
    );
}

function savings(group: Group, details: Props['details']) {
    const ready = group.releases.filter((r) => r.status === 'ready' && r.page_count > 0 && !details[r.id]?.blocked);
    const keep = ready.find((r) => r.preferred) ?? ready[0];
    if (!keep) return null;
    const bytes = group.releases.reduce(
        (sum, r) =>
            sum +
            (r.id !== keep.id && !details[r.id]?.blocked && (r.status === 'ready' || r.status === 'quarantined')
                ? r.size
                : 0),
        0,
    );
    return bytes > 0 ? `Estimated savings after purge: ${formatBytes(bytes)} if you keep ${keep.path}.` : null;
}

export default function Index({ groups, quarantined, details, shorter }: Props) {
    const [selected, select] = useState<number | null>(null);
    const duplicates = groups ?? [];
    const releases = duplicates.flatMap((g) => g.releases);
    const target = [...quarantined, ...releases].find((r) => r.id === selected);
    const detail = target && details[target.id];
    const { errors, profile } = usePage().props;

    return (
        <>
            <PageHeader title="Duplicates" />

            <Panel className="flex items-start gap-3 p-4">
                <ShieldCheck aria-hidden className="mt-0.5 size-5 shrink-0 text-success" />
                <p className="measure">
                    Saki never deletes a file on its own. Quarantine moves a file into a holding folder inside its
                    library, and Restore puts it back. Only Purge deletes, and only after you type the file name.
                </p>
            </Panel>
            {!profile && (
                <Link href="/profiles" className="underline">
                    Choose a profile to see and transfer reading progress.
                </Link>
            )}
            {!target && errors.release && (
                <p role="alert" className="text-danger">
                    {errors.release}
                </p>
            )}

            <Section title="Duplicate groups">
                {duplicates.length === 0 ? (
                    <Empty title="No duplicates found">
                        <p>Releases are compared by their pages once a library has been hashed.</p>
                    </Empty>
                ) : (
                    <div className="flex flex-col gap-4">
                        {duplicates.map((group) => (
                            <Panel key={group.pages_hash}>
                                <div className="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 pt-4 pb-1">
                                    <h3 className="text-lg font-semibold wrap-anywhere">
                                        {group.releases[0]?.series?.title ?? 'Unknown series'}
                                    </h3>
                                    <Badge tone={group.exact ? 'info' : 'warning'}>
                                        {group.exact ? 'Identical files' : 'Same pages, different files'}
                                    </Badge>
                                </div>
                                <p className="px-4 text-sm wrap-anywhere text-muted">
                                    {group.exact
                                        ? 'The content hashes match.'
                                        : 'The ordered page hashes match, but the file contents differ.'}{' '}
                                    {savings(group, details)}
                                </p>
                                <Comparison releases={group.releases} />
                                <ul className="divide-y divide-line">
                                    {group.releases.map((release) => (
                                        <li
                                            key={release.id}
                                            className="flex flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3"
                                        >
                                            <ReleaseFacts release={release} detail={details[release.id]} />
                                            <div className="flex flex-wrap gap-2">
                                                <ActionButton
                                                    size="sm"
                                                    href={`/releases/${release.id}/preference`}
                                                    disabled={release.preferred || release.status !== 'ready'}
                                                    aria-label={`Prefer ${basename(release.path)}`}
                                                >
                                                    Prefer
                                                </ActionButton>
                                                <Button
                                                    size="sm"
                                                    onClick={() => select(release.id)}
                                                    disabled={
                                                        release.status === 'quarantined' ||
                                                        !!details[release.id]?.blocked
                                                    }
                                                    aria-label={`Quarantine ${basename(release.path)}`}
                                                >
                                                    Quarantine
                                                </Button>
                                            </div>
                                        </li>
                                    ))}
                                </ul>
                            </Panel>
                        ))}
                    </div>
                )}
            </Section>

            {shorter.length > 0 && (
                <Section
                    title="Possibly incomplete"
                    description="These have fewer pages than another release of the same work. They may be different editions, not duplicates."
                >
                    <Panel>
                        <ul className="divide-y divide-line">
                            {shorter.map((release) => (
                                <li key={release.id} className="p-4">
                                    <ReleaseFacts release={release}>
                                        <Link href={`/series/${release.series_id}`} className="text-sm underline">
                                            Review {release.series?.title}
                                        </Link>
                                    </ReleaseFacts>
                                </li>
                            ))}
                        </ul>
                    </Panel>
                </Section>
            )}
            <Section title="Quarantine">
                {quarantined.length === 0 ? (
                    <p className="text-muted">Nothing is in quarantine.</p>
                ) : (
                    <Panel>
                        <ul className="divide-y divide-line">
                            {quarantined.map((release) => (
                                <li key={release.id} className="flex flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3">
                                    <ReleaseFacts release={release} detail={details[release.id]}>
                                        <p className="text-xs wrap-anywhere text-muted">
                                            {release.series?.title} - quarantined{' '}
                                            <Time value={release.quarantined_at} />
                                        </p>
                                    </ReleaseFacts>
                                    <div className="flex flex-wrap gap-2">
                                        <ActionButton
                                            size="sm"
                                            href={`/releases/${release.id}/quarantine`}
                                            method="delete"
                                            aria-label={`Restore ${basename(release.path)}`}
                                        >
                                            Restore
                                        </ActionButton>
                                        <Button
                                            size="sm"
                                            variant="danger"
                                            disabled={!!details[release.id]?.blocked}
                                            onClick={() => select(release.id)}
                                            aria-label={`Purge ${basename(release.path)}`}
                                        >
                                            Purge
                                        </Button>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    </Panel>
                )}
            </Section>

            <Dialog
                open={!!target}
                onClose={() => select(null)}
                title={target?.status === 'quarantined' ? 'Delete permanently?' : 'Move to quarantine?'}
            >
                {target && detail && (
                    <FileAction release={target} detail={detail} releases={releases} onClose={() => select(null)} />
                )}
            </Dialog>
        </>
    );
}

Index.layout = AppLayout;
