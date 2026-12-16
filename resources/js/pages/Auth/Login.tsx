import { Form, Head, usePage } from '@inertiajs/react';

import { Button } from '@/components/Button';
import { Checkbox, Field, inputClass } from '@/components/Field';
import { Panel } from '@/components/Page';
import GuestLayout from '@/layouts/GuestLayout';

export default function Login() {
    const { name } = usePage().props;

    return (
        <Panel className="mx-auto w-full max-w-sm p-6 sm:p-8">
            <Head title={`Sign in - ${name}`} />
            <Form
                action="/login"
                method="post"
                disableWhileProcessing
                resetOnError={['password']}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <h1 className="font-serif text-3xl leading-tight">Sign in</h1>
                        <Field label="Email" error={errors.email}>
                            {(control) => (
                                <input
                                    {...control}
                                    type="email"
                                    name="email"
                                    required
                                    autoComplete="username"
                                    className={inputClass}
                                />
                            )}
                        </Field>
                        <Field label="Password" error={errors.password}>
                            {(control) => (
                                <input
                                    {...control}
                                    type="password"
                                    name="password"
                                    required
                                    autoComplete="current-password"
                                    className={inputClass}
                                />
                            )}
                        </Field>
                        <Checkbox name="remember" label="Keep me signed in on this device" />
                        <Button type="submit" variant="primary" processing={processing}>
                            Sign in
                        </Button>
                    </>
                )}
            </Form>
        </Panel>
    );
}

Login.layout = GuestLayout;
