package progress

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/profile"
)

type Position struct {
	Page      int    `json:"page"`
	ProfileID *int64 `json:"profile_id"`
	// ReadAt is set when an offline reader replays a queued position, so it cannot overwrite newer reading done elsewhere.
	ReadAt *time.Time `json:"read_at"`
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

	if form.ProfileID != nil && *form.ProfileID != p.ID {
		return web.Abort(http.StatusConflict)
	}
	if form.ReadAt != nil {
		existing, err := model.Query[models.ReadingProgress]().WhereEq("profile_id", p.ID).WhereEq("release_id", release.ID).First(r)
		if _, missing := errors.AsType[*db.NotFoundError](err); err != nil && !missing {
			return web.Fail(err)
		}
		if err == nil && existing.UpdatedAt.After(*form.ReadAt) {
			return web.NoContent()
		}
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
