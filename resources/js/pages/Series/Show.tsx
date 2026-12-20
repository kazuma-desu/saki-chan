import { Form, Head, Link, usePage } from '@inertiajs/react';
import { BookOpen, ExternalLink, FolderHeart, Heart, Pencil, ScanSearch } from 'lucide-react';
import { useState } from 'react';

import { Badge, StatusBadge } from '@/components/Badge';
import { ActionButton, Button, buttonClass } from '@/components/Button';
import { Cover } from '@/components/Cover';
import { Dialog } from '@/components/Dialog';
import { Field, inputClass } from '@/components/Field';
import { Empty, Panel, Section } from '@/components/Page';
import { ProgressBar } from '@/components/Progress';
import { SeriesActions } from '@/components/SeriesActions';
import { SeriesMetadata } from '@/components/SeriesMetadata';
import type { MetadataLocks } from '@/components/SeriesMetadata';
import AppLayout from '@/layouts/AppLayout';
import { basename, formatBytes, plural, workLabel } from '@/lib/format';
import type { ReadingProgress, Release, Series, Tag, Work } from '@/types/models';

interface Membership {
    id: number;
    name: string;
    contains: boolean;
}

interface Props {
    series: Series;
    tags: Tag[];
    circles: Tag[];
    credits: { name: string; role: string }[];
    works: Work[];
    progress: ReadingProgress[];
    favorite: boolean;
    collections: Membership[];
    pendingCandidates: number;
    metadataLocks: MetadataLocks;
}

function ReleaseRow({ release, progress }: { release: Release; progress?: ReadingProgress }) {
    const name = basename(release.path);

    return (
        <li className="flex flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3">
            <div className="flex min-w-0 flex-1 basis-72 flex-col gap-2">
                <p className="font-mono text-xs wrap-anywhere">{name}</p>
                <div className="flex flex-wrap items-center gap-2 text-xs text-muted tabular-nums">
                    <StatusBadge status={release.status} />
                    {release.preferred && <Badge tone="accent">Preferred</Badge>}
                    <span>{plural(release.page_count, 'page')}</span>
                    <span>{formatBytes(release.size)}</span>
                </div>
                {release.error && <p className="text-xs wrap-anywhere text-danger">{release.error}</p>}
            </div>
            <div className="flex w-44 flex-col gap-1.5 text-xs text-muted tabular-nums">
                {!progress && <span className="text-subtle">Not started</span>}
                {progress?.completed && <span className="text-success">Finished</span>}
                {progress && !progress.completed && (
                    <>
                        <ProgressBar
                            value={progress.page + 1}
                            max={progress.page_count}
                            label={`Progress in ${name}`}
                        />
                        <span>
                            Page {progress.page + 1} of {progress.page_count}
                        </span>
                    </>
                )}
            </div>
            {release.status === 'ready' ? (
                <Link
                    href={`/releases/${release.id}/read`}
                    aria-label={`Read ${name}`}
                    className={buttonClass('secondary', 'sm')}
                >
                    Read
                </Link>
            ) : (
                <Button size="sm" disabled aria-label={`Read ${name}`}>
                    Read
                </Button>
            )}
        </li>
    );
}

function EditDialog({ series, tags, onClose }: { series: Series; tags: Tag[]; onClose: () => void }) {
    return (
        <Form
            action={`/series/${series.id}`}
            method="put"
            disableWhileProcessing
            options={{ preserveScroll: true }}
            onSuccess={onClose}
            transform={(data) => ({
                ...data,
                description: data.description || null,
                year: data.year || null,
                status: data.status || null,
            })}
            className="flex flex-col gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <Field label="Title" error={errors.title}>
                        {(control) => (
                            <input
                                {...control}
                                name="title"
                                defaultValue={series.title}
                                required
                                maxLength={255}
                                className={inputClass}
                            />
                        )}
                    </Field>
                    <Field label="Description" error={errors.description}>
                        {(control) => (
                            <textarea
                                {...control}
                                name="description"
                                defaultValue={series.description ?? ''}
                                rows={5}
                                maxLength={10000}
                                className={`${inputClass} py-2`}
                            />
                        )}
                    </Field>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="Year" error={errors.year}>
                            {(control) => (
                                <input
                                    {...control}
                                    type="number"
                                    name="year"
                                    defaultValue={series.year ?? ''}
                                    min={1900}
                                    max={2100}
                                    className={`${inputClass} tabular-nums`}
                                />
                            )}
                        </Field>
                        <Field label="Status" error={errors.status}>
                            {(control) => (
                                <input
                                    {...control}
                                    name="status"
                                    defaultValue={series.status ?? ''}
                                    maxLength={255}
                                    className={inputClass}
                                />
                            )}
                        </Field>
                    </div>
                    <Field label="Tags" error={errors.tags} hint="Separate tags with commas.">
                        {(control) => (
                            <input
                                {...control}
                                name="tags"
                                defaultValue={tags.map((tag) => tag.name).join(', ')}
                                maxLength={2000}
                                className={inputClass}
                            />
                        )}
                    </Field>
                    <div className="flex flex-wrap justify-end gap-2">
                        <Button onClick={onClose}>Cancel</Button>
                        <Button type="submit" variant="primary" processing={processing}>
                            Save changes
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}

function CollectionsDialog({
    seriesId,
    collections,
    onClose,
}: {
    seriesId: number;
    collections: Membership[];
    onClose: () => void;
}) {
    return (
        <>
            {collections.length === 0 ? (
                <p className="text-muted">You have no collections yet. Create the first one below.</p>
            ) : (
                <ul className="divide-y divide-line">
                    {collections.map((collection) => (
                        <li key={collection.id} className="flex items-center justify-between gap-3 py-2">
                            <span className="min-w-0 truncate">{collection.name}</span>
                            {collection.contains ? (
                                <ActionButton
                                    size="sm"
                                    href={`/collections/${collection.id}/series/${seriesId}`}
                                    method="delete"
                                    aria-label={`Remove from ${collection.name}`}
                                >
                                    Remove
                                </ActionButton>
                            ) : (
                                <ActionButton
                                    size="sm"
                                    href={`/collections/${collection.id}/series`}
                                    data={{ series_id: seriesId }}
                                    aria-label={`Add to ${collection.name}`}
                                >
                                    Add
                                </ActionButton>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            <Form
                action="/collections"
                method="post"
                resetOnSuccess
                disableWhileProcessing
                options={{ preserveScroll: true }}
                className="flex items-start gap-2"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="min-w-0 flex-1">
                            <Field label="New collection" error={errors.name}>
                                {(control) => (
                                    <input {...control} name="name" required maxLength={100} className={inputClass} />
                                )}
                            </Field>
                        </div>
                        <Button type="submit" processing={processing} className="mt-5.5">
                            Create
                        </Button>
                    </>
                )}
            </Form>
            <div className="flex justify-end">
                <Button onClick={onClose}>Done</Button>
            </div>
        </>
    );
}

export default function Show({
    series,
    tags,
    circles,
    credits,
    works,
    progress,
    favorite,
    collections,
    pendingCandidates,
    metadataLocks,
}: Props) {
    const { name } = usePage().props;
    const [editing, setEditing] = useState(false);
    const [collecting, setCollecting] = useState(false);

    const progressOf = new Map(progress.map((entry) => [entry.release_id, entry]));
    const readable = works.flatMap((work) => work.releases ?? []).filter((release) => release.status === 'ready');
    const started = readable.find((release) => progressOf.get(release.id)?.completed === false);
    const resume = started ?? readable.find((release) => !progressOf.has(release.id)) ?? readable[0];

    const people = new Map<string, string[]>();
    for (const credit of credits) {
        people.set(credit.name, [...(people.get(credit.name) ?? []), credit.role]);
    }

    return (
        <>
            <Head title={`${series.title} - ${name}`} />

            <header className="flex flex-col gap-6 sm:flex-row">
                <Cover
                    key={`${series.id}:${series.updated_at}`}
                    series={series}
                    className="w-40 shrink-0 self-start sm:w-48"
                />
                <div className="flex min-w-0 flex-1 flex-col gap-4">
                    <div className="flex flex-col gap-2">
                        <h1 className="font-serif text-3xl leading-tight wrap-anywhere">{series.title}</h1>
                        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-muted">
                            {series.year && <span className="tabular-nums">{series.year}</span>}
                            {series.status && <span className="capitalize">{series.status}</span>}
                            {series.language && <span className="uppercase">{series.language}</span>}
                            <StatusBadge status={series.match_state} />
                        </div>
                    </div>

                    {(people.size > 0 || circles.length > 0) && (
                        <div className="flex flex-col gap-1 text-muted">
                            {[...people].map(([person, roles]) => (
                                <p key={person}>
                                    <Link
                                        href={`/library?artist=${encodeURIComponent(person)}`}
                                        className="text-fg underline"
                                    >
                                        {person}
                                    </Link>{' '}
                                    ({roles.join(', ')})
                                </p>
                            ))}
                            {circles.length > 0 && <p>Circle: {circles.map((circle) => circle.name).join(', ')}</p>}
                        </div>
                    )}

                    {series.description && <p className="measure whitespace-pre-line">{series.description}</p>}

                    {tags.length > 0 && (
                        <ul aria-label="Tags" className="flex flex-wrap gap-2">
                            {tags.map((tag) => (
                                <li key={tag.id}>
                                    <Link
                                        href={`/library?tag=${encodeURIComponent(tag.name)}`}
                                        className="inline-flex rounded-full bg-fg/8 px-3 py-1 text-xs text-muted hover:bg-fg/15 hover:text-fg pointer-coarse:py-3.5"
                                    >
                                        {tag.name}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}

                    <div className="flex flex-wrap gap-2">
                        {resume && (
                            <Link href={`/releases/${resume.id}/read`} className={buttonClass('primary')}>
                                <BookOpen aria-hidden className="size-4" />
                                {started ? 'Continue reading' : 'Start reading'}
                            </Link>
                        )}
                        <ActionButton
                            href={`/series/${series.id}/favorite`}
                            method={favorite ? 'delete' : 'post'}
                            aria-pressed={favorite}
                        >
                            <Heart aria-hidden className={`size-4 ${favorite ? 'fill-accent text-accent' : ''}`} />
                            Favorite
                        </ActionButton>
                        <Button onClick={() => setCollecting(true)}>
                            <FolderHeart aria-hidden className="size-4" />
                            Collections
                        </Button>
                        <ActionButton href={`/series/${series.id}/matches`}>
                            <ScanSearch aria-hidden className="size-4" />
                            Find metadata
                        </ActionButton>
                        <Button onClick={() => setEditing(true)}>
                            <Pencil aria-hidden className="size-4" />
                            Edit
                        </Button>
                        <SeriesActions key={series.id} series={series} works={works} />
                        {series.provider_url && (
                            <a
                                href={series.provider_url}
                                target="_blank"
                                rel="noreferrer"
                                className={buttonClass('ghost')}
                            >
                                Metadata source
                                <ExternalLink aria-hidden className="size-4" />
                            </a>
                        )}
                    </div>
                </div>
            </header>

            {pendingCandidates > 0 && (
                <Panel className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                    <p>Waiting for your review: {plural(pendingCandidates, 'metadata candidate')}.</p>
                    <Link href="/review" className={buttonClass('secondary', 'sm')}>
                        Open review
                    </Link>
                </Panel>
            )}

            <SeriesMetadata key={series.id} seriesId={series.id} locks={metadataLocks} />

            <Section title="Releases">
                {works.length === 0 ? (
                    <Empty title="No releases in the catalog">
                        <p>The files for this series may have moved. A library scan picks them up again.</p>
                    </Empty>
                ) : (
                    <div className="flex flex-col gap-4">
                        {works.map((work) => (
                            <Panel key={work.id}>
                                <h3 className="px-4 pt-4 pb-1 text-lg font-semibold wrap-anywhere">
                                    {workLabel(work)}
                                </h3>
                                {work.releases?.length ? (
                                    <ul className="divide-y divide-line">
                                        {work.releases.map((release) => (
                                            <ReleaseRow
                                                key={release.id}
                                                release={release}
                                                progress={progressOf.get(release.id)}
                                            />
                                        ))}
                                    </ul>
                                ) : (
                                    <p className="px-4 pb-4 text-muted">No files for this one.</p>
                                )}
                            </Panel>
                        ))}
                    </div>
                )}
            </Section>

            <Dialog open={editing} onClose={() => setEditing(false)} title="Edit series">
                <EditDialog series={series} tags={tags} onClose={() => setEditing(false)} />
            </Dialog>

            <Dialog open={collecting} onClose={() => setCollecting(false)} title="Collections">
                <CollectionsDialog
                    seriesId={series.id}
                    collections={collections}
                    onClose={() => setCollecting(false)}
                />
            </Dialog>
        </>
    );
}

Show.layout = AppLayout;
