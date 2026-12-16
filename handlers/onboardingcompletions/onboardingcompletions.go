package onboardingcompletions

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/runs"
	"app/workflows"
)

func Store(r *web.Request) *web.Response {
	settings, err := models.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &settings, db.Values{"onboarded_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	libraries, err := model.Query[models.Library]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range libraries {
		if _, err := workflows.StartScan(r, &libraries[i]); err != nil && !errors.Is(err, runs.ErrAlreadyRunning) {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Welcome! Your libraries are being scanned.")

	return web.RedirectRoute("dashboard")
}
