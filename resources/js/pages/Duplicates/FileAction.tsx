import { Form, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { Field, inputClass } from '@/components/Field';
import { basename, formatBytes, plural } from '@/lib/format';
import type { ReadingProgress, Release } from '@/types/models';

export interface Detail {
    readonly files: string[] | null;
    readonly blocked: string;
    readonly progress: ReadingProgress | null;
    readonly bookmarks: number;
}

interface Props {
    readonly release: Release;
    readonly detail: Detail;
    readonly releases: Release[];
    readonly onClose: () => void;
}

export function FileAction({ release, detail, releases, onClose }: Props) {
    const [typed, setTyped] = useState('');
    const { profile } = usePage().props;
    const purge = release.status === 'quarantined';
    const name = basename(release.path);
    const files = detail.files ?? [];
    const keepers = releases.filter(
        (r) =>
            r.id !== release.id &&
            r.status === 'ready' &&
            r.pages_hash &&
            r.pages_hash === release.pages_hash &&
            r.page_count > 0 &&
            r.page_count === release.page_count,
    );

    return (
        <Form
            action={`/releases/${release.id}/${purge ? 'purge' : 'quarantine'}`}
            method="post"
            disableWhileProcessing
            options={{ preserveScroll: true }}
            onSuccess={onClose}
            className="flex flex-col gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <p className="text-sm wrap-anywhere">
                        {release.library?.name} / {release.path}
                    </p>
                    <p className="text-muted">
                        {purge
                            ? 'This permanently deletes these files and the original progress and bookmarks for every profile. You cannot undo it.'
                            : 'These files will move into quarantine. You can restore them later. No disk space is freed until purge.'}
                    </p>
                    <div>
                        <p className="mb-2 text-xs font-medium">
                            {plural(files.length, 'affected file')} · {formatBytes(release.size)}
                        </p>
                        <ul className="max-h-36 overflow-y-auto rounded-md bg-fg/8 px-3 py-2 font-mono text-xs wrap-anywhere">
                            {files.map((file) => (
                                <li key={file}>{file}</li>
                            ))}
                        </ul>
                    </div>
                    {profile && keepers.length > 0 && (detail.progress || detail.bookmarks > 0) && (
                        <Field
                            label={`Copy ${profile.name}’s progress and bookmarks to`}
                            hint="Keeps the furthest page and existing notes. Other profiles are not copied."
                        >
                            {(control) => (
                                <select {...control} name="transfer_to" className={inputClass} defaultValue="">
                                    <option value="">Do not copy</option>
                                    {keepers.map((r) => (
                                        <option key={r.id} value={r.id}>
                                            {r.preferred ? 'Preferred: ' : ''}
                                            {r.library?.name} / {r.path}
                                        </option>
                                    ))}
                                </select>
                            )}
                        </Field>
                    )}
                    {purge && (
                        <Field label={`Type the file name to confirm: ${name}`} error={errors.confirm}>
                            {(control) => (
                                <input
                                    {...control}
                                    name="confirm"
                                    value={typed}
                                    onChange={(event) => setTyped(event.target.value)}
                                    autoComplete="off"
                                    autoCapitalize="none"
                                    spellCheck={false}
                                    className={`${inputClass} font-mono`}
                                />
                            )}
                        </Field>
                    )}
                    {(detail.blocked || errors.release || errors.transfer_to) && (
                        <p role="alert" className="wrap-anywhere text-danger">
                            {detail.blocked || errors.release || errors.transfer_to}
                        </p>
                    )}
                    <div className="flex flex-wrap justify-end gap-2">
                        <Button onClick={onClose}>Cancel</Button>
                        <Button
                            type="submit"
                            variant={purge ? 'danger' : 'primary'}
                            disabled={!!detail.blocked || (purge && typed !== name)}
                            processing={processing}
                        >
                            {purge ? 'Delete permanently' : 'Move to quarantine'}
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
