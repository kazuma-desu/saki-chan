import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { ActionButton, Button } from '@/components/Button';
import { ConfirmButton } from '@/components/Confirm';
import { Dialog } from '@/components/Dialog';
import { Checkbox, Field, inputClass } from '@/components/Field';
import { AddLibraryForm } from '@/components/LibraryForm';
import { PageHeader, Panel, Section } from '@/components/Page';
import { ProviderSettings } from '@/components/ProviderForm';
import { Time } from '@/components/Time';
import AppLayout from '@/layouts/AppLayout';
import { plural } from '@/lib/format';
import type { AppSettings, Library, ProviderSummary, User } from '@/types/models';

interface Props {
    settings: AppSettings;
    libraries: Library[];
    providers: ProviderSummary[];
    account: User;
}

function schedule(library: Library): string {
    if (!library.scan_enabled) {
        return 'Scheduled scans are paused';
    }

    return library.scan_interval > 0 ? `Scans every ${plural(library.scan_interval, 'minute')}` : 'Manual scans only';
}

function LibraryForm({ library, onClose }: { library: Library; onClose: () => void }) {
    return (
        <Form
            action={`/libraries/${library.id}`}
            method="put"
            disableWhileProcessing
            options={{ preserveScroll: true }}
            onSuccess={onClose}
            className="flex flex-col gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <Field label="Name" error={errors.name}>
                        {(control) => (
                            <input
                                {...control}
                                name="name"
                                defaultValue={library.name}
                                required
                                maxLength={100}
                                className={inputClass}
                            />
                        )}
                    </Field>
                    <Field
                        label="Scan every (minutes)"
                        error={errors.scan_interval}
                        hint="0 leaves this library to manual scans."
                    >
                        {(control) => (
                            <input
                                {...control}
                                type="number"
                                name="scan_interval"
                                defaultValue={library.scan_interval}
                                required
                                min={0}
                                max={10080}
                                className={`${inputClass} tabular-nums`}
                            />
                        )}
                    </Field>
                    <Checkbox name="scan_enabled" defaultChecked={library.scan_enabled} label="Run scheduled scans" />
                    <p className="font-mono text-xs wrap-anywhere text-muted">{library.path}</p>
                    <div className="flex flex-wrap justify-end gap-2">
                        <Button onClick={onClose}>Cancel</Button>
                        <Button type="submit" variant="primary" processing={processing}>
                            Save library
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}

export default function Index({ settings, libraries, providers, account }: Props) {
    const [editing, setEditing] = useState<Library | null>(null);

    return (
        <>
            <PageHeader title="Settings" />

            <Section title="General">
                <Panel className="p-4 sm:p-6">
                    <Form
                        action="/settings"
                        method="put"
                        disableWhileProcessing
                        options={{ preserveScroll: true }}
                        className="grid gap-4 sm:grid-cols-2"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field
                                    label="Naming template"
                                    error={errors.naming_template}
                                    hint="The starting template on the Organize page."
                                >
                                    {(control) => (
                                        <input
                                            {...control}
                                            name="naming_template"
                                            defaultValue={settings.naming_template}
                                            required
                                            maxLength={255}
                                            autoCapitalize="none"
                                            spellCheck={false}
                                            className={`${inputClass} font-mono`}
                                        />
                                    )}
                                </Field>
                                <Field
                                    label="Default scan interval (minutes)"
                                    error={errors.default_scan_interval}
                                    hint="Applied to new libraries. 0 turns scheduled scans off."
                                >
                                    {(control) => (
                                        <input
                                            {...control}
                                            type="number"
                                            name="default_scan_interval"
                                            defaultValue={settings.default_scan_interval}
                                            required
                                            min={0}
                                            max={10080}
                                            className={`${inputClass} tabular-nums`}
                                        />
                                    )}
                                </Field>
                                <Checkbox
                                    name="auto_link"
                                    defaultChecked={settings.auto_link}
                                    label="Link clear matches automatically"
                                    hint="Auto-link only applies when one candidate is a clear winner at or above the threshold. Uncertain matches always go to Review."
                                />
                                <Field
                                    label="Auto-link threshold"
                                    error={errors.auto_link_threshold}
                                    hint="Between 0.80 and 1.00. Higher is stricter."
                                >
                                    {(control) => (
                                        <input
                                            {...control}
                                            type="number"
                                            name="auto_link_threshold"
                                            defaultValue={settings.auto_link_threshold}
                                            required
                                            min={0.8}
                                            max={1}
                                            step={0.01}
                                            className={`${inputClass} tabular-nums`}
                                        />
                                    )}
                                </Field>
                                <div className="sm:col-span-2">
                                    <Button type="submit" variant="primary" processing={processing}>
                                        Save settings
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </Panel>
            </Section>

            <Section title="Libraries">
                {libraries.length > 0 && (
                    <Panel>
                        <ul className="divide-y divide-line">
                            {libraries.map((library) => (
                                <li key={library.id} className="flex flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3">
                                    <div className="flex min-w-0 flex-1 basis-72 flex-col gap-1">
                                        <span className="font-medium wrap-anywhere">{library.name}</span>
                                        <span className="font-mono text-xs wrap-anywhere text-muted">
                                            {library.path}
                                        </span>
                                        <span className="flex flex-wrap gap-x-4 text-xs text-muted tabular-nums">
                                            <span>{plural(library.releases_count ?? 0, 'release')}</span>
                                            <span>{schedule(library)}</span>
                                            <span>
                                                {library.last_scanned_at ? (
                                                    <>
                                                        Last scanned <Time value={library.last_scanned_at} />
                                                    </>
                                                ) : (
                                                    'Never scanned'
                                                )}
                                            </span>
                                        </span>
                                    </div>
                                    <div className="flex flex-wrap gap-2">
                                        <ActionButton
                                            size="sm"
                                            href={`/libraries/${library.id}/scans`}
                                            aria-label={`Scan ${library.name} now`}
                                        >
                                            Scan now
                                        </ActionButton>
                                        <Button
                                            size="sm"
                                            onClick={() => setEditing(library)}
                                            aria-label={`Edit ${library.name}`}
                                        >
                                            Edit
                                        </Button>
                                        <ConfirmButton
                                            label={
                                                <>
                                                    Remove<span className="sr-only"> {library.name}</span>
                                                </>
                                            }
                                            title={`Remove ${library.name}?`}
                                            confirmLabel="Remove library"
                                            href={`/libraries/${library.id}`}
                                        >
                                            <p>Its series and releases leave the catalog.</p>
                                            <p>Files on disk are never touched: nothing is moved or deleted.</p>
                                        </ConfirmButton>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    </Panel>
                )}
                <Panel className="p-4 sm:p-6">
                    <AddLibraryForm />
                </Panel>
            </Section>

            <Section title="Metadata providers">
                <ProviderSettings providers={providers} />
            </Section>

            <Section title="Account">
                <Panel className="p-4 sm:p-6">
                    <Form
                        action="/account"
                        method="put"
                        disableWhileProcessing
                        resetOnSuccess={['current_password', 'password', 'password_confirmation']}
                        options={{ preserveScroll: true }}
                        className="grid gap-4 sm:grid-cols-2"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field label="Name" error={errors.name}>
                                    {(control) => (
                                        <input
                                            {...control}
                                            name="name"
                                            defaultValue={account.name}
                                            required
                                            maxLength={255}
                                            autoComplete="name"
                                            className={inputClass}
                                        />
                                    )}
                                </Field>
                                <Field label="Email" error={errors.email}>
                                    {(control) => (
                                        <input
                                            {...control}
                                            type="email"
                                            name="email"
                                            defaultValue={account.email}
                                            required
                                            maxLength={255}
                                            autoComplete="username"
                                            className={inputClass}
                                        />
                                    )}
                                </Field>
                                <Field
                                    label="New password"
                                    error={errors.password}
                                    hint="Leave blank to keep the current one."
                                >
                                    {(control) => (
                                        <input
                                            {...control}
                                            type="password"
                                            name="password"
                                            minLength={8}
                                            autoComplete="new-password"
                                            className={inputClass}
                                        />
                                    )}
                                </Field>
                                <Field label="Confirm new password" error={errors.password_confirmation}>
                                    {(control) => (
                                        <input
                                            {...control}
                                            type="password"
                                            name="password_confirmation"
                                            autoComplete="new-password"
                                            className={inputClass}
                                        />
                                    )}
                                </Field>
                                <div className="sm:col-span-2">
                                    <Field
                                        label="Current password"
                                        error={errors.current_password}
                                        hint="Needed to save any change to the account."
                                    >
                                        {(control) => (
                                            <input
                                                {...control}
                                                type="password"
                                                name="current_password"
                                                required
                                                autoComplete="current-password"
                                                className={`${inputClass} sm:max-w-sm`}
                                            />
                                        )}
                                    </Field>
                                </div>
                                <div className="sm:col-span-2">
                                    <Button type="submit" processing={processing}>
                                        Save account
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </Panel>
            </Section>

            <Dialog
                open={editing !== null}
                onClose={() => setEditing(null)}
                title={`Edit ${editing?.name ?? 'library'}`}
            >
                {editing && <LibraryForm library={editing} onClose={() => setEditing(null)} />}
            </Dialog>
        </>
    );
}

Index.layout = AppLayout;
