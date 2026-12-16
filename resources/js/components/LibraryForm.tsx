import { Form } from '@inertiajs/react';

import { Button } from '@/components/Button';
import { Field, inputClass } from '@/components/Field';

export function AddLibraryForm({ primary = false }: { primary?: boolean }) {
    return (
        <Form
            action="/libraries"
            method="post"
            resetOnSuccess
            disableWhileProcessing
            options={{ preserveScroll: true }}
            transform={({ scan_interval, ...rest }) => (scan_interval === '' ? rest : { ...rest, scan_interval })}
            className="grid gap-4 sm:grid-cols-2"
        >
            {({ errors, processing }) => (
                <>
                    <Field label="Name" error={errors.name}>
                        {(control) => (
                            <input {...control} name="name" required maxLength={100} className={inputClass} />
                        )}
                    </Field>
                    <Field
                        label="Scan every (minutes)"
                        error={errors.scan_interval}
                        hint="Blank uses the default. 0 turns scheduled scans off."
                    >
                        {(control) => (
                            <input
                                {...control}
                                type="number"
                                name="scan_interval"
                                min={0}
                                max={10080}
                                className={`${inputClass} tabular-nums`}
                            />
                        )}
                    </Field>
                    <div className="sm:col-span-2">
                        <Field
                            label="Folder on the server"
                            error={errors.path}
                            hint="An absolute path the server can read, such as /srv/manga."
                        >
                            {(control) => (
                                <input
                                    {...control}
                                    name="path"
                                    required
                                    maxLength={1024}
                                    autoCapitalize="none"
                                    spellCheck={false}
                                    className={`${inputClass} font-mono`}
                                />
                            )}
                        </Field>
                    </div>
                    <div className="sm:col-span-2">
                        <Button type="submit" variant={primary ? 'primary' : 'secondary'} processing={processing}>
                            Add library
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
