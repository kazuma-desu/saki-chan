package models

import (
	"path/filepath"
	"time"

	"go.laravel.com/db"
)

type Library struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Path          string     `json:"path"`
	ScanEnabled   bool       `json:"scan_enabled" db:",default"`
	ScanInterval  int        `json:"scan_interval" db:",default"`
	LastScannedAt *time.Time `json:"last_scanned_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Releases      []Release `json:"releases,omitzero" model:"has_many"`
	ReleasesCount *int      `json:"releases_count,omitzero" model:"count"`
}

func (Library) TableName() string { return "libraries" }

func (l Library) QuarantineDir() string { return filepath.Join(l.Path, ".saki-quarantine") }

type MatchState string

const (
	Unmatched MatchState = "unmatched"
	InReview  MatchState = "review"
	Matched   MatchState = "matched"
	NoMatch   MatchState = "no_match"
)

type Series struct {
	ID          int64      `json:"id"`
	Key         string     `json:"key"`
	Title       string     `json:"title"`
	SortTitle   string     `json:"sort_title"`
	Description *string    `json:"description"`
	Year        *int       `json:"year"`
	Status      *string    `json:"status"`
	Language    *string    `json:"language"`
	MatchState  MatchState `json:"match_state" db:",default"`
	Provider    *string    `json:"provider"`
	ProviderID  *string    `json:"provider_id"`
	ProviderURL *string    `json:"provider_url"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Works    []Work    `json:"works,omitzero" model:"has_many"`
	Releases []Release `json:"releases,omitzero" model:"has_many"`
	Tags     []Tag     `json:"tags,omitzero" model:"belongs_to_many"`
	Creators []Creator `json:"creators,omitzero" model:"belongs_to_many"`
	Circles  []Circle  `json:"circles,omitzero" model:"belongs_to_many"`

	ReleasesCount *int `json:"releases_count,omitzero" model:"count"`
}

func (Series) TableName() string { return "series" }

type WorkKind string

const (
	Volume  WorkKind = "volume"
	Chapter WorkKind = "chapter"
	OneShot WorkKind = "oneshot"
)

type Work struct {
	ID        int64     `json:"id"`
	SeriesID  int64     `json:"series_id"`
	Key       string    `json:"key"`
	Kind      WorkKind  `json:"kind"`
	Number    *float64  `json:"number"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Releases []Release `json:"releases,omitzero" model:"has_many"`
}

type ReleaseStatus string

const (
	Pending     ReleaseStatus = "pending"
	Ready       ReleaseStatus = "ready"
	Broken      ReleaseStatus = "error"
	Missing     ReleaseStatus = "missing"
	Quarantined ReleaseStatus = "quarantined"
)

type Release struct {
	ID              int64         `json:"id"`
	LibraryID       int64         `json:"library_id"`
	SeriesID        int64         `json:"series_id"`
	WorkID          int64         `json:"work_id"`
	Path            string        `json:"path"`
	Kind            string        `json:"kind"`
	Status          ReleaseStatus `json:"status" db:",default"`
	Error           *string       `json:"error"`
	Size            int64         `json:"size" db:",default"`
	ModifiedAt      *time.Time    `json:"modified_at"`
	ScanFingerprint *string       `json:"-"`
	ContentHash     *string       `json:"content_hash"`
	PagesHash       *string       `json:"pages_hash"`
	PageCount       int           `json:"page_count" db:",default"`
	Language        *string       `json:"language"`
	Preferred       bool          `json:"preferred" db:",default"`
	QuarantinePath  *string       `json:"-"`
	QuarantinedAt   *time.Time    `json:"quarantined_at"`
	HashedAt        *time.Time    `json:"hashed_at"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`

	Library *Library `json:"library,omitzero" model:"belongs_to"`
	Series  *Series  `json:"series,omitzero" model:"belongs_to"`
	Work    *Work    `json:"work,omitzero" model:"belongs_to"`
}

func (r Release) Name() string { return filepath.Base(r.Path) }

func (r Release) Readable() bool { return r.Status == Ready }

type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Creator struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Circle struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CandidateStatus string

const (
	CandidatePending  CandidateStatus = "pending"
	CandidateAccepted CandidateStatus = "accepted"
	CandidateRejected CandidateStatus = "rejected"
)

type CandidatePayload struct {
	AltTitles   []string `json:"alt_titles"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	URL         string   `json:"url"`
	CoverURL    string   `json:"cover_url"`
}

type MetadataCandidate struct {
	ID         int64                     `json:"id"`
	SeriesID   int64                     `json:"series_id"`
	Provider   string                    `json:"provider"`
	ExternalID string                    `json:"external_id"`
	Title      string                    `json:"title"`
	Year       *int                      `json:"year"`
	Confidence float64                   `json:"confidence"`
	Status     CandidateStatus           `json:"status" db:",default"`
	Payload    db.JSON[CandidatePayload] `json:"payload"`
	CreatedAt  time.Time                 `json:"created_at"`
	UpdatedAt  time.Time                 `json:"updated_at"`

	Series *Series `json:"series,omitzero" model:"belongs_to"`
}
