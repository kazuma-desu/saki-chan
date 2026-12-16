import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    ArrowLeft,
    ArrowRight,
    Bookmark as BookmarkIcon,
    GalleryVertical,
    LoaderCircle,
    MoveHorizontal,
    MoveVertical,
    RectangleVertical,
    RotateCcw,
    Trash,
} from 'lucide-react';
import { useEffect, useEffectEvent, useMemo, useRef, useState, useSyncExternalStore } from 'react';
import type { FormEvent, MouseEvent } from 'react';

import { Button, buttonClass } from '@/components/Button';
import { inputClass } from '@/components/Field';
import { Toaster } from '@/components/Toast';
import { xsrfToken } from '@/lib/csrf';
import { workLabel } from '@/lib/format';
import type { Bookmark, Release, Series, Work } from '@/types/models';

interface Neighbor {
    id: number;
    title: string;
}

interface Props {
    release: Release;
    series: Series;
    work: Work;
    pages: { index: number; name: string; size: number }[] | null;
    problem: string;
    startPage: number;
    bookmarks: Bookmark[];
    previous: Neighbor | null;
    next: Neighbor | null;
}

interface Prefs {
    mode: 'single' | 'scroll';
    direction: 'ltr' | 'rtl';
    fit: 'height' | 'width';
}

const defaults: Prefs = { mode: 'single', direction: 'rtl', fit: 'height' };
const prefsChanged = 'saki:reader-prefs';
const memory = new Map<string, string>();

function subscribe(notify: () => void) {
    window.addEventListener('storage', notify);
    window.addEventListener(prefsChanged, notify);

    return () => {
        window.removeEventListener('storage', notify);
        window.removeEventListener(prefsChanged, notify);
    };
}

function stored(key: string): string | null {
    try {
        return localStorage.getItem(key) ?? memory.get(key) ?? null;
    } catch {
        return memory.get(key) ?? null;
    }
}

function parse(raw: string | null): Prefs {
    try {
        const saved = JSON.parse(raw ?? '{}') as Partial<Prefs>;

        return {
            mode: saved.mode === 'scroll' ? 'scroll' : defaults.mode,
            direction: saved.direction === 'ltr' ? 'ltr' : defaults.direction,
            fit: saved.fit === 'width' ? 'width' : defaults.fit,
        };
    } catch {
        return defaults;
    }
}

function usePrefs(seriesId: number): [Prefs, (changes: Partial<Prefs>) => void] {
    const key = `saki:reader:${seriesId}`;
    const raw = useSyncExternalStore(
        subscribe,
        () => stored(key),
        () => null,
    );
    const prefs = useMemo(() => parse(raw), [raw]);

    function update(changes: Partial<Prefs>) {
        const value = JSON.stringify({ ...prefs, ...changes });
        try {
            localStorage.setItem(key, value);
        } catch {
            memory.set(key, value);
        }
        window.dispatchEvent(new Event(prefsChanged));
    }

    return [prefs, update];
}

function PageImage({
    src,
    number,
    fit,
    lazy = false,
}: {
    src: string;
    number: number;
    fit: Prefs['fit'];
    lazy?: boolean;
}) {
    const [state, setState] = useState<'pending' | 'failed' | number>('pending');
    const [attempt, setAttempt] = useState(0);
    const placeholder = fit === 'height' ? 'h-dvh w-full' : 'aspect-2/3 w-full';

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
        <div className={`relative flex items-center justify-center ${state === 'pending' ? placeholder : ''}`}>
            {state === 'pending' && <LoaderCircle aria-hidden className="absolute size-8 animate-spin text-subtle" />}
            <img
                src={attempt ? `${src}?retry=${attempt}` : src}
                alt={`Page ${number}`}
                loading={lazy ? 'lazy' : 'eager'}
                decoding="async"
                draggable={false}
                onLoad={(event) => setState(event.currentTarget.naturalWidth / event.currentTarget.naturalHeight)}
                onError={() => setState('failed')}
                className={`h-auto w-full ${state === 'pending' ? 'absolute opacity-0' : ''}`}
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

export default function Show({ release, series, work, pages, problem, startPage, bookmarks, previous, next }: Props) {
    const { name, errors } = usePage().props;
    const count = pages?.length ?? 0;
    const last = count - 1;

    const [prefs, update] = usePrefs(series.id);
    const [page, setPage] = useState(Math.min(startPage, Math.max(last, 0)));
    const [overlay, setOverlay] = useState(true);
    const [panel, setPanel] = useState(false);
    const [note, setNote] = useState('');
    const [hint, setHint] = useState<string | null>(null);
    const [saveFailed, setSaveFailed] = useState(false);
    const savedPage = useRef(startPage);
    const pinned = useRef<number | null>(null);
    const column = useRef<HTMLDivElement>(null);

    const single = prefs.mode === 'single';
    const current = Math.min(page, last);
    const ended = page > last;
    const pageUrl = (index: number) => `/releases/${release.id}/pages/${index}`;
    const directionName = prefs.direction === 'rtl' ? 'right to left' : 'left to right';

    function scrollToPage(index: number) {
        pinned.current = index;
        document.querySelector(`[data-page="${index}"]`)?.scrollIntoView();
    }

    function go(target: number) {
        const clamped = Math.max(0, Math.min(target, single ? count : last));
        if (clamped === page) {
            if (target < 0) {
                setHint(`This is the first page. You are reading ${directionName}; press D to switch.`);
            }

            return;
        }
        setPage(clamped);
        if (single) {
            window.scrollTo(0, 0);
        } else {
            scrollToPage(clamped);
        }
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
        if (count === 0 || current === savedPage.current) {
            return;
        }
        savedPage.current = current;
        fetch(`/releases/${release.id}/progress`, {
            method: 'PUT',
            credentials: 'same-origin',
            keepalive,
            headers: {
                'Content-Type': 'application/json',
                Accept: 'application/json',
                'X-XSRF-TOKEN': xsrfToken(),
                'X-Requested-With': 'XMLHttpRequest',
            },
            body: JSON.stringify({ page: current }),
        })
            .then((response) => {
                if (!response.ok) {
                    throw new Error(`Progress was refused with status ${response.status}`);
                }
                setSaveFailed(false);
            })
            .catch(() => {
                savedPage.current = -1;
                setSaveFailed(true);
            });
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
                go(page + 1);
                break;
            case backward:
            case 'Backspace':
                go(page - 1);
                break;
            case ' ':
            case 'PageDown':
                if (!single) {
                    return;
                }
                go(page + 1);
                break;
            case 'PageUp':
                if (!single) {
                    return;
                }
                go(page - 1);
                break;
            case 'Home':
                go(0);
                break;
            case 'End':
                go(last);
                break;
            case 'f':
                update({ fit: prefs.fit === 'height' ? 'width' : 'height' });
                break;
            case 'm':
                update({ mode: single ? 'scroll' : 'single' });
                break;
            case 'd':
                update({ direction: prefs.direction === 'rtl' ? 'ltr' : 'rtl' });
                break;
            case 'b':
                if (bookmarks.some((bookmark) => bookmark.page === current)) {
                    setOverlay(true);
                    setPanel(true);
                } else {
                    addBookmark('');
                }
                break;
            case 'Escape':
                if (panel) {
                    setPanel(false);
                } else {
                    router.visit(`/series/${series.id}`);
                }
                break;
            default:
                return;
        }
        event.preventDefault();
    });

    const openAtHash = useEffectEvent(() => {
        const match = /^#p=(\d+)$/.exec(window.location.hash);
        if (match && count > 0) {
            const index = Math.min(Number(match[1]), last);
            setPage(index);
            scrollToPage(index);
        }
    });

    const restoreScroll = useEffectEvent(() => {
        if (!single) {
            scrollToPage(current);
        }
    });

    useEffect(() => {
        restoreScroll();
    }, [prefs.mode, prefs.fit]);

    useEffect(() => {
        openAtHash();
    }, []);

    useEffect(() => {
        if (single || count === 0) {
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
    }, [single, count]);

    useEffect(() => {
        if (!single) {
            return;
        }
        for (const index of [page + 1, page + 2]) {
            if (index <= last) {
                new Image().src = `/releases/${release.id}/pages/${index}`;
            }
        }
    }, [single, page, last, release.id]);

    useEffect(() => {
        const timer = setTimeout(() => save(false), 800);

        return () => clearTimeout(timer);
    }, [page]);

    useEffect(() => {
        const flush = () => {
            if (document.visibilityState === 'hidden') {
                save(true);
            }
        };
        document.addEventListener('visibilitychange', flush);
        window.addEventListener('keydown', onKey);

        return () => {
            document.removeEventListener('visibilitychange', flush);
            window.removeEventListener('keydown', onKey);
            save(true);
        };
    }, []);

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
        <div className="relative z-20 flex flex-col items-center gap-4 px-4 py-16 text-center">
            <h2 className="font-serif text-2xl leading-tight">You finished {workLabel(work)}</h2>
            {!next && <p className="text-muted">That was the last readable release in this series.</p>}
            <div className="flex flex-wrap justify-center gap-2">
                {next && (
                    <Link href={`/releases/${next.id}/read`} className={buttonClass('primary')}>
                        Next: {next.title}
                    </Link>
                )}
                <Link href={`/series/${series.id}`} className={buttonClass()}>
                    Back to {series.title}
                </Link>
            </div>
        </div>
    );

    function turn(target: number) {
        setOverlay(false);
        setPanel(false);
        go(target);
    }

    const backward = { label: 'Previous page', go: () => turn(page - 1) };
    const forward = { label: 'Next page', go: () => turn(page + 1) };
    const [leftZone, rightZone] = prefs.direction === 'ltr' ? [backward, forward] : [forward, backward];
    const zoneClass = '-outline-offset-4';
    // A clicked control must not take focus, or Space would press it again instead of turning the page.
    const keepFocus = (event: MouseEvent) => event.preventDefault();
    const toggleClass = `${buttonClass('ghost', 'sm')} sm:min-w-32`;

    return (
        <div className="min-h-dvh bg-black">
            <Head title={`${series.title} - ${name}`} />

            <main>
                {single ? (
                    <div className="flex min-h-dvh items-center justify-center">
                        {ended ? (
                            finished
                        ) : (
                            <PageImage key={page} src={pageUrl(page)} number={page + 1} fit={prefs.fit} />
                        )}
                    </div>
                ) : (
                    <div ref={column} className="flex flex-col items-center">
                        {pages?.map(({ index }) => (
                            <div key={index} data-page={index} className="flex w-full justify-center">
                                <PageImage src={pageUrl(index)} number={index + 1} fit={prefs.fit} lazy />
                            </div>
                        ))}
                        {finished}
                    </div>
                )}
            </main>

            <div className={`fixed inset-0 z-10 grid ${single ? 'grid-cols-3' : 'grid-cols-1'}`}>
                {single && (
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
                {single && (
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
                        <button
                            type="button"
                            title="Switch reading mode (M)"
                            onMouseDown={keepFocus}
                            onClick={() => update({ mode: single ? 'scroll' : 'single' })}
                            className={toggleClass}
                        >
                            {single ? (
                                <RectangleVertical aria-hidden className="size-4" />
                            ) : (
                                <GalleryVertical aria-hidden className="size-4" />
                            )}
                            <span className="sr-only sm:not-sr-only">{single ? 'Single page' : 'Continuous'}</span>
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
                            title="Switch page fit (F)"
                            onMouseDown={keepFocus}
                            onClick={() => update({ fit: prefs.fit === 'height' ? 'width' : 'height' })}
                            className={toggleClass}
                        >
                            {prefs.fit === 'height' ? (
                                <MoveVertical aria-hidden className="size-4" />
                            ) : (
                                <MoveHorizontal aria-hidden className="size-4" />
                            )}
                            <span className="sr-only sm:not-sr-only">
                                {prefs.fit === 'height' ? 'Fit height' : 'Fit width'}
                            </span>
                        </button>
                        <button
                            type="button"
                            title="Bookmarks (B adds one)"
                            aria-expanded={panel}
                            onClick={() => setPanel(!panel)}
                            className={buttonClass('ghost', 'sm')}
                        >
                            <BookmarkIcon aria-hidden className="size-4" />
                            <span className="sr-only sm:not-sr-only">Bookmarks</span>
                            <span className="tabular-nums">{bookmarks.length}</span>
                        </button>
                    </header>

                    {panel && (
                        <aside
                            aria-label="Bookmarks"
                            className="scrollbar-thin fixed top-14 right-0 bottom-16 z-30 flex w-80 max-w-full flex-col gap-4 overflow-y-auto border-l border-line bg-surface p-4"
                        >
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
                                                onClick={() => go(bookmark.page)}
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
                        <input
                            type="range"
                            aria-label="Page"
                            dir={prefs.direction}
                            min={1}
                            max={count}
                            value={current + 1}
                            onChange={(event) => go(Number(event.target.value) - 1)}
                            className="h-11 min-w-0 flex-1 accent-accent"
                        />
                        <span className="whitespace-nowrap tabular-nums">
                            {current + 1} / {count}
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
                {saveFailed && (
                    <p className="rounded-md border border-line bg-raised px-3 py-2 text-danger shadow-pop">
                        Your place could not be saved. Saki tries again when you turn the page.
                    </p>
                )}
            </div>

            <Toaster />
        </div>
    );
}
