import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';

import { StatusBadge } from '@/components/Badge';
import { buttonClass } from '@/components/Button';
import { PageHeader, Panel, Section, Table } from '@/components/Page';
import { Poll } from '@/components/Poll';
import { RunActions, RunProgress, isActive } from '@/components/RunActions';
import { Time } from '@/components/Time';
import AppLayout from '@/layouts/AppLayout';
import type { JobAttempt, JobRun } from '@/types/models';

interface Props {
    run: JobRun;
    attempts: JobAttempt[];
}

export default function Show({ run, attempts }: Props) {
    return (
        <>
            {isActive(run) && <Poll only={['run', 'attempts']} />}

            <Link href="/jobs" className={`${buttonClass('ghost', 'sm')} self-start`}>
                <ArrowLeft aria-hidden className="size-4" />
                All jobs
            </Link>

            <PageHeader
                title={run.label}
                actions={
                    <>
                        <StatusBadge status={run.status} />
                        <RunActions run={run} />
                    </>
                }
            />

            <Panel className="p-4 sm:p-6">
                <dl className="grid gap-x-8 gap-y-4 sm:grid-cols-2 lg:grid-cols-3">
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Kind</dt>
                        <dd className="font-mono text-xs">{run.kind}</dd>
                    </div>
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Progress</dt>
                        <dd>
                            <RunProgress run={run} />
                        </dd>
                    </div>
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Attempts</dt>
                        <dd className="tabular-nums">{run.attempts}</dd>
                    </div>
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Queued</dt>
                        <dd>
                            <Time value={run.created_at} />
                        </dd>
                    </div>
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Started</dt>
                        <dd>
                            <Time value={run.started_at} />
                        </dd>
                    </div>
                    <div className="flex flex-col gap-1">
                        <dt className="text-xs font-medium text-muted">Finished</dt>
                        <dd>
                            <Time value={run.finished_at} />
                        </dd>
                    </div>
                    {run.message && (
                        <div className="flex flex-col gap-1 sm:col-span-2 lg:col-span-3">
                            <dt className="text-xs font-medium text-muted">Last message</dt>
                            <dd className="wrap-anywhere">{run.message}</dd>
                        </div>
                    )}
                    {run.error && (
                        <div className="flex flex-col gap-1 sm:col-span-2 lg:col-span-3">
                            <dt className="text-xs font-medium text-muted">Error</dt>
                            <dd className="wrap-anywhere text-danger">{run.error}</dd>
                        </div>
                    )}
                </dl>
            </Panel>

            <Section title="Attempts">
                {attempts.length === 0 ? (
                    <p className="text-muted">No worker has picked this job up yet.</p>
                ) : (
                    <Table label="Attempt history">
                        <thead>
                            <tr>
                                <th scope="col">Attempt</th>
                                <th scope="col">Status</th>
                                <th scope="col">Started</th>
                                <th scope="col">Finished</th>
                                <th scope="col">Error</th>
                            </tr>
                        </thead>
                        <tbody>
                            {attempts.map((attempt) => (
                                <tr key={attempt.id}>
                                    <td className="tabular-nums">{attempt.number}</td>
                                    <td>
                                        <StatusBadge status={attempt.status} />
                                    </td>
                                    <td className="text-muted">
                                        <Time value={attempt.started_at} />
                                    </td>
                                    <td className="text-muted">
                                        <Time value={attempt.finished_at} />
                                    </td>
                                    <td className="min-w-48 text-xs wrap-anywhere text-danger">{attempt.error}</td>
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
