package preferences

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/library"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	release, err := model.FromRoute[models.Release](r, "release")
	if err != nil {
		return web.Fail(err)
	}
	if release.Status == models.Quarantined {
		return web.Invalid("release", "Restore this release before preferring it.")
	}
	if err := library.SetPreferred(r, &release); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
