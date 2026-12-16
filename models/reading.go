package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Profile struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ReadingProgress struct {
	ID        int64     `json:"id"`
	ProfileID int64     `json:"profile_id"`
	SeriesID  int64     `json:"series_id"`
	ReleaseID int64     `json:"release_id"`
	Page      int       `json:"page"`
	PageCount int       `json:"page_count"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Series  *Series  `json:"series,omitzero" model:"belongs_to"`
	Release *Release `json:"release,omitzero" model:"belongs_to"`
}

func (ReadingProgress) TableName() string { return "reading_progress" }

type Bookmark struct {
	ID        int64     `json:"id"`
	ProfileID int64     `json:"profile_id"`
	ReleaseID int64     `json:"release_id"`
	Page      int       `json:"page"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Release *Release `json:"release,omitzero" model:"belongs_to"`
}

type Favorite struct {
	ID        int64     `json:"id"`
	ProfileID int64     `json:"profile_id"`
	SeriesID  int64     `json:"series_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Series *Series `json:"series,omitzero" model:"belongs_to"`
}

type Collection struct {
	ID        int64     `json:"id"`
	ProfileID int64     `json:"profile_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Series []Series `json:"series,omitzero" model:"belongs_to_many"`
}

// Profiles are personas rather than accounts, so a record owned by another
// profile is hidden as not found instead of being reported as forbidden...
func ManageCollection(profile *Profile, collection *Collection) auth.Ability[User] {
	return func(context.Context, *User) error {
		if collection.ProfileID != profile.ID {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}

func ManageBookmark(profile *Profile, bookmark *Bookmark) auth.Ability[User] {
	return func(context.Context, *User) error {
		if bookmark.ProfileID != profile.ID {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}
