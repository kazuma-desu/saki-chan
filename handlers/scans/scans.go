package scans

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/runs"
	"app/workflows"
)

func Store(r *web.Request) *web.Response {
	lib, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}

	_, err = workflows.StartScan(r, &lib)
	switch {
	case errors.Is(err, runs.ErrAlreadyRunning):
		inertia.Flash(r, "toast", "A scan of "+lib.Name+" is already running.")
	case err != nil:
		return web.Fail(err)
	default:
		inertia.Flash(r, "toast", "Scanning "+lib.Name+".")
	}

	return web.Back()
}
