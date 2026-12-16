package covers

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("series")
	if err != nil {
		return web.Fail(err)
	}

	release, err := model.Query[models.Release]().
		WhereEq("series_id", id).
		WhereEq("status", models.Ready).
		OrderByDesc("preferred").
		OrderBy("path").
		First(r)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return pages.Serve(r, &release, 0)
}
