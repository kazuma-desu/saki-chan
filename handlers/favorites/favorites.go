package favorites

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/profile"
)

func Store(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	series, err := model.FromRoute[models.Series](r, "series")
	if err != nil {
		return web.Fail(err)
	}
	if _, _, err := model.FirstOrCreate[models.Favorite](r, db.Values{"profile_id": p.ID, "series_id": series.ID}, nil); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	series, err := model.FromRoute[models.Series](r, "series")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.Favorite]().WhereEq("profile_id", p.ID).WhereEq("series_id", series.ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
