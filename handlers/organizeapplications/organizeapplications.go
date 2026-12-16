package organizeapplications

import (
	"errors"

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
	if batch.Status != models.BatchPlanned && batch.Status != models.BatchFailed {
		return web.Invalid("batch", "Only planned batches can be applied.")
	}

	if _, err := jobs.Launch(r, "organize-apply", "Organize files", batch.ID, func(runID int64) any {
		return jobs.ApplyOrganize{RunID: runID, BatchID: batch.ID}
	}); errors.Is(err, runs.ErrAlreadyRunning) {
		return web.Invalid("batch", "This batch is already being applied.")
	} else if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Organizing files. Every move is journaled and can be reverted.")

	return web.Back()
}
