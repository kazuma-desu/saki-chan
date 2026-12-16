package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/profile"
)

func Show(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}

	reading, err := model.Query[models.ReadingProgress]().
		WhereEq("profile_id", p.ID).
		WhereEq("completed", false).
		With("series", "release.work").
		Latest("updated_at").
		Limit(12).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := model.Query[models.Series]().
		WithCount("releases").
		Latest("created_at").
		OrderByDesc("id").
		Limit(12).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	favorites, err := model.Query[models.Favorite]().
		WhereEq("profile_id", p.ID).
		With("series").
		Latest("created_at").
		Limit(12).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	bookmarks, err := model.Query[models.Bookmark]().
		WhereEq("profile_id", p.ID).
		With("release.series").
		Latest("created_at").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"reading":   reading,
		"recent":    recent,
		"favorites": favorites,
		"bookmarks": bookmarks,
	})
}
