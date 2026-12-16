package organizereversions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/runs"
)

func Store(r *web.Request) *web.Response {
	batch, err := model.FromRoute[models.OrganizeBatch](r, "batch")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.RevertBatch(&batch)); err != nil {
		return web.Fail(err)
	}

	if _, err := jobs.Launch(r, "organize-revert", "Revert organize", batch.ID, func(runID int64) any {
		return jobs.RevertOrganize{RunID: runID, BatchID: batch.ID}
	}); errors.Is(err, runs.ErrAlreadyRunning) {
		return web.Invalid("batch", "This batch is already being reverted.")
	} else if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Reverting moves in reverse order.")

	return web.Back()
}
