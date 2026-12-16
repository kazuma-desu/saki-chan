package workflows

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/jobs"
	"app/models"
	"app/runs"
)

var All = []any{
	ScanPipeline{},
}

type ScanPipeline struct {
	LibraryID  int64 `json:"library_id"`
	ScanRunID  int64 `json:"scan_run_id"`
	HashRunID  int64 `json:"hash_run_id"`
	MatchRunID int64 `json:"match_run_id"`
	RehashAll  bool  `json:"rehash_all,omitempty"`
	MatchAll   bool  `json:"match_all,omitempty"`
}

func (p ScanPipeline) Handle(run *workflow.Run) error {
	steps := []struct {
		name  string
		runID int64
		work  func(context.Context) error
	}{
		{"scan", p.ScanRunID, jobs.ScanLibrary{RunID: p.ScanRunID, LibraryID: p.LibraryID}.Handle},
		{"hash", p.HashRunID, jobs.HashLibrary{RunID: p.HashRunID, LibraryID: p.LibraryID, All: p.RehashAll}.Handle},
		{"match", p.MatchRunID, jobs.MatchLibrary{RunID: p.MatchRunID, LibraryID: p.LibraryID, All: p.MatchAll}.Handle},
	}

	for i, step := range steps {
		rest := make([]int64, 0, len(steps))
		for _, s := range steps[i+1:] {
			rest = append(rest, s.runID)
		}

		if err := run.Do(step.name, step.work); err != nil {
			failErr := run.Do(step.name+": abandon", func(ctx context.Context) error {
				return errors.Join(runs.Fail(ctx, step.runID, err), cancelRuns(ctx, rest))
			})
			return errors.Join(err, failErr)
		}

		cancelled, err := run.Step(step.name+": cancelled", func(ctx context.Context) (bool, error) {
			return runs.Cancelled(ctx, step.runID)
		})
		if err != nil {
			return err
		}
		if cancelled {
			return run.Do(step.name+": cancel rest", func(ctx context.Context) error { return cancelRuns(ctx, rest) })
		}
	}

	return nil
}

func StartScan(ctx context.Context, lib *models.Library) (ScanPipeline, error) {
	return startScan(ctx, lib, false, false)
}

func StartFullScan(ctx context.Context, lib *models.Library, rehash, match bool) (ScanPipeline, error) {
	return startScan(ctx, lib, rehash, match)
}

func startScan(ctx context.Context, lib *models.Library, rehash, match bool) (ScanPipeline, error) {
	var pipeline ScanPipeline
	err := db.Transaction(ctx, func(ctx context.Context) error {
		scan, err := runs.Create(ctx, "scan", "Scan "+lib.Name, lib.ID)
		if err != nil {
			return err
		}
		hash, err := runs.Create(ctx, "hash", "Hash "+lib.Name, lib.ID)
		if err != nil {
			return err
		}
		matchRun, err := runs.Create(ctx, "match", "Match metadata for "+lib.Name, lib.ID)
		if err != nil {
			return err
		}

		pipeline = ScanPipeline{LibraryID: lib.ID, ScanRunID: scan.ID, HashRunID: hash.ID, MatchRunID: matchRun.ID, RehashAll: rehash, MatchAll: match}
		if _, err := workflow.Start(ctx, pipeline); err != nil {
			return fmt.Errorf("start scan pipeline: %w", err)
		}
		return nil
	})

	return pipeline, err
}

func ScanDueLibraries(ctx context.Context) error {
	libraries, err := model.Query[models.Library]().WhereEq("scan_enabled", true).Get(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	var errs []error
	for i := range libraries {
		lib := &libraries[i]
		if lib.ScanInterval <= 0 || (lib.LastScannedAt != nil && now.Sub(*lib.LastScannedAt).Minutes() < float64(lib.ScanInterval)) {
			continue
		}
		if _, err := StartScan(ctx, lib); err != nil && !errors.Is(err, runs.ErrAlreadyRunning) {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func cancelRuns(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		run, err := model.Find[models.JobRun](ctx, id)
		if err != nil {
			return err
		}
		if err := runs.Cancel(ctx, &run); err != nil {
			return err
		}
	}

	return nil
}
