package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/library"
	"app/metadata"
	"app/models"
	"app/runs"
	"app/services"
)

var retrying = queue.Options{
	Tries:   3,
	Backoff: []time.Duration{10 * time.Second, time.Minute},
	Timeout: time.Hour,
}

type ScanLibrary struct {
	RunID     int64 `json:"run_id"`
	LibraryID int64 `json:"library_id"`
}

func (ScanLibrary) JobOptions() queue.Options { return retrying }

func (j ScanLibrary) Handle(ctx context.Context) error {
	return runs.Track(ctx, j.RunID, func(ctx context.Context, progress library.Progress) error {
		lib, err := model.Find[models.Library](ctx, j.LibraryID)
		if err != nil {
			return err
		}
		result, err := library.Scan(ctx, &lib, progress)
		if err != nil {
			return err
		}

		return progress(result.Found, result.Found, fmt.Sprintf("%d found, %d new, %d changed, %d missing, %d quarantine conflicts", result.Found, result.Added, result.Changed, result.Missing, result.Conflicts))
	})
}

func (j ScanLibrary) Failed(ctx context.Context, err error) error {
	return runs.Fail(ctx, j.RunID, err)
}

type HashLibrary struct {
	RunID     int64 `json:"run_id"`
	LibraryID int64 `json:"library_id"`
	All       bool  `json:"all,omitempty"`
}

func (HashLibrary) JobOptions() queue.Options { return retrying }

func (j HashLibrary) Handle(ctx context.Context) error {
	return runs.Track(ctx, j.RunID, func(ctx context.Context, progress library.Progress) error {
		lib, err := model.Find[models.Library](ctx, j.LibraryID)
		if err != nil {
			return err
		}
		if j.All {
			_, err = library.HashAll(ctx, &lib, progress)
		} else {
			_, err = library.HashPending(ctx, &lib, progress)
		}

		return err
	})
}

func (j HashLibrary) Failed(ctx context.Context, err error) error {
	return runs.Fail(ctx, j.RunID, err)
}

type MatchLibrary struct {
	RunID     int64 `json:"run_id"`
	LibraryID int64 `json:"library_id"`
	All       bool  `json:"all,omitempty"`
}

func (MatchLibrary) JobOptions() queue.Options { return retrying }

func (j MatchLibrary) Handle(ctx context.Context) error {
	return runs.Track(ctx, j.RunID, func(ctx context.Context, progress library.Progress) error {
		query := model.Query[models.Series]().
			WhereRaw("exists (select 1 from releases where releases.series_id = series.id and releases.library_id = ?)", j.LibraryID).
			OrderBy("id")
		if !j.All {
			query = query.WhereEq("match_state", models.Unmatched)
		}
		series, err := query.Get(ctx)
		if err != nil {
			return err
		}

		return matchAll(ctx, series, progress)
	})
}

func (j MatchLibrary) Failed(ctx context.Context, err error) error {
	return runs.Fail(ctx, j.RunID, err)
}

type MatchSeries struct {
	RunID    int64 `json:"run_id"`
	SeriesID int64 `json:"series_id"`
}

func (MatchSeries) JobOptions() queue.Options { return retrying }

func (j MatchSeries) Handle(ctx context.Context) error {
	return runs.Track(ctx, j.RunID, func(ctx context.Context, progress library.Progress) error {
		series, err := model.Find[models.Series](ctx, j.SeriesID)
		if err != nil {
			return err
		}

		return matchAll(ctx, []models.Series{series}, progress)
	})
}

func (j MatchSeries) Failed(ctx context.Context, err error) error {
	return runs.Fail(ctx, j.RunID, err)
}

type AcceptCandidate struct {
	RunID       int64 `json:"run_id"`
	CandidateID int64 `json:"candidate_id"`
}

func (AcceptCandidate) JobOptions() queue.Options { return retrying }

func (j AcceptCandidate) Handle(ctx context.Context) error {
	return runs.Track(ctx, j.RunID, func(ctx context.Context, progress library.Progress) error {
		candidate, err := model.Find[models.MetadataCandidate](ctx, j.CandidateID)
		if err != nil {
			return err
		}
		if candidate.Status == models.CandidateAccepted {
			return nil
		}
		provider, err := services.From(ctx).Metadata.Get(candidate.Provider)
		if err != nil {
			return queue.Fail(err)
		}
		if err := metadata.Accept(ctx, provider, &candidate, services.From(ctx).Metadata); err != nil {
			return err
		}

		return progress(1, 1, "Linked to "+candidate.Title)
	})
}

func (j AcceptCandidate) Failed(ctx context.Context, err error) error {
	return runs.Fail(ctx, j.RunID, err)
}

type ApplyOrganize struct {
	RunID   int64 `json:"run_id"`
	BatchID int64 `json:"batch_id"`
}

func (ApplyOrganize) JobOptions() queue.Options { return retrying }

func (j ApplyOrganize) Handle(ctx context.Context) error {
	return runs.Track(ctx, j.RunID, func(ctx context.Context, progress library.Progress) error {
		batch, err := model.Find[models.OrganizeBatch](ctx, j.BatchID)
		if err != nil {
			return err
		}

		return library.Apply(ctx, &batch, progress)
	})
}

func (j ApplyOrganize) Failed(ctx context.Context, err error) error {
	return runs.Fail(ctx, j.RunID, err)
}

type RevertOrganize struct {
	RunID   int64 `json:"run_id"`
	BatchID int64 `json:"batch_id"`
}

func (RevertOrganize) JobOptions() queue.Options { return retrying }

func (j RevertOrganize) Handle(ctx context.Context) error {
	return runs.Track(ctx, j.RunID, func(ctx context.Context, progress library.Progress) error {
		batch, err := model.Find[models.OrganizeBatch](ctx, j.BatchID)
		if err != nil {
			return err
		}

		return library.Revert(ctx, &batch, progress)
	})
}

func (j RevertOrganize) Failed(ctx context.Context, err error) error {
	return runs.Fail(ctx, j.RunID, err)
}

// One provider outage should not lose the series that did match, so per-series
// errors are logged and only a run where every lookup failed is retried...
func matchAll(ctx context.Context, series []models.Series, progress library.Progress) error {
	registry := services.From(ctx).Metadata
	var providers []metadata.Provider
	for _, provider := range registry.All() {
		_, enabled, err := metadata.Enabled(ctx, provider)
		if err != nil {
			return err
		}
		if enabled {
			providers = append(providers, provider)
		}
	}
	failed := 0
	var lastErr error

	for i := range series {
		if err := progress(i, len(series), series[i].Title); err != nil { // #nosec G602 -- i is from range over series
			return err
		}
		for _, provider := range providers {
			if _, err := metadata.FindCandidates(ctx, provider, &series[i], registry); err != nil { // #nosec G602 -- i is from range over series
				failed++
				lastErr = err
				slog.WarnContext(ctx, "Metadata lookup failed.", "series", series[i].ID, "provider", provider.Name(), "error", err) // #nosec G602 -- i is from range over series
			}
		}
		if i < len(series)-1 {
			if err := politePause(ctx); err != nil {
				return err
			}
		}
	}

	if len(series) > 0 && len(providers) > 0 && failed >= len(series)*len(providers) {
		return fmt.Errorf("every metadata lookup failed: %w", lastErr)
	}

	return progress(len(series), len(series), fmt.Sprintf("%d series checked, %d lookups failed", len(series), failed))
}

func politePause(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(250 * time.Millisecond):
		return nil
	}
}
