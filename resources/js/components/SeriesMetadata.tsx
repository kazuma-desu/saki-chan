import { Form } from '@inertiajs/react';

import { Button } from '@/components/Button';
import { Checkbox, Field, inputClass } from '@/components/Field';
import { Panel } from '@/components/Page';

const fields = ['description', 'year', 'status', 'tags', 'creators'] as const;
export type MetadataLocks = Record<(typeof fields)[number], boolean>;

export function MetadataLookup({ seriesId }: { seriesId: number }) {
    const action = `/series/${seriesId}/metadata-candidates`;

    return (
        <div className="flex flex-wrap items-start gap-4">
            <Form action={action} method="post" disableWhileProcessing options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <div className="flex flex-wrap items-start gap-2">
                        <input type="hidden" name="provider" value="mangaupdates" />
                        <Field label="MangaUpdates series ID" error={errors.external_id ?? errors.provider}>
                            {(control) => (
                                <input
                                    {...control}
                                    className={`${inputClass} w-full`}
                                    name="external_id"
                                    required
                                    inputMode="numeric"
                                    pattern="[1-9][0-9]*"
                                    maxLength={19}
                                />
                            )}
                        </Field>
                        <Button type="submit" processing={processing} className="mt-5.5">
                            Look up ID
                        </Button>
                    </div>
                )}
            </Form>
            <Form action={action} method="post" disableWhileProcessing options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <div className="flex flex-col items-start gap-1.5">
                        <input type="hidden" name="provider" value="comicinfo" />
                        <span className="text-xs font-medium text-muted">Local file</span>
                        <Button type="submit" processing={processing}>
                            Read ComicInfo.xml
                        </Button>
                        {errors.provider && <p className="text-xs text-danger">{errors.provider}</p>}
                    </div>
                )}
            </Form>
        </div>
    );
}

export function SeriesMetadata({ seriesId, locks }: { seriesId: number; locks: MetadataLocks }) {
    return (
        <Panel className="p-4">
            <details>
                <summary className="cursor-pointer font-semibold">Metadata sources and field locks</summary>
                <p className="mt-3 mb-4 text-muted">
                    Use a series ID or a ComicInfo.xml beside an archive or inside a page folder to add a candidate.
                </p>
                <MetadataLookup seriesId={seriesId} />
                <Form
                    key={seriesId}
                    action={`/series/${seriesId}/metadata-locks`}
                    method="put"
                    disableWhileProcessing
                    options={{ preserveScroll: true }}
                    className="mt-5"
                >
                    {({ processing }) => (
                        <>
                            <fieldset>
                                <legend>Keep these fields unchanged when linking. Titles always stay local.</legend>
                                <div className="my-2 flex flex-wrap gap-x-6">
                                    {fields.map((field) => (
                                        <Checkbox
                                            key={field}
                                            name={field}
                                            value="1"
                                            label={<span className="capitalize">{field}</span>}
                                            defaultChecked={locks[field]}
                                        />
                                    ))}
                                </div>
                            </fieldset>
                            <Button type="submit" processing={processing}>
                                Save locks
                            </Button>
                        </>
                    )}
                </Form>
            </details>
        </Panel>
    );
}
