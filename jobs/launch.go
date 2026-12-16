package jobs

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/models"
	"app/runs"
)

func Launch(ctx context.Context, kind, label string, subjectID int64, job func(runID int64) any) (models.JobRun, error) {
	var run models.JobRun
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if run, err = runs.Create(ctx, kind, label, subjectID); err != nil {
			return err
		}
		_, err = queue.Dispatch(ctx, job(run.ID))
		return err
	})

	return run, err
}
