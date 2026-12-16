import { Form } from '@inertiajs/react';

import { ActionButton, Button } from '@/components/Button';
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
                    <p>Create one above, then add series to it from any series page.</p>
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
                            <ConfirmButton
                                label="Delete collection"
                                title={`Delete ${collection.name}?`}
                                confirmLabel="Delete collection"
                                href={`/collections/${collection.id}`}
                            >
                                <p>The collection is removed. The series in it stay in your library.</p>
                            </ConfirmButton>
                        }
                    >
                        {series.length === 0 ? (
                            <p className="text-muted">Empty. Add series to it from a series page.</p>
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
