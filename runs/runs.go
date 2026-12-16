package runs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/library"
	"app/models"
)

var ErrCancelled = errors.New("job run cancelled")

var ErrAlreadyRunning = errors.New("a job of this kind is already running for this subject")

func Create(ctx context.Context, kind, label string, subjectID int64) (models.JobRun, error) {
	busy, err := model.Query[models.JobRun]().
		WhereEq("kind", kind).
		WhereEq("subject_id", subjectID).
		WhereIn("status", []models.RunStatus{models.RunQueued, models.RunRunning}).
		Exists(ctx)
	if err != nil {
		return models.JobRun{}, err
	}
	if busy {
		return models.JobRun{}, ErrAlreadyRunning
	}

	run := models.JobRun{Kind: kind, Label: label, SubjectID: &subjectID}

	return run, model.Create(ctx, &run)
}

// Track is the one place job bookkeeping happens: a finished run is skipped so
// redelivered jobs are idempotent, each delivery records an attempt, and
// cancellation is cooperative through the progress callback...
func Track(ctx context.Context, runID int64, work func(ctx context.Context, progress library.Progress) error) error {
	run, err := model.Find[models.JobRun](ctx, runID)
	if err != nil {
		return err
	}
	if run.Finished() {
		return nil
	}
	if run.CancelRequestedAt != nil {
		return finish(ctx, &run, nil, ErrCancelled)
	}

	attempt := models.JobAttempt{JobRunID: run.ID, Number: run.Attempts + 1, StartedAt: date.Now(ctx)}
	if err := model.Create(ctx, &attempt); err != nil {
		return err
	}
	values := db.Values{"status": models.RunRunning, "attempts": attempt.Number, "error": nil}
	if run.StartedAt == nil {
		values["started_at"] = date.Now(ctx)
	}
	if err := model.Update(ctx, &run, values); err != nil {
		return err
	}
	notify(ctx, run)

	return finish(ctx, &run, &attempt, work(ctx, reporter(ctx, &run)))
}

func Fail(ctx context.Context, runID int64, cause error) error {
	run, err := model.Find[models.JobRun](ctx, runID)
	if err != nil || run.Finished() {
		return err
	}
	if err := model.Update(ctx, &run, db.Values{"status": models.RunFailed, "error": cause.Error(), "finished_at": date.Now(ctx)}); err != nil {
		return err
	}
	notify(ctx, run)

	return nil
}

func Cancel(ctx context.Context, run *models.JobRun) error {
	if run.Finished() {
		return nil
	}

	values := db.Values{"cancel_requested_at": date.Now(ctx)}
	if run.Status == models.RunQueued {
		values["status"] = models.RunCancelled
		values["finished_at"] = date.Now(ctx)
	}
	if err := model.Update(ctx, run, values); err != nil {
		return err
	}
	notify(ctx, *run)

	return nil
}

func Cancelled(ctx context.Context, runID int64) (bool, error) {
	run, err := model.Find[models.JobRun](ctx, runID)

	return run.Status == models.RunCancelled, err
}

func finish(ctx context.Context, run *models.JobRun, attempt *models.JobAttempt, workErr error) error {
	now := date.Now(ctx)
	runValues := db.Values{}
	attemptStatus := "succeeded"

	switch {
	case workErr == nil:
		runValues = db.Values{"status": models.RunSucceeded, "finished_at": now}
	case errors.Is(workErr, ErrCancelled):
		attemptStatus = "cancelled"
		runValues = db.Values{"status": models.RunCancelled, "finished_at": now, "message": "Cancelled"}
	default:
		attemptStatus = "failed"
		runValues = db.Values{"status": models.RunQueued, "error": workErr.Error()}
	}

	if attempt != nil {
		values := db.Values{"status": attemptStatus, "finished_at": now}
		if attemptStatus == "failed" {
			values["error"] = workErr.Error()
		}
		if err := model.Update(ctx, attempt, values); err != nil {
			return err
		}
	}
	if err := model.Update(ctx, run, runValues); err != nil {
		return err
	}
	notify(ctx, *run)

	if errors.Is(workErr, ErrCancelled) {
		return nil
	}

	return workErr
}

func reporter(ctx context.Context, run *models.JobRun) library.Progress {
	var last time.Time

	return func(done, total int, message string) error {
		if done != total && time.Since(last) < 400*time.Millisecond {
			return nil
		}
		last = time.Now()

		requested, err := db.Table("job_runs").WhereEq("id", run.ID).Value[*time.Time](ctx, "cancel_requested_at")
		if err != nil {
			return err
		}
		if requested != nil {
			return ErrCancelled
		}

		if err := model.Update(ctx, run, db.Values{"progress": done, "total": total, "message": message}); err != nil {
			return err
		}
		notify(ctx, *run)

		return nil
	}
}

func notify(ctx context.Context, run models.JobRun) {
	if err := event.Dispatch(ctx, events.JobRunUpdated{Run: run}); err != nil {
		slog.WarnContext(ctx, "Live job update could not be broadcast.", "run", run.ID, "error", err)
	}
}
