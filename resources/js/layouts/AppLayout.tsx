import { Link, usePage } from '@inertiajs/react';
import {
    Activity,
    ChartColumn,
    ChevronDown,
    Copy,
    FolderHeart,
    FolderTree,
    House,
    LibraryBig,
    LogOut,
    Menu,
    PenTool,
    ScanSearch,
    Settings,
    X,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { useState } from 'react';
import type { ReactNode } from 'react';

import { Avatar } from '@/components/Avatar';
import { Brand } from '@/components/Brand';
import { Button, buttonClass } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { Toaster } from '@/components/Toast';

interface NavItem {
    href: string;
    label: string;
    icon: LucideIcon;
    also?: string;
}

const reading: NavItem[] = [
    { href: '/', label: 'Home', icon: House },
    { href: '/library', label: 'Library', icon: LibraryBig, also: '/series' },
    { href: '/artists', label: 'Artists', icon: PenTool },
    { href: '/collections', label: 'Collections', icon: FolderHeart },
];

const managing: NavItem[] = [
    { href: '/review', label: 'Review', icon: ScanSearch },
    { href: '/duplicates', label: 'Duplicates', icon: Copy },
    { href: '/organize', label: 'Organize', icon: FolderTree },
    { href: '/jobs', label: 'Jobs', icon: Activity },
    { href: '/operations', label: 'Operations', icon: ChartColumn },
    { href: '/settings', label: 'Settings', icon: Settings },
];

const rowClass = 'flex min-h-9 w-full items-center gap-3 rounded-md px-3 text-left pointer-coarse:min-h-11';
const idleClass = 'text-muted hover:bg-fg/8 hover:text-fg';
const activeClass = 'bg-fg/8 font-medium text-fg';

function under(path: string, base: string): boolean {
    return base === '/' ? path === '/' : path === base || path.startsWith(`${base}/`);
}

function usePath(): string {
    return usePage().url.split('?')[0];
}

function NavGroup({ items, onNavigate }: { items: NavItem[]; onNavigate?: () => void }) {
    const path = usePath();
    const reviewCount = usePage().props.reviewCount ?? 0;

    return (
        <ul className="flex flex-col gap-1">
            {items.map(({ href, label, icon: Icon, also }) => {
                const active = under(path, href) || (also !== undefined && under(path, also));

                return (
                    <li key={href}>
                        <Link
                            href={href}
                            onClick={onNavigate}
                            aria-current={active ? 'page' : undefined}
                            className={`${rowClass} ${active ? activeClass : idleClass}`}
                        >
                            <Icon aria-hidden className={`size-4 shrink-0 ${active ? 'text-accent' : ''}`} />
                            <span className="flex-1">{label}</span>
                            {href === '/review' && reviewCount > 0 && (
                                <span className="rounded-full bg-accent px-2 text-xs font-medium text-on-accent tabular-nums">
                                    {reviewCount}
                                    <span className="sr-only"> waiting</span>
                                </span>
                            )}
                        </Link>
                    </li>
                );
            })}
        </ul>
    );
}

function ProfileSwitcher({ onNavigate }: { onNavigate?: () => void }) {
    const path = usePath();
    const { profile, profiles = [] } = usePage().props;
    const [open, setOpen] = useState(false);
    const managingProfiles = under(path, '/profiles');

    function close() {
        setOpen(false);
        onNavigate?.();
    }

    return (
        <details open={open} onToggle={(event) => setOpen(event.currentTarget.open)} className="group">
            <summary className={`${rowClass} cursor-pointer list-none [&::-webkit-details-marker]:hidden ${idleClass}`}>
                {profile && <Avatar profile={profile} />}
                <span className="min-w-0 flex-1 truncate text-fg">
                    <span className="sr-only">Profile: </span>
                    {profile?.name ?? 'Choose a profile'}
                </span>
                <ChevronDown
                    aria-hidden
                    className="size-4 shrink-0 transition-transform duration-150 group-open:rotate-180"
                />
            </summary>
            <ul className="flex flex-col gap-1 pt-1">
                {profiles
                    .filter((other) => other.id !== profile?.id)
                    .map((other) => (
                        <li key={other.id}>
                            <Link
                                href={`/profiles/${other.id}/selection`}
                                method="post"
                                as="button"
                                onClick={close}
                                className={`${rowClass} ${idleClass}`}
                            >
                                <Avatar profile={other} />
                                <span className="min-w-0 truncate">{other.name}</span>
                            </Link>
                        </li>
                    ))}
                <li>
                    <Link
                        href="/profiles"
                        onClick={close}
                        aria-current={managingProfiles ? 'page' : undefined}
                        className={`${rowClass} ${managingProfiles ? activeClass : idleClass}`}
                    >
                        Manage profiles
                    </Link>
                </li>
            </ul>
        </details>
    );
}

function Navigation({ onNavigate }: { onNavigate?: () => void }) {
    const { user } = usePage().props;

    return (
        <>
            <nav aria-label="Main" className="flex flex-col gap-6">
                <NavGroup items={reading} onNavigate={onNavigate} />
                <NavGroup items={managing} onNavigate={onNavigate} />
            </nav>
            <div className="mt-auto flex flex-col gap-2 border-t border-line pt-4">
                <ProfileSwitcher onNavigate={onNavigate} />
                <div className="flex items-center justify-between gap-2 pl-3">
                    <span className="min-w-0 truncate text-xs text-subtle">{user?.name}</span>
                    <Link href="/logout" method="post" as="button" className={buttonClass('ghost', 'sm')}>
                        <LogOut aria-hidden className="size-4" />
                        Log out
                    </Link>
                </div>
            </div>
        </>
    );
}

export default function AppLayout({ children }: { children: ReactNode }) {
    const { name } = usePage().props;
    const [menuOpen, setMenuOpen] = useState(false);

    return (
        <div className="lg:flex">
            <a
                href="#main"
                className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:rounded-md focus:bg-raised focus:px-4 focus:py-2"
            >
                Skip to content
            </a>

            <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b border-line bg-canvas pr-2 pl-4 lg:hidden">
                <Link href="/" className="rounded-sm">
                    <Brand name={name} />
                </Link>
                <Button variant="ghost" size="icon" aria-label="Open menu" onClick={() => setMenuOpen(true)}>
                    <Menu aria-hidden className="size-5" />
                </Button>
            </header>

            <Dialog open={menuOpen} onClose={() => setMenuOpen(false)} title="Menu" drawer>
                <div className="flex items-center justify-between">
                    <Brand name={name} />
                    <Button variant="ghost" size="icon" aria-label="Close menu" onClick={() => setMenuOpen(false)}>
                        <X aria-hidden className="size-5" />
                    </Button>
                </div>
                <Navigation onNavigate={() => setMenuOpen(false)} />
            </Dialog>

            <aside className="scrollbar-thin sticky top-0 hidden h-dvh w-60 shrink-0 flex-col gap-6 overflow-y-auto border-r border-line bg-surface p-4 lg:flex">
                <Link href="/" className="self-start rounded-sm px-3 py-2">
                    <Brand name={name} />
                </Link>
                <Navigation />
            </aside>

            <main id="main" className="min-w-0 flex-1 px-4 py-8 sm:px-8 lg:px-12 lg:py-12">
                <div className="mx-auto flex max-w-6xl flex-col gap-10">{children}</div>
            </main>

            <Toaster />
        </div>
    );
}
