package bookmarks

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/profile"
)

type NewBookmark struct {
	Page int     `json:"page"`
	Note *string `json:"note"`
}

func (f *NewBookmark) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(0)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	release, err := model.FromRoute[models.Release](r, "release")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewBookmark]()
	if err != nil {
		return web.Fail(err)
	}

	if _, _, err := model.UpdateOrCreate[models.Bookmark](r,
		db.Values{"profile_id": p.ID, "release_id": release.ID, "page": form.Page},
		db.Values{"note": form.Note},
	); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Bookmark saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	bookmark, err := model.FromRoute[models.Bookmark](r, "bookmark")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageBookmark(p, &bookmark)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &bookmark); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
