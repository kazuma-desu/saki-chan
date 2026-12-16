import { Head, Link, usePage } from '@inertiajs/react';

import { buttonClass } from '@/components/Button';
import GuestLayout from '@/layouts/GuestLayout';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function ErrorPage({ error }: Props) {
    const { name } = usePage().props;

    return (
        <div className="flex flex-col items-center gap-4 text-center">
            <Head title={`${error.message} - ${name}`} />
            <h1 className="font-serif text-3xl leading-tight wrap-anywhere">{error.message}</h1>
            <p className="text-muted tabular-nums">The server answered with status {error.status}.</p>
            <Link href="/" className={buttonClass('primary')}>
                Back to {name}
            </Link>
        </div>
    );
}

ErrorPage.layout = GuestLayout;
