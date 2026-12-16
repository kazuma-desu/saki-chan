import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface PageHeaderProps {
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
}

export function PageHeader({ title, description, actions }: PageHeaderProps) {
    const { name } = usePage().props;

    return (
        <header className="flex flex-wrap items-end justify-between gap-4">
            <Head title={`${title} - ${name}`} />
            <div className="flex min-w-0 flex-col gap-2">
                <h1 className="font-serif text-3xl leading-tight wrap-anywhere">{title}</h1>
                {description && <p className="measure text-muted">{description}</p>}
            </div>
            {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
        </header>
    );
}

interface SectionProps {
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
    children: ReactNode;
}

export function Section({ title, description, actions, children }: SectionProps) {
    return (
        <section className="flex flex-col gap-4">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div className="flex min-w-0 flex-col gap-1">
                    <h2 className="font-serif text-2xl leading-tight">{title}</h2>
                    {description && <p className="measure text-muted">{description}</p>}
                </div>
                {actions}
            </div>
            {children}
        </section>
    );
}

export function Panel({ className = '', children }: { className?: string; children: ReactNode }) {
    return <div className={`rounded-lg border border-line bg-surface ${className}`}>{children}</div>;
}

export function Empty({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <div className="screentone flex flex-col items-center gap-2 rounded-lg border border-line px-6 py-12 text-center">
            <p className="text-base font-medium">{title}</p>
            {children && <div className="flex measure flex-col items-center gap-4 text-muted">{children}</div>}
        </div>
    );
}

export function Table({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div
            role="region"
            aria-label={label}
            tabIndex={0}
            className="scrollbar-thin relative overflow-x-auto rounded-lg border border-line bg-surface"
        >
            <table className="w-full text-left [&_tbody_tr]:border-t [&_tbody_tr]:border-line [&_td]:px-4 [&_td]:py-3 [&_td]:align-top [&_th]:px-4 [&_th]:py-3 [&_th]:text-xs [&_th]:font-medium [&_th]:whitespace-nowrap [&_th]:text-muted">
                {children}
            </table>
        </div>
    );
}
