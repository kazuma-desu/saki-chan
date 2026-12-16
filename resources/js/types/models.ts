export interface User {
    id: number;
    name: string;
    email: string;
}

export interface Profile {
    id: number;
    name: string;
    color: string;
}

export interface Library {
    id: number;
    name: string;
    path: string;
    scan_enabled: boolean;
    scan_interval: number;
    last_scanned_at: string | null;
    releases_count?: number;
}

export type MatchState = 'unmatched' | 'review' | 'matched' | 'no_match';

export interface Series {
    id: number;
    key: string;
    title: string;
    sort_title: string;
    description: string | null;
    year: number | null;
    status: string | null;
    language: string | null;
    match_state: MatchState;
    provider: string | null;
    provider_id: string | null;
    provider_url: string | null;
    created_at: string;
    updated_at: string;
    releases_count?: number;
}

export interface Work {
    id: number;
    series_id: number;
    key: string;
    kind: 'volume' | 'chapter' | 'oneshot';
    number: number | null;
    title: string;
    releases?: Release[];
}

export type ReleaseStatus = 'pending' | 'ready' | 'error' | 'missing' | 'quarantined';

export interface Release {
    id: number;
    library_id: number;
    series_id: number;
    work_id: number;
    path: string;
    kind: string;
    status: ReleaseStatus;
    error: string | null;
    size: number;
    modified_at: string | null;
    content_hash: string | null;
    pages_hash: string | null;
    page_count: number;
    language: string | null;
    preferred: boolean;
    quarantined_at: string | null;
    library?: Library | null;
    series?: Series | null;
    work?: Work | null;
}

export interface Tag {
    id: number;
    name: string;
}

export interface MetadataCandidate {
    enrichment_only?: boolean;
    id: number;
    series_id: number;
    provider: string;
    external_id: string;
    title: string;
    year: number | null;
    confidence: number;
    status: 'pending' | 'accepted' | 'rejected';
    payload: {
        alt_titles: string[] | null;
        description: string;
        type: string;
        url: string;
        cover_url: string;
    };
}

export interface ReadingProgress {
    id: number;
    profile_id: number;
    series_id: number;
    release_id: number;
    page: number;
    page_count: number;
    completed: boolean;
    updated_at: string;
    series?: Series | null;
    release?: Release | null;
}

export interface Bookmark {
    id: number;
    profile_id: number;
    release_id: number;
    page: number;
    note: string | null;
    created_at: string;
    release?: Release | null;
}

export interface Favorite {
    id: number;
    series_id: number;
    series?: Series | null;
}

export interface Collection {
    id: number;
    name: string;
    series?: Series[];
}

export type RunStatus = 'queued' | 'running' | 'succeeded' | 'failed' | 'cancelled';

export interface JobRun {
    id: number;
    kind: string;
    label: string;
    status: RunStatus;
    subject_id: number | null;
    progress: number;
    total: number;
    message: string | null;
    error: string | null;
    attempts: number;
    cancel_requested_at: string | null;
    started_at: string | null;
    finished_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface JobAttempt {
    id: number;
    job_run_id: number;
    number: number;
    status: string;
    error: string | null;
    started_at: string;
    finished_at: string | null;
}

export interface OrganizeBatch {
    id: number;
    library_id: number;
    template: string;
    status: 'planned' | 'applying' | 'applied' | 'reverted' | 'failed';
    applied_at: string | null;
    reverted_at: string | null;
    created_at: string;
    updated_at: string;
    library?: Library | null;
}

export interface OrganizeMove {
    id: number;
    from_path: string;
    to_path: string;
    status: string;
    error: string | null;
}

export interface AppSettings {
    nsfw_enabled: boolean;
    naming_template: string;
    default_scan_interval: number;
    auto_link: boolean;
    auto_link_threshold: number;
}

export interface ProviderSummary {
    nsfw: boolean;
    enrichment_only: boolean;
    configurable_role: boolean;
    mode: 'enrichment' | 'matching' | null;
    name: string;
    label: string;
    needs_key: boolean;
    enabled: boolean;
    has_key: boolean;
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    links: { url: string | null; label: string; page?: number | null; active: boolean }[];
    next_page_url: string | null;
    prev_page_url: string | null;
    total: number;
    per_page: number;
    from: number | null;
    to: number | null;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: unknown;
            user: User | null;
            profile: Profile | null;
            profiles?: Profile[];
            reviewCount?: number;
        };
    }
}
