import { Form, Head, Link, usePage } from '@inertiajs/react';
import { Check } from 'lucide-react';

import { ActionButton, Button, buttonClass } from '@/components/Button';
import { Field, inputClass } from '@/components/Field';
import { AddLibraryForm } from '@/components/LibraryForm';
import { Panel } from '@/components/Page';
import { ProviderSettings } from '@/components/ProviderForm';
import GuestLayout from '@/layouts/GuestLayout';
import type { Library, ProviderSummary } from '@/types/models';

const steps = [
    { key: 'admin', label: 'Admin account' },
    { key: 'libraries', label: 'Libraries' },
    { key: 'providers', label: 'Metadata' },
] as const;

type Step = (typeof steps)[number]['key'];

interface Props {
    step: Step;
    libraries?: Library[];
    providers?: ProviderSummary[];
}

function Steps({ current }: { current: Step }) {
    const at = steps.findIndex((step) => step.key === current);

    return (
        <ol aria-label="Setup progress" className="flex items-center gap-3 sm:gap-6">
            {steps.map((step, index) => (
                <li
                    key={step.key}
                    aria-current={index === at ? 'step' : undefined}
                    className={`flex min-w-0 flex-1 items-center gap-2 ${index === at ? 'text-fg' : 'text-subtle'}`}
                >
                    <span
                        className={`flex size-7 shrink-0 items-center justify-center rounded-full text-xs font-semibold tabular-nums ${index < at ? 'bg-success/15 text-success' : index === at ? 'bg-accent text-on-accent' : 'bg-fg/8'}`}
                    >
                        {index < at ? <Check aria-hidden className="size-4" /> : index + 1}
                    </span>
                    <span className="truncate font-medium">
                        {step.label}
                        {index < at && <span className="sr-only"> (done)</span>}
                    </span>
                </li>
            ))}
        </ol>
    );
}

function AdminStep() {
    return (
        <>
            <h1 className="font-serif text-3xl leading-tight">Create the admin account</h1>
            <Panel className="p-4 sm:p-6">
                <Form action="/onboarding" method="post" disableWhileProcessing className="grid gap-4 sm:grid-cols-2">
                    {({ errors, processing }) => (
                        <>
                            <Field label="Name" error={errors.name}>
                                {(control) => (
                                    <input
                                        {...control}
                                        name="name"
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
                                        required
                                        maxLength={255}
                                        autoComplete="username"
                                        className={inputClass}
                                    />
                                )}
                            </Field>
                            <Field label="Password" error={errors.password} hint="At least 8 characters.">
                                {(control) => (
                                    <input
                                        {...control}
                                        type="password"
                                        name="password"
                                        required
                                        minLength={8}
                                        autoComplete="new-password"
                                        className={inputClass}
                                    />
                                )}
                            </Field>
                            <Field label="Confirm password" error={errors.password_confirmation}>
                                {(control) => (
                                    <input
                                        {...control}
                                        type="password"
                                        name="password_confirmation"
                                        required
                                        autoComplete="new-password"
                                        className={inputClass}
                                    />
                                )}
                            </Field>
                            <div className="sm:col-span-2">
                                <Button type="submit" variant="primary" processing={processing}>
                                    Create account
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Panel>
        </>
    );
}

function LibrariesStep({ libraries }: { libraries: Library[] }) {
    const ready = libraries.length > 0;

    return (
        <>
            <div className="flex flex-col gap-2">
                <h1 className="font-serif text-3xl leading-tight">Add your library folders</h1>
                <p className="measure text-muted">
                    Saki reads these folders when it scans. It never moves or deletes a file unless you ask it to.
                </p>
            </div>
            {ready && (
                <Panel>
                    <ul className="divide-y divide-line">
                        {libraries.map((library) => (
                            <li key={library.id} className="flex flex-col gap-1 px-4 py-3">
                                <span className="font-medium">{library.name}</span>
                                <span className="font-mono text-xs wrap-anywhere text-muted">{library.path}</span>
                            </li>
                        ))}
                    </ul>
                </Panel>
            )}
            <Panel className="p-4 sm:p-6">
                <AddLibraryForm primary={!ready} />
            </Panel>
            <div className="flex justify-end">
                <Link href="/onboarding?step=providers" className={buttonClass(ready ? 'primary' : 'secondary')}>
                    {ready ? 'Continue' : 'Skip for now'}
                </Link>
            </div>
        </>
    );
}

function ProvidersStep({ providers }: { providers: ProviderSummary[] }) {
    return (
        <>
            <div className="flex flex-col gap-2">
                <h1 className="font-serif text-3xl leading-tight">Choose metadata providers</h1>
                <p className="measure text-muted">
                    Providers supply titles, descriptions and tags. Uncertain matches always wait for your review.
                </p>
            </div>
            <ProviderSettings providers={providers} heading="h2" />
            <div className="flex flex-wrap justify-between gap-2">
                <Link href="/onboarding" className={buttonClass()}>
                    Back to libraries
                </Link>
                <ActionButton href="/onboarding/completion" variant="primary">
                    Finish setup
                </ActionButton>
            </div>
        </>
    );
}

export default function Onboarding({ step, libraries = [], providers = [] }: Props) {
    const { name } = usePage().props;

    return (
        <>
            <Head title={`Set up - ${name}`} />
            <Steps current={step} />
            {step === 'admin' && <AdminStep />}
            {step === 'libraries' && <LibrariesStep libraries={libraries} />}
            {step === 'providers' && <ProvidersStep providers={providers} />}
        </>
    );
}

Onboarding.layout = GuestLayout;
