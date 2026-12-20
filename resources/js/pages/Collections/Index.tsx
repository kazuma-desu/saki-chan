import { Form, Link } from '@inertiajs/react';

import { ActionButton, Button, buttonClass } from '@/components/Button';
import { ConfirmButton } from '@/components/Confirm';
import { Field, inputClass } from '@/components/Field';
import { Empty, PageHeader, Panel, Section } from '@/components/Page';
import { SeriesCard, SeriesGrid } from '@/components/SeriesCard';
import AppLayout from '@/layouts/AppLayout';
import { formatNumber } from '@/lib/format';
import type { Collection } from '@/types/models';

export default function Index({ collections }: { collections: Collection[] }) {
    return (
        <>
            <PageHeader title="Collections" />

            <Section title="Smart collections">
                <nav className="flex flex-wrap gap-2" aria-label="Smart collections">
                    <Link href="/library?reading=unread" className={buttonClass()}>
                        Unread
                    </Link>
                    <Link href="/library?reading=reading" className={buttonClass()}>
                        In progress
                    </Link>
                    <Link href="/library?reading=finished" className={buttonClass()}>
                        Completed
                    </Link>
                    <Link href="/library?recent=1&sort=recent" className={buttonClass()}>
                        Added in the last 30 days
                    </Link>
                    <Link href="/library?favorites=1" className={buttonClass()}>
                        Favorites
                    </Link>
                </nav>
            </Section>

            <Panel className="p-4 sm:p-6">
                <Form
                    action="/collections"
                    method="post"
                    resetOnSuccess
                    disableWhileProcessing
                    options={{ preserveScroll: true }}
                    className="flex flex-wrap items-start gap-3"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="min-w-0 flex-1 basis-64">
                                <Field label="New collection" error={errors.name}>
                                    {(control) => (
                                        <input
                                            {...control}
                                            name="name"
                                            required
                                            maxLength={100}
                                            className={inputClass}
                                        />
                                    )}
                                </Field>
                            </div>
                            <Button type="submit" variant="primary" processing={processing} className="mt-5.5">
                                Create collection
                            </Button>
                        </>
                    )}
                </Form>
            </Panel>

            {collections.length === 0 && (
                <Empty title="No collections yet">
                    <p>Create a collection to group series for this profile.</p>
                </Empty>
            )}

            {collections.map((collection) => {
                const series = collection.series ?? [];

                return (
                    <Section
                        key={collection.id}
                        title={collection.name}
                        description={`${formatNumber(series.length)} series`}
                        actions={
                            <div className="flex flex-wrap gap-2">
                                <Link
                                    href={`/collections/${collection.id}/series`}
                                    className={buttonClass()}
                                    aria-label={`Add series to ${collection.name}`}
                                >
                                    Add series
                                </Link>
                                <ConfirmButton
                                    label="Delete collection"
                                    title={`Delete ${collection.name}?`}
                                    confirmLabel="Delete collection"
                                    href={`/collections/${collection.id}`}
                                >
                                    <p>The collection is removed. The series in it stay in your library.</p>
                                </ConfirmButton>
                            </div>
                        }
                    >
                        {series.length === 0 ? (
                            <p className="text-muted">No series in this collection yet.</p>
                        ) : (
                            <SeriesGrid>
                                {series.map((entry) => (
                                    <li key={entry.id} className="flex flex-col gap-2">
                                        <SeriesCard series={entry} />
                                        <ActionButton
                                            size="sm"
                                            variant="ghost"
                                            href={`/collections/${collection.id}/series/${entry.id}`}
                                            method="delete"
                                            aria-label={`Remove ${entry.title} from ${collection.name}`}
                                            className="self-start"
                                        >
                                            Remove
                                        </ActionButton>
                                    </li>
                                ))}
                            </SeriesGrid>
                        )}
                    </Section>
                );
            })}
        </>
    );
}

Index.layout = AppLayout;
