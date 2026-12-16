const format = new Intl.DateTimeFormat('en', { dateStyle: 'medium', timeStyle: 'short' });

export function Time({ value }: { value: string | null }) {
    if (!value) {
        return <span className="text-subtle">-</span>;
    }

    return (
        <time dateTime={value} suppressHydrationWarning className="whitespace-nowrap tabular-nums">
            {format.format(new Date(value))}
        </time>
    );
}
