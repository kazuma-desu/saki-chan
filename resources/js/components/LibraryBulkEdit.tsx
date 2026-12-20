import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { Checkbox, Field, inputClass } from '@/components/Field';
import type { Series } from '@/types/models';

export function LibraryBulkEdit({ series }: { readonly series: readonly Series[] }) {
    const [open, setOpen] = useState(false);
    const [ids, setIds] = useState<number[]>([]);
    const selected = series.filter((entry) => ids.includes(entry.id));
    const close = () => {
        setOpen(false);
        setIds([]);
    };

    return (
        <>
            <Button onClick={() => setOpen(true)} disabled={!series.length}>
                Bulk edit
            </Button>
            <Dialog open={open} title="Edit selected series" onClose={close}>
                <Form
                    action="/series/bulk"
                    method="put"
                    disableWhileProcessing
                    onSuccess={close}
                    options={{ preserveScroll: true }}
                    transform={(data) => ({
                        ...data,
                        year: data.year || null,
                        series_ids: selected.map((s) => s.id),
                    })}
                    className="flex flex-col gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Checkbox
                                label={`Select this page (${selected.length} of ${series.length} selected)`}
                                checked={selected.length === series.length}
                                onChange={(event) => setIds(event.target.checked ? series.map((s) => s.id) : [])}
                            />
                            <div className="max-h-52 shrink-0 overflow-y-auto border-y border-line wrap-anywhere">
                                {series.map((entry) => (
                                    <Checkbox
                                        key={entry.id}
                                        label={`${entry.title} (#${entry.id})`}
                                        checked={ids.includes(entry.id)}
                                        onChange={(event) =>
                                            setIds(
                                                event.target.checked
                                                    ? [...ids, entry.id]
                                                    : ids.filter((id) => id !== entry.id),
                                            )
                                        }
                                    />
                                ))}
                            </div>
                            <p className="text-sm text-muted">Blank fields keep their current values.</p>
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field label="Status">
                                    {(control) => (
                                        <input {...control} className={inputClass} name="status" maxLength={255} />
                                    )}
                                </Field>
                                <Field label="Language">
                                    {(control) => (
                                        <input {...control} className={inputClass} name="language" maxLength={255} />
                                    )}
                                </Field>
                                <Field label="Year">
                                    {(control) => (
                                        <input
                                            {...control}
                                            className={inputClass}
                                            type="number"
                                            name="year"
                                            min={1900}
                                            max={2100}
                                        />
                                    )}
                                </Field>
                                <Field label="Add tags" hint="Separate tags with commas.">
                                    {(control) => (
                                        <input {...control} className={inputClass} name="tags" maxLength={2000} />
                                    )}
                                </Field>
                            </div>
                            {Object.values(errors).map((message) => (
                                <p role="alert" key={message} className="text-danger">
                                    {message}
                                </p>
                            ))}
                            <div className="flex flex-wrap justify-end gap-2">
                                <Button onClick={close}>Cancel</Button>
                                <Button
                                    type="submit"
                                    processing={processing}
                                    disabled={!selected.length}
                                    variant="primary"
                                >
                                    Update {selected.length} series
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Dialog>
        </>
    );
}
