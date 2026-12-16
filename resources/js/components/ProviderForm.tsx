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
                            {provider.enrichment_only && (
                                <p className="measure text-muted">
                                    Gallery enrichment only. Accepted metadata adds tags and creators and fills missing
                                    details without replacing the series identity. Never linked automatically.
                                </p>
                            )}
                            {provider.configurable_role && (
                                <Field
                                    label="Metadata role"
                                    error={errors.mode}
                                    hint="Changing this does not rewrite existing matches. Use for matching is not recommended: gallery titles are release-specific and uploads are not publication dates."
                                >
                                    {(control) => (
                                        <select
                                            {...control}
                                            name="mode"
                                            defaultValue={provider.mode ?? 'enrichment'}
                                            className={inputClass}
                                        >
                                            <option value="enrichment">Enrichment only (recommended)</option>
                                            <option value="matching">Use for matching (not recommended)</option>
                                        </select>
                                    )}
                                </Field>
                            )}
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
                                    No API key is required. Availability depends on the provider.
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
