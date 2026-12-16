import type { ReactNode } from 'react';

export type Tone = 'neutral' | 'accent' | 'success' | 'warning' | 'danger' | 'info';

const tones: Record<Tone, string> = {
    neutral: 'bg-fg/8 text-muted',
    accent: 'bg-accent/15 text-accent',
    success: 'bg-success/15 text-success',
    warning: 'bg-warning/15 text-warning',
    danger: 'bg-danger/15 text-danger',
    info: 'bg-info/15 text-info',
};

export function Badge({ tone = 'neutral', children }: { tone?: Tone; children: ReactNode }) {
    return (
        <span
            className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ${tones[tone]}`}
        >
            {children}
        </span>
    );
}

const statuses: Record<string, [Tone, string]> = {
    ready: ['success', 'Ready'],
    pending: ['info', 'Pending'],
    error: ['danger', 'Error'],
    missing: ['warning', 'Missing'],
    quarantined: ['neutral', 'Quarantined'],
    queued: ['info', 'Queued'],
    running: ['accent', 'Running'],
    succeeded: ['success', 'Succeeded'],
    failed: ['danger', 'Failed'],
    cancelled: ['neutral', 'Cancelled'],
    planned: ['info', 'Planned'],
    applying: ['accent', 'Applying'],
    applied: ['success', 'Applied'],
    reverted: ['neutral', 'Reverted'],
    moved: ['success', 'Moved'],
    skipped: ['neutral', 'Skipped'],
    unmatched: ['neutral', 'Unmatched'],
    review: ['warning', 'Needs review'],
    matched: ['success', 'Matched'],
    no_match: ['neutral', 'No match'],
};

export function statusLabel(status: string): string {
    return statuses[status]?.[1] ?? status;
}

export function StatusBadge({ status }: { status: string }) {
    const [tone, label] = statuses[status] ?? ['neutral', status];

    return <Badge tone={tone}>{label}</Badge>;
}
