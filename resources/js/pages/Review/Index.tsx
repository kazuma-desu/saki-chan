import { Link } from '@inertiajs/react';
import { ExternalLink, Image as ImageIcon } from 'lucide-react';
import { useState } from 'react';

import { Badge } from '@/components/Badge';
import { ActionButton, Button, textLinkClass } from '@/components/Button';
import { Cover } from '@/components/Cover';
import { Empty, PageHeader, Panel, Section } from '@/components/Page';
import { ProgressBar } from '@/components/Progress';
import { MetadataLookup } from '@/components/SeriesMetadata';
import AppLayout from '@/layouts/AppLayout';
import type { MetadataCandidate, Series } from '@/types/models';

interface Preview extends MetadataCandidate {
    explanation: { matched_title: string; similarity: number; year_points: number; score: number };
    changes: { field: string; current: string; proposed: string; locked: boolean }[];
}

interface Group {
    series: Series;
    candidates: Preview[];
}

interface Props {
    groups: Group[];
    unmatched: Series[];
}

function band(confidence: number): 'success' | 'warning' | 'danger' {
    return confidence >= 0.9 ? 'success' : confidence >= 0.7 ? 'warning' : 'danger';
}

function Candidate({ candidate, best }: { candidate: Preview; best: boolean }) {
    const [coverShown, setCoverShown] = useState(false);
    const { alt_titles, description, type, url, cover_url } = candidate.payload;
    const { matched_title, similarity, year_points, score } = candidate.explanation;
    const percent = Math.round(score * 1000) / 10;

    return (
        <li className="flex flex-col gap-3 p-4">
            <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                <h3 className="text-lg font-semibold wrap-anywhere">{candidate.title}</h3>
                {candidate.year && <span className="text-muted tabular-nums">{candidate.year}</span>}
                {type && <Badge>{type}</Badge>}
                <span className="text-xs text-muted">
                    {candidate.provider === 'comicinfo'
                        ? 'ComicInfo.xml'
                        : `${candidate.provider} #${candidate.external_id}`}
                    {candidate.enrichment_only ? ' - Enrichment only' : ''}
                </span>
            </div>

            <div className="flex max-w-sm items-center gap-3">
                <ProgressBar value={percent} max={100} tone={band(score)} label={`Confidence for ${candidate.title}`} />
                <span className="text-xs whitespace-nowrap text-muted tabular-nums">{percent}% match</span>
            </div>
            <p className="text-sm wrap-anywhere text-muted">
                {matched_title === candidate.title ? 'Title' : `Alternate title “${matched_title}”`}:{' '}
                {Math.round(similarity * 1000) / 10}% similar.{' '}
                {year_points === 0
                    ? 'No year adjustment.'
                    : year_points > 0
                      ? `Same year: +${year_points} points, capped at 100%.`
                      : `Years differ by more than one: ${year_points} points, with a minimum of 0%.`}
            </p>

            {alt_titles && alt_titles.length > 0 && (
                <p className="text-xs wrap-anywhere text-muted">Also known as: {alt_titles.join(', ')}</p>
            )}
            {description && !candidate.changes.some((change) => change.field === 'description') && (
                <p className="line-clamp-3 measure text-muted">{description}</p>
            )}
            {candidate.changes.length > 0 && (
                <details>
                    <summary className="cursor-pointer text-sm font-medium">
                        Compare fields ({candidate.changes.length})
                    </summary>
                    <table className="mt-2 w-full table-fixed text-left text-sm wrap-anywhere">
                        <thead>
                            <tr>
                                <th className="w-1/4">Field</th>
                                <th>Library</th>
                                <th>Provider</th>
                            </tr>
                        </thead>
                        <tbody>
                            {candidate.changes.map(({ field, current, proposed, locked }) => (
                                <tr key={field} className="border-t border-line align-top">
                                    <th scope="row" className="py-2 pr-2 font-medium">
                                        <span className="capitalize">{field}</span>
                                        <span className="block text-xs text-muted">
                                            {locked
                                                ? 'Keep local'
                                                : field === 'tags' || field === 'creators'
                                                  ? 'Merge'
                                                  : 'Update'}
                                        </span>
                                    </th>
                                    <td className="py-2 pr-2 whitespace-pre-line">{current || 'Not set'}</td>
                                    <td className="py-2 whitespace-pre-line">{proposed}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </details>
            )}

            {coverShown && cover_url && (
                <img
                    src={cover_url}
                    alt={`Cover of ${candidate.title} from ${candidate.provider}`}
                    loading="lazy"
                    referrerPolicy="no-referrer"
                    className="w-32 rounded-sm"
                />
            )}

            <div className="flex flex-wrap items-center gap-2">
                <ActionButton
                    variant={best ? 'primary' : 'secondary'}
                    size="sm"
                    href={`/candidates/${candidate.id}/acceptance`}
                    aria-label={`${candidate.enrichment_only ? 'Apply enrichment to' : 'Accept'} ${candidate.title}`}
                >
                    {candidate.enrichment_only ? 'Apply enrichment' : 'Accept'}
                </ActionButton>
                <ActionButton
                    variant="ghost"
                    size="sm"
                    href={`/candidates/${candidate.id}/rejection`}
                    aria-label={`Reject ${candidate.title}`}
                >
                    Reject
                </ActionButton>
                {cover_url && !coverShown && (
                    <Button variant="ghost" size="sm" onClick={() => setCoverShown(true)}>
                        <ImageIcon aria-hidden className="size-4" />
                        Show cover
                    </Button>
                )}
                {url && (
                    <a
                        href={url}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex min-h-8 items-center gap-1 rounded-md px-2 text-xs text-muted underline hover:text-fg pointer-coarse:min-h-11"
                    >
                        Provider page
                        <ExternalLink aria-hidden className="size-3" />
                    </a>
                )}
            </div>
        </li>
    );
}

export default function Index({ groups, unmatched }: Props) {
    return (
        <>
            <PageHeader
                title="Review"
                description="Showing the top three candidates per series. Check the source and compare fields before accepting. Providers may return more details when linked. Manage locks on the series page."
            />

            {groups.length === 0 && unmatched.length === 0 && (
                <Empty title="Nothing to review">
                    <p>Every series is matched or has no candidate waiting.</p>
                </Empty>
            )}

            {groups.map(({ series, candidates }) => (
                <section key={series.id} className="flex flex-col gap-4">
                    <h2 className="font-serif text-2xl leading-tight wrap-anywhere">
                        <Link href={`/series/${series.id}`} className="hover:underline">
                            {series.title}
                        </Link>
                    </h2>
                    <details>
                        <summary className="mb-2 cursor-pointer text-sm text-muted">Try an ID or local file</summary>
                        <MetadataLookup seriesId={series.id} />
                    </details>
                    <div className="flex gap-6">
                        <Cover series={series} className="hidden w-32 shrink-0 self-start sm:block" />
                        <Panel className="min-w-0 flex-1">
                            <ul className="divide-y divide-line">
                                {candidates.map((candidate, at) => (
                                    <Candidate key={candidate.id} candidate={candidate} best={at === 0} />
                                ))}
                            </ul>
                        </Panel>
                    </div>
                </section>
            ))}

            {unmatched.length > 0 && (
                <Section
                    title="No candidates"
                    description="These series have no match yet. Ask the providers again after renaming a folder or enabling a provider."
                >
                    <Panel>
                        <ul className="divide-y divide-line">
                            {unmatched.map((series) => (
                                <li
                                    key={series.id}
                                    className="flex flex-wrap items-center justify-between gap-4 px-4 py-2"
                                >
                                    <Link href={`/series/${series.id}`} className={`${textLinkClass} min-w-0`}>
                                        {series.title}
                                    </Link>
                                    <ActionButton
                                        size="sm"
                                        href={`/series/${series.id}/matches`}
                                        aria-label={`Re-query ${series.title}`}
                                    >
                                        Re-query
                                    </ActionButton>
                                    <details className="w-full">
                                        <summary className="mb-2 cursor-pointer text-sm text-muted">
                                            Try an ID or local file
                                        </summary>
                                        <MetadataLookup seriesId={series.id} />
                                    </details>
                                </li>
                            ))}
                        </ul>
                    </Panel>
                </Section>
            )}
        </>
    );
}

Index.layout = AppLayout;
