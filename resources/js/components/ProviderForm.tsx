import { Form } from '@inertiajs/react';

import { Button } from '@/components/Button';
import { Checkbox, Field, inputClass } from '@/components/Field';
import { Panel } from '@/components/Page';
import type { ProviderSummary } from '@/types/models';

interface ProviderSettingsProps {
    providers: ProviderSummary[];
    heading?: 'h2' | 'h3';
}

export function ProviderSettings({ providers, heading: Heading = 'h3' }: ProviderSettingsProps) {
    return (
        <Panel className="divide-y divide-line">
            {providers.map((provider) => (
                <Form
                    key={provider.name}
                    action={`/providers/${provider.name}`}
                    method="put"
                    resetOnSuccess={['api_key', 'clear_key']}
                    disableWhileProcessing
                    options={{ preserveScroll: true }}
                    className="flex flex-col gap-3 p-4 sm:p-6"
                >
                    {({ errors, processing }) => (
                        <>
                            <Heading className="text-lg font-semibold">{provider.label}</Heading>
                            <Checkbox
                                name="enabled"
                                defaultChecked={provider.enabled}
                                label="Use this provider when matching series"
                            />
                            {provider.needs_key ? (
                                <>
                                    <Field
                                        label="API key"
                                        error={errors.api_key}
                                        hint={
                                            provider.has_key
                                                ? 'A key is saved. Leave this blank to keep it.'
                                                : 'This provider cannot be queried until it has a key.'
                                        }
                                    >
                                        {(control) => (
                                            <input
                                                {...control}
                                                type="password"
                                                name="api_key"
                                                maxLength={500}
                                                autoComplete="off"
                                                className={inputClass}
                                            />
                                        )}
                                    </Field>
                                    {provider.has_key && <Checkbox name="clear_key" label="Remove the saved key" />}
                                </>
                            ) : (
                                <p className="measure text-muted">
                                    {provider.label} is a public API, so it needs no key.
                                </p>
                            )}
                            <div>
                                <Button type="submit" processing={processing}>
                                    Save {provider.label}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            ))}
        </Panel>
    );
}
