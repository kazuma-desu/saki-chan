type Tone = 'accent' | 'success' | 'warning' | 'danger';

const fills: Record<Tone, string> = {
    accent: 'bg-accent',
    success: 'bg-success',
    warning: 'bg-warning',
    danger: 'bg-danger',
};

interface ProgressBarProps {
    value: number;
    max: number;
    label?: string;
    tone?: Tone;
    indeterminate?: boolean;
}

export function ProgressBar({ value, max, label, tone = 'accent', indeterminate = false }: ProgressBarProps) {
    const percent = max > 0 ? Math.min(100, Math.round((value / max) * 100)) : 0;
    const semantics = label
        ? ({
              role: 'progressbar',
              'aria-label': label,
              'aria-valuemin': 0,
              'aria-valuemax': indeterminate ? undefined : max,
              'aria-valuenow': indeterminate ? undefined : Math.min(value, max),
          } as const)
        : ({ 'aria-hidden': true } as const);

    return (
        <div {...semantics} className="h-1.5 w-full overflow-hidden rounded-full bg-fg/10">
            <div
                className={`h-full rounded-full ${fills[tone]} ${indeterminate ? 'w-1/3 animate-sweep' : ''}`}
                style={indeterminate ? undefined : { width: `${percent}%` }}
            />
        </div>
    );
}
