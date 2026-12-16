import { ActionButton } from '@/components/Button';
import { ProgressBar } from '@/components/Progress';
import { formatNumber } from '@/lib/format';
import type { JobRun } from '@/types/models';

export function isActive(run: JobRun): boolean {
    return run.status === 'queued' || run.status === 'running';
}

export function RunProgress({ run }: { run: JobRun }) {
    if (run.total > 0) {
        return (
            <div className="flex flex-col gap-1.5">
                <ProgressBar value={run.progress} max={run.total} label={`Progress of ${run.label}`} />
                <span className="text-xs whitespace-nowrap text-muted tabular-nums">
                    {formatNumber(run.progress)} of {formatNumber(run.total)}
                </span>
            </div>
        );
    }

    if (run.status === 'running') {
        return <ProgressBar value={0} max={0} indeterminate label={`${run.label} is running`} />;
    }

    return <span className="text-subtle">-</span>;
}

export function RunActions({ run }: { run: JobRun }) {
    if (isActive(run)) {
        return run.cancel_requested_at ? (
            <span className="text-xs text-muted">Stopping at the next checkpoint</span>
        ) : (
            <ActionButton size="sm" href={`/jobs/${run.id}/cancellation`} aria-label={`Cancel ${run.label}`}>
                Cancel
            </ActionButton>
        );
    }

    if ((run.status === 'failed' || run.status === 'cancelled') && run.subject_id !== null) {
        return (
            <ActionButton size="sm" href={`/jobs/${run.id}/retry`} aria-label={`Retry ${run.label}`}>
                Retry
            </ActionButton>
        );
    }

    return null;
}
