import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { ActionButton, Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { Checkbox, Field, inputClass } from '@/components/Field';
import { basename, workLabel } from '@/lib/format';
import type { Release, Series, Work } from '@/types/models';

interface Props {
    readonly series: Series;
    readonly works: readonly Work[];
}

export function SeriesActions({ series, works }: Props) {
    const [action, setAction] = useState<'Merge series' | 'Split works' | 'Change cover' | null>(null);
    const close = () => setAction(null);
    const url = `/series/${series.id}`;
    const releases = works
        .flatMap((work) => work.releases ?? [])
        .filter((r) => r.status === 'ready' && r.page_count > 0);

    return (
        <>
            <Button onClick={() => setAction('Change cover')}>Change cover</Button>
            {works.length > 1 && <Button onClick={() => setAction('Split works')}>Split works</Button>}
            <Button onClick={() => setAction('Merge series')}>Merge series</Button>
            <Dialog open={action !== null} title={action ?? ''} onClose={close}>
                {action === 'Change cover' ? (
                    <CoverForm url={`${url}/cover`} releases={releases} onClose={close} />
                ) : (
                    <Form
                        action={`${url}/${action === 'Merge series' ? 'merges' : 'splits'}`}
                        method="post"
                        onSuccess={close}
                        disableWhileProcessing
                        className="flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                {action === 'Merge series' ? (
                                    <>
                                        <p className="wrap-anywhere">
                                            Move all works from {series.title} (#{series.id}) into another series. Its
                                            title and existing metadata take priority. Matching works combine their
                                            releases.
                                        </p>
                                        <Field
                                            label="Destination series ID"
                                            hint="Use the number after /series/ in its address."
                                        >
                                            {(control) => (
                                                <input
                                                    {...control}
                                                    className={inputClass}
                                                    type="number"
                                                    name="target_id"
                                                    min={1}
                                                    required
                                                />
                                            )}
                                        </Field>
                                        <Checkbox
                                            required
                                            label="Remove this series from the catalog after moving its works. Files stay in place."
                                        />
                                    </>
                                ) : (
                                    <>
                                        <Field label="New series title">
                                            {(control) => (
                                                <input
                                                    {...control}
                                                    className={inputClass}
                                                    name="title"
                                                    maxLength={255}
                                                    required
                                                />
                                            )}
                                        </Field>
                                        <fieldset>
                                            <legend className="text-muted">
                                                Select works to move. Leave at least one here.
                                            </legend>
                                            {works.map((work) => (
                                                <Checkbox
                                                    key={work.id}
                                                    name="work_ids[]"
                                                    value={work.id}
                                                    label={workLabel(work)}
                                                />
                                            ))}
                                        </fieldset>
                                    </>
                                )}
                                <p className="text-sm text-muted">
                                    Reading progress, favorites and collections follow the works for all profiles.
                                </p>
                                {Object.values(errors).map((message) => (
                                    <p role="alert" key={message} className="text-danger">
                                        {message}
                                    </p>
                                ))}
                                <div className="flex justify-end gap-2">
                                    <Button onClick={close}>Cancel</Button>
                                    <Button
                                        type="submit"
                                        variant={action === 'Merge series' ? 'danger' : 'primary'}
                                        processing={processing}
                                    >
                                        {action}
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                )}
            </Dialog>
        </>
    );
}

interface CoverProps {
    readonly url: string;
    readonly releases: readonly Release[];
    readonly onClose: () => void;
}

function CoverForm({ url, releases, onClose }: CoverProps) {
    const [id, setId] = useState(releases[0]?.id ?? 0);
    const [page, setPage] = useState('1');
    const release = releases.find((item) => item.id === id);
    const index = Number(page) - 1;

    return (
        <Form action={url} method="post" disableWhileProcessing onSuccess={onClose} className="flex flex-col gap-4">
            {({ errors, processing }) => (
                <>
                    <Field label="Cover source">
                        {(control) => (
                            <select
                                {...control}
                                className={inputClass}
                                value={id}
                                onChange={(event) => {
                                    setId(Number(event.target.value));
                                    setPage('1');
                                }}
                            >
                                <option value={0}>Upload an image</option>
                                {releases.map((item) => (
                                    <option key={item.id} value={item.id}>
                                        {basename(item.path)} (#{item.id})
                                    </option>
                                ))}
                            </select>
                        )}
                    </Field>
                    {release ? (
                        <>
                            <input type="hidden" name="release_id" value={release.id} />
                            <input type="hidden" name="page" value={index} />
                            <Field label={`Page (1–${release.page_count})`}>
                                {(control) => (
                                    <input
                                        {...control}
                                        type="number"
                                        min={1}
                                        max={release.page_count}
                                        required
                                        value={page}
                                        onChange={(event) => setPage(event.target.value)}
                                        className={inputClass}
                                    />
                                )}
                            </Field>
                            {Number.isInteger(index) && index >= 0 && index < release.page_count && (
                                <img
                                    className="max-h-56 self-center object-contain"
                                    alt={`Page ${page} preview`}
                                    src={`/releases/${id}/pages/${index}`}
                                />
                            )}
                        </>
                    ) : (
                        <Field label="Image" hint="JPEG or PNG, up to 5 MiB and 16 megapixels.">
                            {(control) => (
                                <input
                                    {...control}
                                    type="file"
                                    name="image"
                                    accept="image/jpeg,image/png"
                                    required
                                    className={inputClass}
                                />
                            )}
                        </Field>
                    )}
                    {Object.values(errors).map((message) => (
                        <p role="alert" key={message} className="text-danger">
                            {message}
                        </p>
                    ))}
                    <div className="flex flex-wrap justify-end gap-2">
                        <ActionButton method="delete" href={url} onSuccess={onClose} variant="ghost">
                            Use default
                        </ActionButton>
                        <Button onClick={onClose}>Cancel</Button>
                        <Button type="submit" processing={processing} variant="primary">
                            Save cover
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
