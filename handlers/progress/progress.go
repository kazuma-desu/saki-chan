package progress

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/profile"
)

type Position struct {
	Page int `json:"page"`
}

func (f *Position) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Page, rule.Min(0)))
}

func Update(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	release, err := model.FromRoute[models.Release](r, "release")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Position]()
	if err != nil {
		return web.Fail(err)
	}

	page := min(form.Page, max(release.PageCount-1, 0))
	_, _, err = model.UpdateOrCreate[models.ReadingProgress](r,
		db.Values{"profile_id": p.ID, "release_id": release.ID},
		db.Values{
			"series_id":  release.SeriesID,
			"page":       page,
			"page_count": release.PageCount,
			"completed":  release.PageCount > 0 && page >= release.PageCount-1,
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
