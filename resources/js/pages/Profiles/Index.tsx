import { Form, Head, Link, usePage } from '@inertiajs/react';
import { Pencil, Plus } from 'lucide-react';
import { useState } from 'react';

import { Avatar } from '@/components/Avatar';
import { Badge } from '@/components/Badge';
import { ActionButton, Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { Field, inputClass } from '@/components/Field';
import AppLayout from '@/layouts/AppLayout';
import type { Profile } from '@/types/models';

interface Props {
    profiles: Profile[];
    activeId: number | null;
}

const tileClass = 'group flex w-full flex-col items-center gap-3 rounded-md';
const faceClass = 'aspect-square w-full text-4xl';

function ProfileForm({ profile, onClose, onDelete }: { profile?: Profile; onClose: () => void; onDelete: () => void }) {
    return (
        <Form
            action={profile ? `/profiles/${profile.id}` : '/profiles'}
            method={profile ? 'put' : 'post'}
            disableWhileProcessing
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
                                defaultValue={profile?.name}
                                required
                                maxLength={50}
                                className={inputClass}
                            />
                        )}
                    </Field>
                    <Field label="Color" error={errors.color}>
                        {(control) => (
                            <input
                                {...control}
                                type="color"
                                name="color"
                                defaultValue={profile?.color ?? '#8fc3ea'}
                                className="h-11 w-20 cursor-pointer rounded-md border border-edge bg-canvas p-1"
                            />
                        )}
                    </Field>
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        {profile ? (
                            <Button variant="danger" onClick={onDelete}>
                                Delete profile
                            </Button>
                        ) : (
                            <span />
                        )}
                        <div className="flex flex-wrap gap-2">
                            <Button onClick={onClose}>Cancel</Button>
                            <Button type="submit" variant="primary" processing={processing}>
                                {profile ? 'Save profile' : 'Create profile'}
                            </Button>
                        </div>
                    </div>
                </>
            )}
        </Form>
    );
}

export default function Index({ profiles, activeId }: Props) {
    const [managing, setManaging] = useState(false);
    const [editing, setEditing] = useState<Profile | 'new' | null>(null);
    const [deleting, setDeleting] = useState<Profile | null>(null);
    const edited = editing === 'new' ? undefined : (editing ?? undefined);
    const { name } = usePage().props;

    return (
        <div className="flex flex-col items-center gap-10 py-6 text-center sm:py-12">
            <Head title={`Profiles - ${name}`} />
            <div className="flex flex-col items-center gap-2">
                <h1 className="font-serif text-3xl leading-tight">Who is reading?</h1>
                <p className="measure text-muted">
                    Each profile keeps its own progress, bookmarks, favorites and collections.
                </p>
            </div>

            <ul className="flex flex-wrap justify-center gap-6 sm:gap-8">
                {profiles.map((profile) => (
                    <li key={profile.id} className="w-28 sm:w-36">
                        {managing ? (
                            <button type="button" onClick={() => setEditing(profile)} className={tileClass}>
                                <span className="relative w-full">
                                    <Avatar profile={profile} className={faceClass} />
                                    <span className="absolute inset-0 flex items-center justify-center rounded-md bg-black/60">
                                        <Pencil aria-hidden className="size-7" />
                                    </span>
                                </span>
                                <span className="max-w-full truncate font-medium">
                                    <span className="sr-only">Edit </span>
                                    {profile.name}
                                </span>
                            </button>
                        ) : (
                            <Link
                                href={`/profiles/${profile.id}/selection`}
                                method="post"
                                as="button"
                                className={tileClass}
                            >
                                <Avatar profile={profile} className={`${faceClass} group-hover:opacity-80`} />
                                <span className="max-w-full truncate font-medium">{profile.name}</span>
                                {profile.id === activeId && <Badge tone="accent">Reading now</Badge>}
                            </Link>
                        )}
                    </li>
                ))}
                <li className="w-28 sm:w-36">
                    <button type="button" onClick={() => setEditing('new')} className={tileClass}>
                        <span className="flex aspect-square w-full items-center justify-center rounded-md border border-dashed border-edge text-muted group-hover:bg-fg/8 group-hover:text-fg">
                            <Plus aria-hidden className="size-8" />
                        </span>
                        <span className="font-medium">Add profile</span>
                    </button>
                </li>
            </ul>

            {profiles.length > 0 && (
                <Button aria-pressed={managing} onClick={() => setManaging(!managing)}>
                    {managing ? 'Done' : 'Manage profiles'}
                </Button>
            )}

            <Dialog
                open={editing !== null}
                onClose={() => setEditing(null)}
                title={edited ? `Edit ${edited.name}` : 'New profile'}
            >
                <ProfileForm
                    profile={edited}
                    onClose={() => setEditing(null)}
                    onDelete={() => {
                        setDeleting(edited ?? null);
                        setEditing(null);
                    }}
                />
            </Dialog>

            <Dialog
                open={deleting !== null}
                onClose={() => setDeleting(null)}
                title={`Delete ${deleting?.name ?? 'profile'}?`}
            >
                <p className="text-muted">
                    Its reading progress, bookmarks, favorites and collections are deleted with it. This cannot be
                    undone.
                </p>
                <div className="flex flex-wrap justify-end gap-2">
                    <Button onClick={() => setDeleting(null)}>Cancel</Button>
                    {deleting && (
                        <ActionButton
                            variant="danger"
                            href={`/profiles/${deleting.id}`}
                            method="delete"
                            onFinish={() => setDeleting(null)}
                        >
                            Delete profile
                        </ActionButton>
                    )}
                </div>
            </Dialog>
        </div>
    );
}

Index.layout = AppLayout;
