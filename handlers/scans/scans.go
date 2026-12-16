package scans

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/runs"
	"app/workflows"
)

type Options struct {
	Mode     string `json:"mode"`
	Rehash   bool   `json:"rehash"`
	Metadata bool   `json:"metadata"`
}

func (f *Options) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Mode, rule.In("", "incremental", "full")))
}

func Store(r *web.Request) *web.Response {
	lib, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Options]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Mode == "full" && !form.Rehash && !form.Metadata {
		return web.Invalid("actions", "Select rehashing or metadata lookup.")
	}

	if form.Mode == "full" {
		_, err = workflows.StartFullScan(r, &lib, form.Rehash, form.Metadata)
	} else {
		_, err = workflows.StartScan(r, &lib)
	}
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
