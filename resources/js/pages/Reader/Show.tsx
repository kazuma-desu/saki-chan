import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    ArrowLeft,
    ArrowRight,
    Bookmark as BookmarkIcon,
    CloudDownload,
    Columns2,
    GalleryVertical,
    LoaderCircle,
    Maximize,
    MoveHorizontal,
    MoveVertical,
    RectangleVertical,
    RotateCcw,
    SlidersHorizontal,
    Trash,
    Undo2,
    WifiOff,
} from 'lucide-react';
import { useEffect, useEffectEvent, useMemo, useRef, useState } from 'react';
import type { FormEvent, MouseEvent, ReactNode } from 'react';

import { Button, buttonClass } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { inputClass } from '@/components/Field';
import { Toaster } from '@/components/Toast';
import { formatBytes, plural, workLabel } from '@/lib/format';
import type { Bookmark, Profile, Release, Series, Work } from '@/types/models';

import {
    announceProfile,
    flushPositions,
    offlineSupported,
    pendingPosition,
    putProgress,
    queuePosition,
    removeAllOffline,
    removeOffline,
    removeProfileOffline,
    saveOffline,
    storageUse,
    useOfflineCopies,
    useOnline,
} from './offline';
import { cycle, defaults, fits, modes, spreadsOf, useAutoContinue, usePrefs } from './prefs';
import type { Fit, Mode, Prefs } from './prefs';
import { parseJSON, useStored, writeStored } from './storage';

interface Neighbor {
    id: number;
    title: string;
    page_count: number;
}

interface Saved {
    page: number;
    completed: boolean;
    updated_at: string;
}

interface Props {
    release: Release;
    series: Series;
    work: Work;
    pages: { index: number; name: string; size: number }[] | null;
    problem: string;
    startPage: number;
    saved: Saved | null;
    bookmarks: Bookmark[];
    previous: Neighbor | null;
    next: Neighbor | null;
}

interface Place {
    page: number;
    label: string;
}

type Panel = 'bookmarks' | 'display' | 'offline' | null;

const modeNames: Record<Mode, string> = { single: 'Single page', spread: 'Two-page spread', scroll: 'Continuous' };
const fitNames: Record<Fit, string> = { height: 'Fit height', width: 'Fit width', original: 'Original size' };
const continueDelay = 5;
const panelClass =
    'scrollbar-thin fixed top-14 right-0 bottom-16 z-30 flex w-80 max-w-full flex-col gap-4 overflow-y-auto border-l border-line bg-surface p-4';

function PageImage({
    src,
    number,
    fit,
    lazy = false,
    align = 'center',
    onAspect,
}: {
    src: string;
    number: number;
    fit: Fit;
    lazy?: boolean;
    align?: 'center' | 'start' | 'end';
    onAspect?: (ratio: number) => void;
}) {
    const [state, setState] = useState<'pending' | 'failed' | number>('pending');
    const [attempt, setAttempt] = useState(0);
    const placeholder = fit === 'height' ? 'h-dvh w-full' : 'aspect-2/3 w-full';
    const justify = { center: 'justify-center', start: 'justify-start', end: 'justify-end' }[align];

    if (state === 'failed') {
        return (
            <div className={`relative z-20 flex flex-col items-center justify-center gap-4 text-center ${placeholder}`}>
                <p>Page {number} did not load.</p>
                <Button
                    onClick={() => {
                        setAttempt(attempt + 1);
                        setState('pending');
                    }}
                >
                    <RotateCcw aria-hidden className="size-4" />
                    Retry page {number}
                </Button>
            </div>
        );
    }

    return (
        <div className={`relative flex w-full items-center ${justify} ${state === 'pending' ? placeholder : ''}`}>
            {state === 'pending' && <LoaderCircle aria-hidden className="absolute size-8 animate-spin text-subtle" />}
            <img
                src={attempt ? `${src}?retry=${attempt}` : src}
                alt={`Page ${number}`}
                loading={lazy ? 'lazy' : 'eager'}
                decoding="async"
                draggable={false}
                onLoad={(event) => {
                    const ratio = event.currentTarget.naturalWidth / event.currentTarget.naturalHeight;
                    setState(ratio);
                    onAspect?.(ratio);
                }}
                onError={() => setState('failed')}
                className={`h-auto ${fit === 'original' ? 'w-auto max-w-none' : 'w-full'} ${state === 'pending' ? 'absolute opacity-0' : ''}`}
                style={
                    fit === 'height' && typeof state === 'number' ? { maxWidth: `calc(100dvh * ${state})` } : undefined
                }
            />
        </div>
    );
}

function Problem({ series, message }: { series: Series; message: string }) {
    return (
        <div className="flex min-h-dvh flex-col items-center justify-center gap-4 bg-black px-4 text-center">
            <h1 className="font-serif text-3xl leading-tight">This release can't be read</h1>
            <p className="measure wrap-anywhere text-muted">{message}</p>
            <Link href={`/series/${series.id}`} className={buttonClass('primary')}>
                <ArrowLeft aria-hidden className="size-4" />
                Back to {series.title}
            </Link>
        </div>
    );
}

function Choice<T extends string>({
    legend,
    value,
    options,
    onChange,
}: {
    legend: string;
    value: T;
    options: [T, string][];
    onChange: (value: T) => void;
}) {
    return (
        <fieldset className="flex flex-col gap-2">
            <legend className="mb-2 text-xs font-medium text-muted">{legend}</legend>
            <div className="flex flex-wrap gap-1">
                {options.map(([option, label]) => (
                    <button
                        key={option}
                        type="button"
                        aria-pressed={value === option}
                        onClick={() => onChange(option)}
                        className={buttonClass(value === option ? 'primary' : 'secondary', 'sm')}
                    >
                        {label}
                    </button>
                ))}
            </div>
        </fieldset>
    );
}

function Slider({
    label,
    value,
    min,
    max,
    onChange,
}: {
    label: string;
    value: number;
    min: number;
    max: number;
    onChange: (value: number) => void;
}) {
    return (
        <label className="flex flex-col gap-1">
            <span className="flex justify-between text-xs font-medium text-muted">
                {label}
                <span className="tabular-nums">{value}%</span>
            </span>
            <input
                type="range"
                min={min}
                max={max}
                step={5}
                value={value}
                onChange={(event) => onChange(Number(event.target.value))}
                className="h-9 accent-accent"
            />
        </label>
    );
}

function Toggle({
    checked,
    onChange,
    children,
}: {
    checked: boolean;
    onChange: (on: boolean) => void;
    children: ReactNode;
}) {
    return (
        <label className="flex min-h-9 items-center gap-2">
            <input
                type="checkbox"
                checked={checked}
                onChange={(event) => onChange(event.target.checked)}
                className="size-4 accent-accent"
            />
            <span>{children}</span>
        </label>
    );
}

function DisplayPanel({
    prefs,
    update,
    profile,
    series,
    autoContinue,
    setAutoContinue,
}: {
    prefs: Prefs;
    update: (changes: Partial<Prefs>) => void;
    profile: Profile;
    series: Series;
    autoContinue: boolean;
    setAutoContinue: (on: boolean) => void;
}) {
    return (
        <aside aria-label="Display" className={panelClass}>
            <p className="text-xs text-muted">
                Remembered for {profile.name} in {series.title} on this device.
            </p>
            <Choice
                legend="Layout"
                value={prefs.mode}
                options={modes.map((mode) => [mode, modeNames[mode]])}
                onChange={(mode) => update({ mode })}
            />
            <Choice
                legend="Direction"
                value={prefs.direction}
                options={[
                    ['rtl', 'Right to left'],
                    ['ltr', 'Left to right'],
                ]}
                onChange={(direction) => update({ direction })}
            />
            {prefs.mode === 'spread' && (
                <Toggle checked={prefs.coverAlone} onChange={(coverAlone) => update({ coverAlone })}>
                    Show the first page on its own
                </Toggle>
            )}
            <Choice
                legend="Size"
                value={prefs.fit}
                options={fits.map((fit) => [fit, fitNames[fit]])}
                onChange={(fit) => update({ fit })}
            />
            {prefs.fit === 'width' && (
                <Slider label="Width" value={prefs.width} min={30} max={100} onChange={(width) => update({ width })} />
            )}
            <Slider
                label="Brightness"
                value={prefs.brightness}
                min={50}
                max={150}
                onChange={(brightness) => update({ brightness })}
            />
            <Slider
                label="Contrast"
                value={prefs.contrast}
                min={50}
                max={150}
                onChange={(contrast) => update({ contrast })}
            />
            <Button size="sm" onClick={() => update(defaults)}>
                <RotateCcw aria-hidden className="size-4" />
                Reset display
            </Button>
            <div className="border-t border-line pt-4">
                <Toggle checked={autoContinue} onChange={setAutoContinue}>
                    Open the next release automatically when I finish
                </Toggle>
                <p className="mt-1 text-xs text-muted">Applies to every series for {profile.name}.</p>
            </div>
        </aside>
    );
}

function OfflinePanel({
    profile,
    release,
    series,
    work,
    count,
}: {
    profile: Profile;
    release: Release;
    series: Series;
    work: Work;
    count: number;
}) {
    const copies = useOfflineCopies(profile.id);
    const online = useOnline();
    const [done, setDone] = useState<number | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    const [usage, setUsage] = useState<number | null>(null);
    const [forgetting, setForgetting] = useState(false);
    const download = useRef<AbortController | null>(null);
    const copy = copies.find((saved) => saved.id === release.id);
    const total = copies.reduce((sum, saved) => sum + saved.bytes, 0);

    useEffect(() => {
        if (offlineSupported()) {
            void storageUse().then(setUsage);
        }
    }, [copies]);

    useEffect(() => () => download.current?.abort(), []);

    async function attempt(action: () => Promise<void>) {
        setFailure(null);
        try {
            await action();
        } catch (error) {
            setFailure(error instanceof Error ? error.message : 'Saki could not change the offline copies.');
        }
    }

    async function save() {
        const controller = new AbortController();
        download.current = controller;
        setDone(0);
        await attempt(async () => {
            try {
                await saveOffline(
                    profile.id,
                    {
                        id: release.id,
                        series: series.title,
                        title: workLabel(work),
                        pages: count,
                        pagesHash: release.pages_hash,
                    },
                    setDone,
                    controller.signal,
                );
            } catch (error) {
                throw controller.signal.aborted ? new Error('The download was cancelled.') : error;
            }
        });
        download.current = null;
        setDone(null);
    }

    if (!offlineSupported()) {
        return (
            <aside aria-label="Offline reading" className={panelClass}>
                <h2 className="font-medium">Offline reading</h2>
                <p className="text-muted">
                    This browser can't keep releases offline here. Offline reading needs Saki to be opened over HTTPS or
                    on localhost.
                </p>
            </aside>
        );
    }

    return (
        <aside aria-label="Offline reading" className={panelClass}>
            <div className="flex flex-col gap-1">
                <h2 className="font-medium">Offline reading</h2>
                <p className="text-xs text-muted">
                    Saved copies stay on this device for {profile.name} only. Other profiles can't open them offline.
                </p>
            </div>

            <div className="flex flex-col gap-2">
                {copy ? (
                    <p>
                        This release is saved ({formatBytes(copy.bytes)}).
                        {copy.pagesHash !== release.pages_hash && (
                            <span className="block text-danger">
                                The file changed since it was saved. Save it again.
                            </span>
                        )}
                    </p>
                ) : (
                    <p className="text-muted">This release is not saved on this device.</p>
                )}
                {done === null ? (
                    <div className="flex flex-wrap gap-2">
                        <Button variant="primary" size="sm" disabled={!online} onClick={() => void save()}>
                            <CloudDownload aria-hidden className="size-4" />
                            {copy ? 'Save again' : `Save ${plural(count, 'page')}`}
                        </Button>
                        {copy && (
                            <Button
                                variant="danger"
                                size="sm"
                                onClick={() => void attempt(() => removeOffline(profile.id, release.id))}
                            >
                                <Trash aria-hidden className="size-4" />
                                Remove
                            </Button>
                        )}
                    </div>
                ) : (
                    <div className="flex flex-col gap-2">
                        <progress value={done} max={count} className="w-full accent-accent" />
                        <p aria-live="polite" className="text-xs text-muted tabular-nums">
                            Saved {done} of {count} pages
                        </p>
                        <Button size="sm" onClick={() => download.current?.abort()}>
                            Cancel
                        </Button>
                    </div>
                )}
                {failure && <p className="text-xs text-danger">{failure}</p>}
            </div>

            <div className="flex flex-col gap-2 border-t border-line pt-4">
                <h3 className="text-xs font-medium text-muted">
                    Saved for {profile.name}: {plural(copies.length, 'release')}, {formatBytes(total)}
                </h3>
                {copies.length > 0 && (
                    <ul className="divide-y divide-line">
                        {copies.map((saved) => (
                            <li key={saved.id} className="flex items-center gap-1 py-1">
                                <a
                                    href={`/releases/${saved.id}/read`}
                                    className="flex min-h-9 min-w-0 flex-1 flex-col justify-center rounded-md px-2 py-1 hover:bg-fg/8"
                                >
                                    <span className="truncate font-medium">{saved.series}</span>
                                    <span className="truncate text-xs text-muted">
                                        {saved.title} · {formatBytes(saved.bytes)}
                                    </span>
                                </a>
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    aria-label={`Remove the offline copy of ${saved.series} ${saved.title}`}
                                    onClick={() => void attempt(() => removeOffline(profile.id, saved.id))}
                                >
                                    <Trash aria-hidden className="size-4" />
                                </Button>
                            </li>
                        ))}
                    </ul>
                )}
                {copies.length > 0 && (
                    <Button
                        variant="danger"
                        size="sm"
                        onClick={() => void attempt(() => removeProfileOffline(profile.id))}
                    >
                        Remove everything saved for {profile.name}
                    </Button>
                )}
                <Button variant="danger" size="sm" onClick={() => setForgetting(true)}>
                    Remove offline data for every profile
                </Button>
                {usage !== null && (
                    <p className="text-xs text-muted">Saki uses {formatBytes(usage)} of storage on this device.</p>
                )}
            </div>

            <Dialog open={forgetting} onClose={() => setForgetting(false)} title="Remove all offline data?">
                <p className="text-muted">
                    Every profile's saved releases are deleted from this device and offline reading is switched off
                    until someone saves a release again. Your library files and reading progress are not touched.
                </p>
                <div className="flex flex-wrap justify-end gap-2">
                    <Button onClick={() => setForgetting(false)}>Cancel</Button>
                    <Button
                        variant="danger"
                        onClick={() => {
                            setForgetting(false);
                            void attempt(removeAllOffline);
                        }}
                    >
                        Remove all
                    </Button>
                </div>
            </Dialog>
        </aside>
    );
}

export default function Show({
    release,
    series,
    work,
    pages,
    problem,
    startPage,
    saved,
    bookmarks,
    previous,
    next,
}: Props) {
    const { name, errors, profile } = usePage().props;
    const persona: Profile = profile ?? { id: 0, name: 'this profile', color: '' };
    const count = pages?.length ?? 0;
    const last = count - 1;

    const [prefs, update] = usePrefs(persona.id, series.id);
    const [autoContinue, setAutoContinue] = useAutoContinue(persona.id);
    const online = useOnline();
    const [page, setPage] = useState(Math.min(startPage, Math.max(last, 0)));
    const [aspects, setAspects] = useState<Record<number, number>>({});
    const [overlay, setOverlay] = useState(true);
    const [panel, setPanel] = useState<Panel>(null);
    const [note, setNote] = useState('');
    const [hint, setHint] = useState<string | null>(null);
    const [saveState, setSaveState] = useState<'saved' | 'queued' | 'failed'>('saved');
    const [stayed, setStayed] = useState(false);
    const [remaining, setRemaining] = useState(continueDelay);
    const savedPage = useRef(startPage);
    const pinned = useRef<number | null>(null);
    const sliding = useRef(false);
    const preloaded = useRef(new Map<string, HTMLImageElement>());
    const column = useRef<HTMLDivElement>(null);

    const paged = prefs.mode !== 'scroll';
    const ended = page > last;
    const current = Math.min(page, last);
    const spreads = useMemo(() => spreadsOf(count, aspects, prefs.coverAlone), [count, aspects, prefs.coverAlone]);
    const spread =
        prefs.mode === 'spread' && !ended ? (spreads.find((pair) => pair.includes(page)) ?? [current]) : [current];
    const first = spread[0];
    const reached = spread[spread.length - 1];
    const continuing = ended && autoContinue && next !== null && !stayed;
    const pageUrl = (index: number) => `/releases/${release.id}/pages/${index}`;
    const directionName = prefs.direction === 'rtl' ? 'right to left' : 'left to right';
    const noteAspect = (index: number, ratio: number) =>
        setAspects((known) => (known[index] === ratio ? known : { ...known, [index]: ratio }));

    const historyKey = `saki:reader-history:${persona.id}:${release.id}`;
    const storedHistory = useStored(historyKey, 'session');
    const seed: Place[] =
        saved && count > 0 && (saved.completed || saved.page !== startPage)
            ? [
                  {
                      page: saved.completed ? last : Math.min(saved.page, last),
                      label: saved.completed ? 'Where you finished' : 'Your saved place',
                  },
              ]
            : [];
    const history = storedHistory === null ? seed : parseJSON<Place[]>(storedHistory, []);

    function remember(places: Place[]) {
        writeStored(historyKey, JSON.stringify(places.slice(-20)), 'session');
    }

    function rememberHere(label: string) {
        if (history.at(-1)?.page !== current) {
            remember([...history, { page: current, label }]);
        }
    }

    function scrollToPage(index: number) {
        pinned.current = index;
        document.querySelector(`[data-page="${index}"]`)?.scrollIntoView();
    }

    function go(target: number) {
        const clamped = Math.max(0, Math.min(target, paged ? count : last));
        if (clamped === page) {
            if (target < 0) {
                setHint(`This is the first page. You are reading ${directionName}; press D to switch.`);
            }

            return;
        }
        setPage(clamped);
        if (paged) {
            window.scrollTo(0, 0);
        } else {
            scrollToPage(clamped);
        }
    }

    function jump(target: number, label: string) {
        if (Math.min(target, last) !== current) {
            rememberHere(label);
        }
        go(target);
    }

    function step(delta: 1 | -1) {
        if (prefs.mode !== 'spread') {
            go(page + delta);

            return;
        }
        if (ended) {
            go(delta < 0 ? (spreads.at(-1)?.[0] ?? last) : page);

            return;
        }
        const at = spreads.findIndex((pair) => pair.includes(page));
        go(delta > 0 ? (spreads[at + 1]?.[0] ?? count) : (spreads[at - 1]?.[0] ?? -1));
    }

    function returnTo(index: number) {
        const place = history[index];
        remember(history.slice(0, index));
        go(place.page);
        setHint(`Back to page ${place.page + 1}.`);
    }

    function addBookmark(text: string) {
        router.post(
            `/releases/${release.id}/bookmarks`,
            { page: current, note: text.trim() || null },
            { preserveScroll: true, preserveState: true, onSuccess: () => setNote('') },
        );
    }

    function submitBookmark(event: FormEvent) {
        event.preventDefault();
        addBookmark(note);
    }

    const save = useEffectEvent((keepalive: boolean) => {
        if (count === 0 || reached === savedPage.current) {
            return;
        }
        savedPage.current = reached;
        const position = reached;
        let refused = false;
        putProgress(persona.id, release.id, { page: position }, keepalive)
            .then((response) => {
                if (!response.ok || response.redirected) {
                    refused = true;
                    throw new Error(`Progress was refused with status ${response.status}`);
                }
                queuePosition(persona.id, release.id, null);
                setSaveState('saved');
            })
            .catch(() => {
                savedPage.current = -1;
                if (refused) {
                    setSaveState('failed');
                } else {
                    queuePosition(persona.id, release.id, position);
                    setSaveState('queued');
                }
            });
    });

    const reconnect = useEffectEvent(async () => {
        await flushPositions(persona.id);
        if (!pendingPosition(persona.id, release.id)) {
            savedPage.current = reached;
            setSaveState('saved');
        }
    });

    const onKey = useEffectEvent((event: KeyboardEvent) => {
        if (event.ctrlKey || event.metaKey || event.altKey || count === 0) {
            return;
        }
        pinned.current = null;
        const target = event.target as HTMLElement;
        if (target.closest('input, textarea, select')) {
            if (event.key === 'Escape') {
                target.blur();
            }

            return;
        }
        if (event.key === ' ' && target.closest('button, a')) {
            return;
        }

        const forward = prefs.direction === 'ltr' ? 'ArrowRight' : 'ArrowLeft';
        const backward = prefs.direction === 'ltr' ? 'ArrowLeft' : 'ArrowRight';

        switch (event.key) {
            case forward:
                step(1);
                break;
            case backward:
            case 'Backspace':
                step(-1);
                break;
            case ' ':
            case 'PageDown':
                if (!paged) {
                    return;
                }
                step(1);
                break;
            case 'PageUp':
                if (!paged) {
                    return;
                }
                step(-1);
                break;
            case 'Home':
                jump(0, 'Before jumping to the first page');
                break;
            case 'End':
                jump(last, 'Before jumping to the last page');
                break;
            case 'u':
                if (history.length > 0) {
                    returnTo(history.length - 1);
                }
                break;
            case 'f':
                update({ fit: cycle(fits, prefs.fit) });
                break;
            case 'm':
                update({ mode: cycle(modes, prefs.mode) });
                break;
            case 'd':
                update({ direction: prefs.direction === 'rtl' ? 'ltr' : 'rtl' });
                break;
            case 'b':
                if (bookmarks.some((bookmark) => bookmark.page === current)) {
                    setOverlay(true);
                    setPanel('bookmarks');
                } else {
                    addBookmark('');
                }
                break;
            case 'Escape':
                if (panel) {
                    setPanel(null);
                } else {
                    router.visit(`/series/${series.id}`);
                }
                break;
            default:
                return;
        }
        event.preventDefault();
    });

    const openAtStart = useEffectEvent(() => {
        if (count === 0) {
            return;
        }
        const hash = /^#p=(\d+)$/.exec(window.location.hash);
        const pending = pendingPosition(persona.id, release.id);
        const target = hash
            ? Number(hash[1])
            : pending &&
                (!saved || Date.parse(pending.read_at) >= Date.parse(saved.updated_at)) &&
                !new URLSearchParams(window.location.search).has('page')
              ? pending.page
              : null;
        if (target !== null) {
            const index = Math.min(target, last);
            if (!hash) savedPage.current = index;
            setPage(index);
            scrollToPage(index);
        }
    });

    const restoreScroll = useEffectEvent(() => {
        if (!paged) {
            scrollToPage(current);
        }
    });

    useEffect(() => {
        restoreScroll();
    }, [prefs.mode, prefs.fit]);

    useEffect(() => {
        openAtStart();
        void announceProfile(persona.id);
        void flushPositions(persona.id);
    }, [persona.id]);

    useEffect(() => {
        if (paged || count === 0) {
            return;
        }
        const observer = new IntersectionObserver(
            (entries) => {
                for (const entry of entries) {
                    if (entry.isIntersecting) {
                        setPage(Number((entry.target as HTMLElement).dataset.page));
                    }
                }
            },
            { rootMargin: '-25% 0px -75% 0px' },
        );
        document.querySelectorAll('[data-page]').forEach((element) => observer.observe(element));

        // Pages above the target change height as they load, so the target is re-aligned until the reader scrolls.
        const settle = new ResizeObserver(() => {
            if (pinned.current !== null) {
                document.querySelector(`[data-page="${pinned.current}"]`)?.scrollIntoView();
            }
        });
        if (column.current) {
            settle.observe(column.current);
        }
        const unpin = () => {
            pinned.current = null;
        };
        window.addEventListener('wheel', unpin, { passive: true });
        window.addEventListener('touchmove', unpin, { passive: true });
        window.addEventListener('pointerdown', unpin);

        return () => {
            observer.disconnect();
            settle.disconnect();
            window.removeEventListener('wheel', unpin);
            window.removeEventListener('touchmove', unpin);
            window.removeEventListener('pointerdown', unpin);
        };
    }, [paged, count]);

    useEffect(() => {
        if (count === 0) {
            return;
        }
        const connection = (navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } })
            .connection;
        const frugal = Boolean(connection?.saveData) || (connection?.effectiveType ?? '').endsWith('2g');
        const ahead = prefs.mode === 'scroll' ? 0 : frugal ? 1 : prefs.mode === 'spread' ? 4 : 3;
        const wanted: [string, number | null][] = [];
        for (let index = reached + 1; index <= Math.min(count - 1, reached + ahead); index++) {
            wanted.push([`/releases/${release.id}/pages/${index}`, index]);
        }
        if (!frugal && prefs.mode !== 'scroll' && first > 0) {
            wanted.push([`/releases/${release.id}/pages/${first - 1}`, first - 1]);
        }
        if (next && next.page_count > 0 && count - 1 - reached <= Math.max(ahead, 2)) {
            for (let index = 0; index < Math.min(next.page_count, frugal ? 1 : 2); index++) {
                wanted.push([`/releases/${next.id}/pages/${index}`, null]);
            }
        }
        const cache = preloaded.current;
        for (const [url, index] of wanted) {
            if (cache.has(url)) {
                continue;
            }
            const image = new Image();
            image.decoding = 'async';
            if (index !== null) {
                image.onload = () => {
                    const ratio = image.naturalWidth / image.naturalHeight;
                    setAspects((known) => (known[index] === ratio ? known : { ...known, [index]: ratio }));
                };
            }
            image.src = url;
            cache.set(url, image);
            if (cache.size > 16) {
                cache.delete(cache.keys().next().value as string);
            }
        }
    }, [count, first, reached, prefs.mode, next, release.id]);

    useEffect(() => {
        const timer = setTimeout(() => save(false), 800);

        return () => clearTimeout(timer);
    }, [reached]);

    useEffect(() => {
        const flush = () => {
            if (document.visibilityState === 'hidden') {
                save(true);
            }
        };
        const onOnline = () => void reconnect();
        document.addEventListener('visibilitychange', flush);
        window.addEventListener('keydown', onKey);
        window.addEventListener('online', onOnline);

        return () => {
            document.removeEventListener('visibilitychange', flush);
            window.removeEventListener('keydown', onKey);
            window.removeEventListener('online', onOnline);
            save(true);
        };
    }, []);

    useEffect(() => {
        if (!continuing || !next) {
            return;
        }
        const started = Date.now();
        const timer = setInterval(() => {
            const left = continueDelay - Math.floor((Date.now() - started) / 1000);
            if (left > 0) {
                setRemaining(left);
            } else {
                clearInterval(timer);
                router.visit(`/releases/${next.id}/read`);
            }
        }, 250);

        return () => {
            clearInterval(timer);
            setRemaining(continueDelay);
        };
    }, [continuing, next]);

    useEffect(() => {
        if (!hint) {
            return;
        }
        const timer = setTimeout(() => setHint(null), 4000);

        return () => clearTimeout(timer);
    }, [hint]);

    if (problem || count === 0) {
        return (
            <>
                <Head title={`${series.title} - ${name}`} />
                <Problem series={series} message={problem || 'This release has no pages.'} />
            </>
        );
    }

    const finished = (
        <div
            data-page={paged ? undefined : count}
            className="relative z-20 flex flex-col items-center gap-4 px-4 py-16 text-center"
        >
            <h2 className="font-serif text-2xl leading-tight">You finished {workLabel(work)}</h2>
            {!next && <p className="text-muted">That was the last readable release in this series.</p>}
            {continuing && next && (
                <p aria-live="polite" className="tabular-nums">
                    Opening {next.title} in {remaining}s
                </p>
            )}
            <div className="flex flex-wrap justify-center gap-2">
                {next && (
                    <Link href={`/releases/${next.id}/read`} className={buttonClass('primary')}>
                        Next: {next.title}
                    </Link>
                )}
                {continuing && <Button onClick={() => setStayed(true)}>Stay here</Button>}
                <Link href={`/series/${series.id}`} className={buttonClass()}>
                    Back to {series.title}
                </Link>
            </div>
            {next && (
                <Toggle checked={autoContinue} onChange={setAutoContinue}>
                    Open the next release automatically
                </Toggle>
            )}
        </div>
    );

    function turn(delta: 1 | -1) {
        setOverlay(false);
        setPanel(null);
        step(delta);
    }

    function toggle(name: Exclude<Panel, null>) {
        setPanel(panel === name ? null : name);
    }

    const backward = { label: 'Previous page', go: () => turn(-1) };
    const forward = { label: 'Next page', go: () => turn(1) };
    const [leftZone, rightZone] = prefs.direction === 'ltr' ? [backward, forward] : [forward, backward];
    const zoneClass = '-outline-offset-4';
    // A clicked control must not take focus, or Space would press it again instead of turning the page.
    const keepFocus = (event: MouseEvent) => event.preventDefault();
    const toggleClass = `${buttonClass('ghost', 'sm')} sm:min-w-32`;
    const look = {
        filter:
            prefs.brightness !== 100 || prefs.contrast !== 100
                ? `brightness(${prefs.brightness}%) contrast(${prefs.contrast}%)`
                : undefined,
        maxWidth: prefs.fit === 'width' ? `${prefs.width}%` : undefined,
    };
    const shown = spread.length === 2 ? `${spread[0] + 1}–${spread[1] + 1}` : `${current + 1}`;
    const undoTo = history.at(-1);

    return (
        <div className="min-h-dvh bg-black">
            <Head title={`${series.title} - ${name}`} />

            <main className="mx-auto" style={look}>
                {!paged ? (
                    <div ref={column} className="flex flex-col items-center">
                        {pages?.map(({ index }) => (
                            <div key={index} data-page={index} className="flex w-full justify-center">
                                <PageImage
                                    src={pageUrl(index)}
                                    number={index + 1}
                                    fit={prefs.fit}
                                    lazy
                                    onAspect={(ratio) => noteAspect(index, ratio)}
                                />
                            </div>
                        ))}
                        {finished}
                    </div>
                ) : ended ? (
                    <div className="flex min-h-dvh items-center justify-center">{finished}</div>
                ) : (
                    <div
                        className={`flex min-h-dvh items-center justify-center-safe ${prefs.direction === 'rtl' ? 'flex-row-reverse' : ''}`}
                    >
                        {spread.map((index, position) => (
                            <div
                                key={index}
                                className={`flex ${spread.length === 2 ? 'w-1/2' : 'w-full justify-center-safe'}`}
                            >
                                <PageImage
                                    src={pageUrl(index)}
                                    number={index + 1}
                                    fit={prefs.fit}
                                    align={
                                        spread.length === 1
                                            ? 'center'
                                            : (position === 0) === (prefs.direction === 'ltr')
                                              ? 'end'
                                              : 'start'
                                    }
                                    onAspect={(ratio) => noteAspect(index, ratio)}
                                />
                            </div>
                        ))}
                    </div>
                )}
            </main>

            <div className={`fixed inset-0 z-10 grid ${paged ? 'grid-cols-3' : 'grid-cols-1'}`}>
                {paged && (
                    <button
                        type="button"
                        aria-label={leftZone.label}
                        onMouseDown={keepFocus}
                        onClick={leftZone.go}
                        className={zoneClass}
                    />
                )}
                <button
                    type="button"
                    aria-label={overlay ? 'Hide controls' : 'Show controls'}
                    onMouseDown={keepFocus}
                    onClick={() => setOverlay(!overlay)}
                    className={zoneClass}
                />
                {paged && (
                    <button
                        type="button"
                        aria-label={rightZone.label}
                        onMouseDown={keepFocus}
                        onClick={rightZone.go}
                        className={zoneClass}
                    />
                )}
            </div>

            {overlay && (
                <>
                    <header className="fixed inset-x-0 top-0 z-30 flex h-14 items-center gap-1 border-b border-line bg-canvas px-2">
                        <Link
                            href={`/series/${series.id}`}
                            aria-label={`Back to ${series.title}`}
                            className={buttonClass('ghost', 'icon')}
                        >
                            <ArrowLeft aria-hidden className="size-5" />
                        </Link>
                        <div className="min-w-0 flex-1 px-1">
                            <p className="truncate font-medium">{series.title}</p>
                            <p className="truncate text-xs text-muted">{workLabel(work)}</p>
                        </div>
                        {!online && (
                            <span title="You're offline" className="px-2 text-muted">
                                <WifiOff aria-hidden className="size-4" />
                                <span className="sr-only">You're offline</span>
                            </span>
                        )}
                        <button
                            type="button"
                            title="Switch layout (M)"
                            onMouseDown={keepFocus}
                            onClick={() => update({ mode: cycle(modes, prefs.mode) })}
                            className={toggleClass}
                        >
                            {prefs.mode === 'single' && <RectangleVertical aria-hidden className="size-4" />}
                            {prefs.mode === 'spread' && <Columns2 aria-hidden className="size-4" />}
                            {prefs.mode === 'scroll' && <GalleryVertical aria-hidden className="size-4" />}
                            <span className="sr-only sm:not-sr-only">{modeNames[prefs.mode]}</span>
                        </button>
                        <button
                            type="button"
                            title="Switch reading direction (D)"
                            onMouseDown={keepFocus}
                            onClick={() => update({ direction: prefs.direction === 'rtl' ? 'ltr' : 'rtl' })}
                            className={toggleClass}
                        >
                            {prefs.direction === 'rtl' ? (
                                <ArrowLeft aria-hidden className="size-4" />
                            ) : (
                                <ArrowRight aria-hidden className="size-4" />
                            )}
                            <span className="sr-only sm:not-sr-only">
                                {prefs.direction === 'rtl' ? 'Right to left' : 'Left to right'}
                            </span>
                        </button>
                        <button
                            type="button"
                            title="Switch page size (F)"
                            onMouseDown={keepFocus}
                            onClick={() => update({ fit: cycle(fits, prefs.fit) })}
                            className={toggleClass}
                        >
                            {prefs.fit === 'height' && <MoveVertical aria-hidden className="size-4" />}
                            {prefs.fit === 'width' && <MoveHorizontal aria-hidden className="size-4" />}
                            {prefs.fit === 'original' && <Maximize aria-hidden className="size-4" />}
                            <span className="sr-only sm:not-sr-only">{fitNames[prefs.fit]}</span>
                        </button>
                        <button
                            type="button"
                            title="Display settings"
                            aria-expanded={panel === 'display'}
                            onClick={() => toggle('display')}
                            className={buttonClass('ghost', 'icon')}
                        >
                            <SlidersHorizontal aria-hidden className="size-4" />
                            <span className="sr-only">Display settings</span>
                        </button>
                        <button
                            type="button"
                            title="Offline reading"
                            aria-expanded={panel === 'offline'}
                            onClick={() => toggle('offline')}
                            className={buttonClass('ghost', 'icon')}
                        >
                            <CloudDownload aria-hidden className="size-4" />
                            <span className="sr-only">Offline reading</span>
                        </button>
                        <button
                            type="button"
                            title="Bookmarks and recent places (B adds a bookmark)"
                            aria-expanded={panel === 'bookmarks'}
                            onClick={() => toggle('bookmarks')}
                            className={buttonClass('ghost', 'sm')}
                        >
                            <BookmarkIcon aria-hidden className="size-4" />
                            <span className="sr-only sm:not-sr-only">Bookmarks</span>
                            <span className="tabular-nums">{bookmarks.length}</span>
                        </button>
                    </header>

                    {panel === 'display' && (
                        <DisplayPanel
                            prefs={prefs}
                            update={update}
                            profile={persona}
                            series={series}
                            autoContinue={autoContinue}
                            setAutoContinue={setAutoContinue}
                        />
                    )}

                    {panel === 'offline' && (
                        <OfflinePanel profile={persona} release={release} series={series} work={work} count={count} />
                    )}

                    {panel === 'bookmarks' && (
                        <aside aria-label="Bookmarks" className={panelClass}>
                            <form onSubmit={submitBookmark} className="flex flex-col gap-2">
                                <label htmlFor="bookmark-note" className="text-xs font-medium text-muted">
                                    Note for page {current + 1}
                                </label>
                                <input
                                    id="bookmark-note"
                                    value={note}
                                    maxLength={255}
                                    onChange={(event) => setNote(event.target.value)}
                                    aria-invalid={errors.note ? true : undefined}
                                    className={inputClass}
                                />
                                {errors.note && <p className="text-xs text-danger">{errors.note}</p>}
                                <Button type="submit" variant="primary" size="sm">
                                    Bookmark page {current + 1}
                                </Button>
                            </form>
                            {bookmarks.length === 0 ? (
                                <p className="text-muted">No bookmarks in this release yet.</p>
                            ) : (
                                <ul className="divide-y divide-line">
                                    {bookmarks.map((bookmark) => (
                                        <li key={bookmark.id} className="flex items-center gap-1 py-1">
                                            <button
                                                type="button"
                                                onClick={() => jump(bookmark.page, 'Before opening a bookmark')}
                                                className="flex min-h-9 min-w-0 flex-1 flex-col justify-center rounded-md px-2 py-1 text-left hover:bg-fg/8 pointer-coarse:min-h-11"
                                            >
                                                <span className="font-medium tabular-nums">
                                                    Page {bookmark.page + 1}
                                                </span>
                                                {bookmark.note && (
                                                    <span className="truncate text-xs text-muted">{bookmark.note}</span>
                                                )}
                                            </button>
                                            <Button
                                                variant="ghost"
                                                size="icon"
                                                aria-label={`Delete the bookmark on page ${bookmark.page + 1}`}
                                                onClick={() =>
                                                    router.delete(`/bookmarks/${bookmark.id}`, {
                                                        preserveScroll: true,
                                                        preserveState: true,
                                                    })
                                                }
                                            >
                                                <Trash aria-hidden className="size-4" />
                                            </Button>
                                        </li>
                                    ))}
                                </ul>
                            )}
                            <div className="flex flex-col gap-2 border-t border-line pt-4">
                                <h2 className="text-xs font-medium text-muted">Recent places (U goes back)</h2>
                                {history.length === 0 ? (
                                    <p className="text-muted">Jumps you make are listed here so you can undo them.</p>
                                ) : (
                                    <ul className="divide-y divide-line">
                                        {history
                                            .map((place, index) => ({ place, index }))
                                            .reverse()
                                            .map(({ place, index }) => (
                                                <li key={`${index}-${place.page}`}>
                                                    <button
                                                        type="button"
                                                        onClick={() => returnTo(index)}
                                                        className="flex min-h-9 w-full flex-col justify-center rounded-md px-2 py-1 text-left hover:bg-fg/8 pointer-coarse:min-h-11"
                                                    >
                                                        <span className="font-medium tabular-nums">
                                                            Page {place.page + 1}
                                                        </span>
                                                        <span className="text-xs text-muted">{place.label}</span>
                                                    </button>
                                                </li>
                                            ))}
                                    </ul>
                                )}
                            </div>
                        </aside>
                    )}

                    <footer className="fixed inset-x-0 bottom-0 z-30 flex h-16 items-center gap-3 border-t border-line bg-canvas px-3">
                        {previous && (
                            <Link
                                href={`/releases/${previous.id}/read`}
                                title={`Previous: ${previous.title}`}
                                className={buttonClass('ghost', 'sm')}
                            >
                                <span className="sr-only sm:not-sr-only">Previous: {previous.title}</span>
                                <span aria-hidden className="sm:hidden">
                                    Prev
                                </span>
                            </Link>
                        )}
                        {undoTo && (
                            <button
                                type="button"
                                title={`Back to page ${undoTo.page + 1} (U)`}
                                onMouseDown={keepFocus}
                                onClick={() => returnTo(history.length - 1)}
                                className={buttonClass('ghost', 'sm')}
                            >
                                <Undo2 aria-hidden className="size-4" />
                                <span className="sr-only sm:not-sr-only">Page {undoTo.page + 1}</span>
                            </button>
                        )}
                        <input
                            type="range"
                            aria-label="Page"
                            dir={prefs.direction}
                            min={1}
                            max={count}
                            value={current + 1}
                            onChange={(event) => {
                                if (!sliding.current) {
                                    sliding.current = true;
                                    rememberHere('Before using the slider');
                                }
                                go(Number(event.target.value) - 1);
                            }}
                            onPointerUp={() => (sliding.current = false)}
                            onKeyUp={() => (sliding.current = false)}
                            onBlur={() => (sliding.current = false)}
                            className="h-11 min-w-0 flex-1 accent-accent"
                        />
                        <span className="whitespace-nowrap tabular-nums">
                            {shown} / {count}
                        </span>
                        {next && (
                            <Link
                                href={`/releases/${next.id}/read`}
                                title={`Next: ${next.title}`}
                                className={buttonClass('ghost', 'sm')}
                            >
                                <span className="sr-only sm:not-sr-only">Next: {next.title}</span>
                                <span aria-hidden className="sm:hidden">
                                    Next
                                </span>
                            </Link>
                        )}
                    </footer>
                </>
            )}

            <div
                aria-live="polite"
                className="pointer-events-none fixed inset-x-4 bottom-20 z-30 flex flex-col items-center gap-2"
            >
                {hint && <p className="rounded-md border border-line bg-raised px-3 py-2 shadow-pop">{hint}</p>}
                {saveState === 'queued' && (
                    <p className="rounded-md border border-line bg-raised px-3 py-2 shadow-pop">
                        Saki can't be reached. Your place is kept on this device and syncs when you're back online.
                    </p>
                )}
                {saveState === 'failed' && (
                    <p className="rounded-md border border-line bg-raised px-3 py-2 text-danger shadow-pop">
                        Your place could not be saved. Saki tries again when you turn the page.
                    </p>
                )}
            </div>

            <Toaster />
        </div>
    );
}
