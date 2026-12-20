package metadatalocks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/metadata"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	series, err := model.FromRoute[models.Series](r, "series")
	if err != nil {
		return web.Fail(err)
	}
	fields, err := r.Bind[metadata.Locks]()
	if err != nil {
		return web.Fail(err)
	}
	if err := metadata.SaveLocks(r, series.ID, fields); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Metadata locks saved.")
	return web.Back()
}
