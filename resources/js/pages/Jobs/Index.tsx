import { Link, router } from '@inertiajs/react';
import { echoIsConfigured, useEcho } from '@laravel/echo-react';
import { useCallback, useState } from 'react';

import { StatusBadge } from '@/components/Badge';
import { textLinkClass } from '@/components/Button';
import { inputClass } from '@/components/Field';
import { Empty, PageHeader, Table } from '@/components/Page';
import { Pagination } from '@/components/Pagination';
import { Poll } from '@/components/Poll';
import { RunActions, RunProgress, isActive } from '@/components/RunActions';
import { Time } from '@/components/Time';
import AppLayout from '@/layouts/AppLayout';
import { formatNumber } from '@/lib/format';
import type { JobRun, Paginator } from '@/types/models';

interface Props {
    runs: Paginator<JobRun>;
    queue: { waiting: number; reserved: number; failed: number };
    filters: { status: string };
}

const statuses = [
    ['queued', 'Queued'],
    ['running', 'Running'],
    ['succeeded', 'Succeeded'],
    ['failed', 'Failed'],
    ['cancelled', 'Cancelled'],
];

function LiveRuns({ onUpdate }: { onUpdate: (run: JobRun) => void }) {
    useEcho<{ run: JobRun }>('jobs', 'JobRunUpdated', ({ run }) => onUpdate(run));

    return null;
}

export default function Index({ runs, queue, filters }: Props) {
    const [live, setLive] = useState<Record<number, JobRun>>({});
    const merge = useCallback((run: JobRun) => setLive((known) => ({ ...known, [run.id]: run })), []);

    const newest = Math.max(0, ...runs.data.map((run) => run.id));
    const arrived =
        runs.current_page === 1
            ? Object.values(live)
                  .filter((run) => run.id > newest && (!filters.status || run.status === filters.status))
                  .sort((a, b) => b.id - a.id)
            : [];
    const rows = [
        ...arrived,
        ...runs.data.map((run) => {
            const update = live[run.id];

            return update && Date.parse(update.updated_at) >= Date.parse(run.updated_at) ? update : run;
        }),
    ];

    return (
        <>
            {echoIsConfigured() && <LiveRuns onUpdate={merge} />}
            {rows.some(isActive) && <Poll only={['runs', 'queue']} />}

            <PageHeader
                title="Jobs"
                actions={
                    <select
                        aria-label="Filter by status"
                        defaultValue={filters.status}
                        onChange={(event) =>
                            router.get('/jobs', event.target.value ? { status: event.target.value } : {}, {
                                preserveState: true,
                                preserveScroll: true,
                                replace: true,
                            })
                        }
                        className={inputClass}
                    >
                        <option value="">All statuses</option>
                        {statuses.map(([value, label]) => (
                            <option key={value} value={value}>
                                {label}
                            </option>
                        ))}
                    </select>
                }
            />

            <dl className="flex flex-wrap gap-x-10 gap-y-3">
                <div className="flex items-baseline gap-2">
                    <dt className="text-muted">Waiting in the queue</dt>
                    <dd className="font-semibold tabular-nums">{formatNumber(queue.waiting)}</dd>
                </div>
                <div className="flex items-baseline gap-2">
                    <dt className="text-muted">Picked up by a worker</dt>
                    <dd className="font-semibold tabular-nums">{formatNumber(queue.reserved)}</dd>
                </div>
                <div className="flex items-baseline gap-2">
                    <dt className="text-muted">Failed in the queue</dt>
                    <dd className={`font-semibold tabular-nums ${queue.failed > 0 ? 'text-danger' : ''}`}>
                        {formatNumber(queue.failed)}
                    </dd>
                </div>
            </dl>

            {rows.length === 0 ? (
                <Empty title={filters.status ? 'No jobs with this status' : 'No jobs yet'}>
                    <p>Scans, hashing, metadata lookups and file moves all show up here while they run.</p>
                </Empty>
            ) : (
                <Table label="Job runs">
                    <thead>
                        <tr>
                            <th scope="col">Job</th>
                            <th scope="col">Status</th>
                            <th scope="col">Progress</th>
                            <th scope="col">Details</th>
                            <th scope="col">Attempts</th>
                            <th scope="col">Timeline</th>
                            <th scope="col">
                                <span className="sr-only">Actions</span>
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((run) => (
                            <tr key={run.id}>
                                <td className="min-w-48">
                                    <Link href={`/jobs/${run.id}`} className={`${textLinkClass} font-medium`}>
                                        {run.label}
                                    </Link>
                                    <p className="mt-1 font-mono text-xs text-muted">{run.kind}</p>
                                </td>
                                <td>
                                    <StatusBadge status={run.status} />
                                </td>
                                <td className="min-w-36">
                                    <RunProgress run={run} />
                                </td>
                                <td className="min-w-48 text-xs wrap-anywhere">
                                    {run.message && <p className="text-muted">{run.message}</p>}
                                    {run.error && <p className="text-danger">{run.error}</p>}
                                </td>
                                <td className="tabular-nums">{run.attempts}</td>
                                <td className="text-xs text-muted">
                                    <p>
                                        Queued <Time value={run.created_at} />
                                    </p>
                                    {run.started_at && (
                                        <p>
                                            Started <Time value={run.started_at} />
                                        </p>
                                    )}
                                    {run.finished_at && (
                                        <p>
                                            Finished <Time value={run.finished_at} />
                                        </p>
                                    )}
                                </td>
                                <td>
                                    <RunActions run={run} />
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </Table>
            )}

            <Pagination page={runs} />
        </>
    );
}

Index.layout = AppLayout;
