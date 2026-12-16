import { Form, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/Badge';
import { Button, buttonClass, textLinkClass } from '@/components/Button';
import { Field, inputClass } from '@/components/Field';
import { Empty, PageHeader, Panel, Section, Table } from '@/components/Page';
import { Time } from '@/components/Time';
import AppLayout from '@/layouts/AppLayout';
import type { Library, OrganizeBatch } from '@/types/models';

interface Props {
    libraries: Library[];
    batches: OrganizeBatch[];
    template: string;
}

const tokens = [
    ['{series}', 'Series title. Required, so releases stay grouped.'],
    ['{volume}', 'Volume number as v03. Empty for chapters and one-shots.'],
    ['{chapter}', 'Chapter number as c057. Empty for volumes and one-shots.'],
    ['{number}', 'The plain volume or chapter number, such as 3 or 57.5.'],
    ['{title}', 'Title of the volume, chapter or one-shot.'],
    ['{year}', 'Series year. Empty when unknown.'],
    ['{language}', 'Release language. Empty when unknown.'],
    ['{kind}', 'volume, chapter or oneshot.'],
];

export default function Index({ libraries, batches, template }: Props) {
    return (
        <>
            <PageHeader
                title="Organize"
                description="Plan a rename first. Nothing moves until you apply a plan, and an applied plan can be reverted."
            />

            <Section title="New plan">
                {libraries.length === 0 ? (
                    <Empty title="Add a library first">
                        <p>A plan renames files inside one library folder.</p>
                        <Link href="/settings" className={buttonClass()}>
                            Open settings
                        </Link>
                    </Empty>
                ) : (
                    <Panel className="grid gap-8 p-4 sm:p-6 lg:grid-cols-2">
                        <Form
                            action="/organize"
                            method="post"
                            disableWhileProcessing
                            className="flex min-w-0 flex-col gap-4 self-start"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <Field label="Library" error={errors.library_id}>
                                        {(control) => (
                                            <select {...control} name="library_id" required className={inputClass}>
                                                {libraries.map((library) => (
                                                    <option key={library.id} value={library.id}>
                                                        {library.name}
                                                    </option>
                                                ))}
                                            </select>
                                        )}
                                    </Field>
                                    <Field
                                        label="Naming template"
                                        error={errors.template}
                                        hint="A slash starts a new folder. The file extension is kept."
                                    >
                                        {(control) => (
                                            <input
                                                {...control}
                                                name="template"
                                                defaultValue={template}
                                                required
                                                maxLength={255}
                                                autoCapitalize="none"
                                                spellCheck={false}
                                                className={`${inputClass} font-mono`}
                                            />
                                        )}
                                    </Field>
                                    <div>
                                        <Button type="submit" variant="primary" processing={processing}>
                                            Plan moves
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 self-start text-xs">
                            {tokens.map(([token, meaning]) => (
                                <div key={token} className="contents">
                                    <dt className="font-mono">{token}</dt>
                                    <dd className="text-muted">{meaning}</dd>
                                </div>
                            ))}
                        </dl>
                    </Panel>
                )}
            </Section>

            <Section title="Plans">
                {batches.length === 0 ? (
                    <p className="text-muted">No plans yet.</p>
                ) : (
                    <Table label="Organize plans">
                        <thead>
                            <tr>
                                <th scope="col">Plan</th>
                                <th scope="col">Library</th>
                                <th scope="col">Template</th>
                                <th scope="col">Status</th>
                                <th scope="col">Created</th>
                            </tr>
                        </thead>
                        <tbody>
                            {batches.map((batch) => (
                                <tr key={batch.id}>
                                    <td>
                                        <Link
                                            href={`/organize/${batch.id}`}
                                            className={`${textLinkClass} font-medium whitespace-nowrap`}
                                        >
                                            Plan {batch.id}
                                        </Link>
                                    </td>
                                    <td>{batch.library?.name ?? '-'}</td>
                                    <td className="font-mono text-xs wrap-anywhere">{batch.template}</td>
                                    <td>
                                        <StatusBadge status={batch.status} />
                                    </td>
                                    <td className="text-muted">
                                        <Time value={batch.created_at} />
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
            </Section>
        </>
    );
}

Index.layout = AppLayout;
