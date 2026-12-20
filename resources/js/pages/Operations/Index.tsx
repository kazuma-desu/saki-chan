import { Deferred, Link, useForm } from '@inertiajs/react';
import { CircleCheck, Download } from 'lucide-react';
import { useRef } from 'react';
import type { FormEvent } from 'react';

import { Badge, statusLabel } from '@/components/Badge';
import type { Tone } from '@/components/Badge';
import { Button, buttonClass, textLinkClass } from '@/components/Button';
import { Field, inputClass } from '@/components/Field';
import { PageHeader, Panel, Section, Table } from '@/components/Page';
import { ProgressBar } from '@/components/Progress';
import AppLayout from '@/layouts/AppLayout';
import { formatBytes, formatNumber, plural } from '@/lib/format';

interface Count {
    label: string;
    count: number;
}

interface Stats {
    series: number;
    works: number;
    releases: number;
    pages: number;
    bytes: number;
    profiles: number;
    by_status: Count[];
    by_language: Count[];
    by_match: Count[];
    per_library: { name: string; releases: number; bytes: number }[];
    duplicate_groups: number;
    review_queue: number;
}

interface Issue {
    kind: string;
    release_id: number | null;
    series_id: number | null;
    subject: string;
    detail: string;
}

interface Props {
    stats: Stats;
    issues?: Issue[];
}

const issueKinds: Record<string, [Tone, string]> = {
    unreadable: ['danger', 'Unreadable'],
    missing: ['warning', 'Missing'],
    vanished: ['warning', 'Gone from disk'],
    'quarantine-lost': ['danger', 'Quarantine copy lost'],
    'quarantine-conflict': ['warning', 'Restore path occupied'],
    'volume-gap': ['warning', 'Possible volume gap'],
    'empty-series': ['neutral', 'Empty series'],
    'preferred-conflict': ['warning', 'Preferred conflict'],
};

interface Bar {
    label: string;
    value: number;
    detail?: string;
}

function BarList({ title, bars }: { title: string; bars: Bar[] }) {
    const max = Math.max(1, ...bars.map((bar) => bar.value));

    return (
        <Panel className="flex flex-col gap-3 p-4">
            <h3 className="text-lg font-semibold">{title}</h3>
            {bars.length === 0 ? (
                <p className="text-muted">Nothing to count yet.</p>
            ) : (
                <ul className="flex flex-col gap-3">
                    {bars.map((bar) => (
                        <li key={bar.label} className="flex flex-col gap-1.5">
                            <div className="flex flex-wrap items-baseline justify-between gap-x-3">
                                <span className="min-w-0 wrap-anywhere">{bar.label}</span>
                                <span className="text-xs text-muted tabular-nums">
                                    {bar.detail ?? formatNumber(bar.value)}
                                </span>
                            </div>
                            <ProgressBar value={bar.value} max={max} />
                        </li>
                    ))}
                </ul>
            )}
        </Panel>
    );
}

function Issues({ issues }: { issues: Issue[] }) {
    if (issues.length === 0) {
        return (
            <Panel className="flex items-center gap-3 p-4">
                <CircleCheck aria-hidden className="size-5 shrink-0 text-success" />
                <p>No problems found. Every release in the catalog matches what is on disk.</p>
            </Panel>
        );
    }

    return (
        <Table label="Integrity issues">
            <thead>
                <tr>
                    <th scope="col">Problem</th>
                    <th scope="col">Subject</th>
                    <th scope="col">Detail</th>
                </tr>
            </thead>
            <tbody>
                {issues.map((issue) => {
                    const [tone, label] = issueKinds[issue.kind] ?? ['neutral', issue.kind];

                    return (
                        <tr key={`${issue.kind}:${issue.release_id ?? issue.series_id ?? issue.subject}`}>
                            <td>
                                <Badge tone={tone}>{label}</Badge>
                            </td>
                            <td className="min-w-56 font-mono text-xs wrap-anywhere">
                                {issue.series_id ? (
                                    <Link
                                        href={`/series/${issue.series_id}`}
                                        className={`${textLinkClass} font-sans text-sm`}
                                    >
                                        {issue.subject}
                                    </Link>
                                ) : (
                                    issue.subject
                                )}
                            </td>
                            <td className="min-w-48 wrap-anywhere text-muted">{issue.detail}</td>
                        </tr>
                    );
                })}
            </tbody>
        </Table>
    );
}

function ImportForm() {
    const form = useForm<{ file: File | null; restore_settings: boolean }>({ file: null, restore_settings: false });
    const input = useRef<HTMLInputElement>(null);

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/operations/import', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                if (input.current) {
                    input.current.value = '';
                }
            },
        });
    }

    return (
        <form onSubmit={submit} className="flex flex-col gap-4">
            <Field
                label="Catalog export file"
                error={form.errors.file}
                hint="Import merges by library path, series key and release path. Local quarantine is preserved. A backup’s quarantine copy is linked only if its contents can be verified on disk."
            >
                {(control) => (
                    <input
                        {...control}
                        ref={input}
                        type="file"
                        accept="application/json,.json"
                        required
                        onChange={(event) => form.setData('file', event.target.files?.[0] ?? null)}
                        className={`${inputClass} py-1.5 text-muted file:mr-3 file:rounded-sm file:border-0 file:bg-fg/10 file:px-3 file:py-1 file:text-fg`}
                    />
                )}
            </Field>
            <label className="flex items-start gap-2">
                <input
                    type="checkbox"
                    checked={form.data.restore_settings}
                    onChange={(event) => form.setData('restore_settings', event.target.checked)}
                />
                Replace local naming, scan interval and auto-link settings with the backup’s settings
            </label>
            {form.progress && <ProgressBar value={form.progress.percentage ?? 0} max={100} label="Upload progress" />}
            <div>
                <Button type="submit" processing={form.processing} disabled={!form.data.file}>
                    Import catalog
                </Button>
            </div>
        </form>
    );
}

export default function Index({ stats, issues }: Props) {
    const totals: [string, string][] = [
        ['Series', formatNumber(stats.series)],
        ['Works', formatNumber(stats.works)],
        ['Releases', formatNumber(stats.releases)],
        ['Pages', formatNumber(stats.pages)],
        ['On disk', formatBytes(stats.bytes)],
        ['Profiles', formatNumber(stats.profiles)],
    ];
    const counted = (rows: Count[], label = (raw: string) => raw) =>
        rows.map((row) => ({ label: label(row.label), value: row.count }));

    return (
        <>
            <PageHeader title="Operations" />

            <dl className="grid grid-cols-2 gap-px overflow-hidden rounded-lg border border-line bg-line sm:grid-cols-3 lg:grid-cols-6">
                {totals.map(([label, value]) => (
                    <div key={label} className="flex flex-col gap-1 bg-surface p-4">
                        <dt className="text-xs text-muted">{label}</dt>
                        <dd className="text-lg font-semibold tabular-nums">{value}</dd>
                    </div>
                ))}
            </dl>

            <Section title="Needs attention">
                <Panel>
                    <ul className="divide-y divide-line">
                        <li className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                            <span className="tabular-nums">{plural(stats.duplicate_groups, 'duplicate group')}</span>
                            <Link href="/duplicates" className={buttonClass('secondary', 'sm')}>
                                Open duplicates
                            </Link>
                        </li>
                        <li className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                            <span className="tabular-nums">
                                {plural(stats.review_queue, 'metadata candidate')} waiting for review
                            </span>
                            <Link href="/review" className={buttonClass('secondary', 'sm')}>
                                Open review
                            </Link>
                        </li>
                    </ul>
                </Panel>
            </Section>

            <Section title="Catalog breakdown">
                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                    <BarList title="Release status" bars={counted(stats.by_status, statusLabel)} />
                    <BarList title="Series language" bars={counted(stats.by_language)} />
                    <BarList title="Match state" bars={counted(stats.by_match, statusLabel)} />
                    <BarList
                        title="Libraries"
                        bars={stats.per_library.map((library) => ({
                            label: library.name,
                            value: library.bytes,
                            detail: `${plural(library.releases, 'release')}, ${formatBytes(library.bytes)}`,
                        }))}
                    />
                </div>
            </Section>

            <Section
                title="Integrity report"
                description="Compares the catalog with the files on disk. It only reports: nothing is changed."
            >
                <Deferred
                    data="issues"
                    fallback={
                        <Panel className="flex flex-col gap-3 p-4">
                            <p role="status" className="text-muted">
                                Checking every release against the disk. A large library takes a moment.
                            </p>
                            <div aria-hidden className="flex animate-pulse flex-col gap-2">
                                <div className="h-4 w-2/3 rounded-sm bg-fg/8" />
                                <div className="h-4 w-1/2 rounded-sm bg-fg/8" />
                                <div className="h-4 w-3/5 rounded-sm bg-fg/8" />
                            </div>
                        </Panel>
                    }
                >
                    <Issues issues={issues ?? []} />
                </Deferred>
            </Section>

            <Section
                title="Backup"
                description="An export holds the catalog, reading progress, bookmarks, favorites and collections. It never contains your files."
            >
                <div className="grid gap-4 lg:grid-cols-2">
                    <Panel className="flex min-w-0 flex-col items-start gap-3 p-4 sm:p-6">
                        <h3 className="text-lg font-semibold">Export</h3>
                        <p className="measure text-muted">Downloads the whole catalog as one JSON file.</p>
                        <a href="/operations/export" download className={buttonClass()}>
                            <Download aria-hidden className="size-4" />
                            Export catalog
                        </a>
                    </Panel>
                    <Panel className="flex min-w-0 flex-col gap-3 p-4 sm:p-6">
                        <h3 className="text-lg font-semibold">Import</h3>
                        <ImportForm />
                    </Panel>
                </div>
            </Section>
        </>
    );
}

Index.layout = AppLayout;
