import { Form } from '@inertiajs/react';
import { ShieldCheck } from 'lucide-react';
import { useState } from 'react';
import type { ReactNode } from 'react';

import { Badge, StatusBadge } from '@/components/Badge';
import { ActionButton, Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { Field, inputClass } from '@/components/Field';
import { Empty, PageHeader, Panel, Section } from '@/components/Page';
import { Time } from '@/components/Time';
import AppLayout from '@/layouts/AppLayout';
import { basename, formatBytes, plural } from '@/lib/format';
import type { Release } from '@/types/models';

interface Group {
    pages_hash: string;
    exact: boolean;
    releases: Release[];
}

interface Props {
    groups: Group[] | null;
    quarantined: Release[];
}

function ReleaseFacts({ release, children }: { release: Release; children?: ReactNode }) {
    return (
        <div className="flex min-w-0 flex-1 basis-72 flex-col gap-2">
            <p className="font-mono text-xs wrap-anywhere">{release.path}</p>
            <div className="flex flex-wrap items-center gap-2 text-xs text-muted tabular-nums">
                <StatusBadge status={release.status} />
                {release.preferred && <Badge tone="accent">Preferred</Badge>}
                {release.library && <span>{release.library.name}</span>}
                <span>{formatBytes(release.size)}</span>
                <span>{plural(release.page_count, 'page')}</span>
            </div>
            {children}
        </div>
    );
}

function PurgeForm({ release, onClose }: { release: Release; onClose: () => void }) {
    const fileName = basename(release.path);
    const [typed, setTyped] = useState('');

    return (
        <Form
            action={`/releases/${release.id}/purge`}
            method="post"
            disableWhileProcessing
            options={{ preserveScroll: true }}
            onSuccess={onClose}
            className="flex flex-col gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <p className="text-muted">
                        This deletes the quarantined file from disk and removes it from the catalog. It cannot be
                        restored afterwards.
                    </p>
                    <p className="rounded-md bg-fg/8 px-3 py-2 font-mono text-xs wrap-anywhere select-all">
                        {fileName}
                    </p>
                    <Field label="Type the file name to confirm" error={errors.confirm}>
                        {(control) => (
                            <input
                                {...control}
                                name="confirm"
                                value={typed}
                                onChange={(event) => setTyped(event.target.value)}
                                autoComplete="off"
                                autoCapitalize="none"
                                spellCheck={false}
                                className={`${inputClass} font-mono`}
                            />
                        )}
                    </Field>
                    <div className="flex flex-wrap justify-end gap-2">
                        <Button onClick={onClose}>Cancel</Button>
                        <Button type="submit" variant="danger" disabled={typed !== fileName} processing={processing}>
                            Delete permanently
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}

export default function Index({ groups, quarantined }: Props) {
    const [purging, setPurging] = useState<Release | null>(null);
    const duplicates = groups ?? [];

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
                                <ul className="divide-y divide-line">
                                    {group.releases.map((release) => (
                                        <li
                                            key={release.id}
                                            className="flex flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3"
                                        >
                                            <ReleaseFacts release={release} />
                                            <div className="flex flex-wrap gap-2">
                                                <ActionButton
                                                    size="sm"
                                                    href={`/releases/${release.id}/preference`}
                                                    disabled={release.preferred || release.status === 'quarantined'}
                                                    aria-label={`Prefer ${basename(release.path)}`}
                                                >
                                                    Prefer
                                                </ActionButton>
                                                <ActionButton
                                                    size="sm"
                                                    href={`/releases/${release.id}/quarantine`}
                                                    disabled={release.status === 'quarantined'}
                                                    aria-label={`Quarantine ${basename(release.path)}`}
                                                >
                                                    Quarantine
                                                </ActionButton>
                                            </div>
                                        </li>
                                    ))}
                                </ul>
                            </Panel>
                        ))}
                    </div>
                )}
            </Section>

            <Section title="Quarantine">
                {quarantined.length === 0 ? (
                    <p className="text-muted">Nothing is in quarantine.</p>
                ) : (
                    <Panel>
                        <ul className="divide-y divide-line">
                            {quarantined.map((release) => (
                                <li key={release.id} className="flex flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3">
                                    <ReleaseFacts release={release}>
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
                                            onClick={() => setPurging(release)}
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

            <Dialog open={purging !== null} onClose={() => setPurging(null)} title="Delete this file permanently?">
                {purging && <PurgeForm release={purging} onClose={() => setPurging(null)} />}
            </Dialog>
        </>
    );
}

Index.layout = AppLayout;
