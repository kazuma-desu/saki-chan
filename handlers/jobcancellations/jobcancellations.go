package jobcancellations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/runs"
)

func Store(r *web.Request) *web.Response {
	run, err := model.FromRoute[models.JobRun](r, "run")
	if err != nil {
		return web.Fail(err)
	}
	if err := runs.Cancel(r, &run); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Cancellation requested. The job stops at its next checkpoint.")

	return web.Back()
}
