package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type RunStatus string

const (
	RunQueued    RunStatus = "queued"
	RunRunning   RunStatus = "running"
	RunSucceeded RunStatus = "succeeded"
	RunFailed    RunStatus = "failed"
	RunCancelled RunStatus = "cancelled"
)

type JobRun struct {
	ID                int64      `json:"id"`
	Kind              string     `json:"kind"`
	Label             string     `json:"label"`
	Status            RunStatus  `json:"status" db:",default"`
	SubjectID         *int64     `json:"subject_id"`
	Progress          int        `json:"progress" db:",default"`
	Total             int        `json:"total" db:",default"`
	Message           *string    `json:"message"`
	Error             *string    `json:"error"`
	Attempts          int        `json:"attempts" db:",default"`
	CancelRequestedAt *time.Time `json:"cancel_requested_at"`
	StartedAt         *time.Time `json:"started_at"`
	FinishedAt        *time.Time `json:"finished_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	JobAttempts []JobAttempt `json:"job_attempts,omitzero" model:"has_many"`
}

func (r JobRun) Finished() bool {
	return r.Status == RunSucceeded || r.Status == RunFailed || r.Status == RunCancelled
}

type JobAttempt struct {
	ID         int64      `json:"id"`
	JobRunID   int64      `json:"job_run_id"`
	Number     int        `json:"number"`
	Status     string     `json:"status" db:",default"`
	Error      *string    `json:"error"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

type BatchStatus string

const (
	BatchPlanned  BatchStatus = "planned"
	BatchApplying BatchStatus = "applying"
	BatchApplied  BatchStatus = "applied"
	BatchReverted BatchStatus = "reverted"
	BatchFailed   BatchStatus = "failed"
)

type OrganizeBatch struct {
	ID         int64       `json:"id"`
	LibraryID  int64       `json:"library_id"`
	Template   string      `json:"template"`
	Status     BatchStatus `json:"status" db:",default"`
	AppliedAt  *time.Time  `json:"applied_at"`
	RevertedAt *time.Time  `json:"reverted_at"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`

	Library       *Library       `json:"library,omitzero" model:"belongs_to"`
	OrganizeMoves []OrganizeMove `json:"organize_moves,omitzero" model:"has_many"`
}

type OrganizeMove struct {
	ID              int64     `json:"id"`
	OrganizeBatchID int64     `json:"organize_batch_id"`
	ReleaseID       *int64    `json:"release_id"`
	FromPath        string    `json:"from_path"`
	ToPath          string    `json:"to_path"`
	Status          string    `json:"status" db:",default"`
	Error           *string   `json:"error"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func PurgeRelease(release *Release) auth.Ability[User] {
	return func(context.Context, *User) error {
		if release.Status != Quarantined {
			return auth.Deny("Only quarantined releases can be purged.")
		}
		return nil
	}
}

func RevertBatch(batch *OrganizeBatch) auth.Ability[User] {
	return func(context.Context, *User) error {
		if batch.Status != BatchApplied && batch.Status != BatchFailed {
			return auth.Deny("Only applied batches can be reverted.")
		}
		return nil
	}
}
