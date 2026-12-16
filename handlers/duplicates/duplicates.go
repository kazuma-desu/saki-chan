package duplicates

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/library"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	groups, err := library.Duplicates(r)
	if err != nil {
		return web.Fail(err)
	}
	quarantined, err := model.Query[models.Release]().
		WhereEq("status", models.Quarantined).
		With("series", "library").
		Latest("quarantined_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Duplicates/Index", inertia.Props{"groups": groups, "quarantined": quarantined})
}
