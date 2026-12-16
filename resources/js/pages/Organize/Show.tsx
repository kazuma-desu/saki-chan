import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { useState } from 'react';

import { StatusBadge } from '@/components/Badge';
import { ActionButton, buttonClass } from '@/components/Button';
import { Empty, PageHeader, Panel, Section, Table } from '@/components/Page';
import { Poll } from '@/components/Poll';
import { Time } from '@/components/Time';
import AppLayout from '@/layouts/AppLayout';
import { plural } from '@/lib/format';
import type { Library, OrganizeBatch, OrganizeMove } from '@/types/models';

interface Props {
    batch: OrganizeBatch;
    library: Library;
    moves: OrganizeMove[];
}

export default function Show({ batch, library, moves }: Props) {
    const [queuedAt, setQueuedAt] = useState<string | null>(null);
    const queued = queuedAt === batch.updated_at;
    const busy = queued || batch.status === 'applying';
    const canApply = batch.status === 'planned' || batch.status === 'failed';
    const canRevert = batch.status === 'applied' || batch.status === 'failed';
    const markQueued = () => setQueuedAt(batch.updated_at);

    return (
        <>
            <Link href="/organize" className={`${buttonClass('ghost', 'sm')} self-start`}>
                <ArrowLeft aria-hidden className="size-4" />
                All plans
            </Link>

            <PageHeader
                title={`Plan ${batch.id}`}
                actions={
                    <>
                        <StatusBadge status={batch.status} />
                        {canRevert && (
                            <ActionButton
                                href={`/organize/${batch.id}/reversion`}
                                disabled={busy}
                                onSuccess={markQueued}
                            >
                                Revert moves
                            </ActionButton>
                        )}
                        {canApply && (
                            <ActionButton
                                variant="primary"
                                href={`/organize/${batch.id}/application`}
                                disabled={busy}
                                onSuccess={markQueued}
                            >
                                {batch.status === 'failed' ? 'Apply again' : 'Apply plan'}
                            </ActionButton>
                        )}
                    </>
                }
            />

            {busy && (
                <Panel className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                    <Poll only={['batch', 'moves']} interval={3000} />
                    <p role="status">
                        {queued
                            ? 'Queued. This page updates when the job starts. If nothing changes, check the queue worker.'
                            : 'Moving files. This page updates as each move finishes.'}
                    </p>
                    <Link href="/jobs" className={buttonClass('secondary', 'sm')}>
                        Open jobs
                    </Link>
                </Panel>
            )}

            <Panel className="p-4 sm:p-6">
                <dl className="grid gap-x-8 gap-y-4 sm:grid-cols-2">
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Library</dt>
                        <dd>{library.name}</dd>
                        <dd className="font-mono text-xs wrap-anywhere text-muted">{library.path}</dd>
                    </div>
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Template</dt>
                        <dd className="font-mono text-xs wrap-anywhere">{batch.template}</dd>
                    </div>
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Planned</dt>
                        <dd>
                            <Time value={batch.created_at} />
                        </dd>
                    </div>
                    {batch.applied_at && (
                        <div className="flex flex-col gap-1">
                            <dt className="text-xs font-medium text-muted">Applied</dt>
                            <dd>
                                <Time value={batch.applied_at} />
                            </dd>
                        </div>
                    )}
                    {batch.reverted_at && (
                        <div className="flex flex-col gap-1">
                            <dt className="text-xs font-medium text-muted">Reverted</dt>
                            <dd>
                                <Time value={batch.reverted_at} />
                            </dd>
                        </div>
                    )}
                </dl>
            </Panel>

            <Section title="Moves" description={moves.length > 0 ? plural(moves.length, 'file') : undefined}>
                {moves.length === 0 ? (
                    <Empty title="Nothing to move">
                        <p>Every file in this library already matches the template.</p>
                    </Empty>
                ) : (
                    <Table label="Planned moves">
                        <thead>
                            <tr>
                                <th scope="col">From</th>
                                <th scope="col">To</th>
                                <th scope="col">Status</th>
                            </tr>
                        </thead>
                        <tbody>
                            {moves.map((move) => (
                                <tr key={move.id}>
                                    <td className="min-w-56 font-mono text-xs wrap-anywhere text-muted">
                                        {move.from_path}
                                    </td>
                                    <td className="min-w-56 font-mono text-xs wrap-anywhere">
                                        {move.to_path}
                                        {move.error && <p className="mt-1 font-sans text-danger">{move.error}</p>}
                                    </td>
                                    <td>
                                        <StatusBadge status={move.status} />
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
            </Section>
        </>
    );
}

Show.layout = AppLayout;
