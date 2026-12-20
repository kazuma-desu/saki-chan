package seriesmerges

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
)

type Merge struct {
	TargetID int64 `json:"target_id"`
}

func (f *Merge) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TargetID, rule.Required, rule.Min(1)))
}

func Store(r *web.Request) *web.Response {
	source, err := r.PathInt("series")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Merge]()
	if err != nil {
		return web.Fail(err)
	}
	err = catalog.MergeSeries(r, source, form.TargetID)
	if errors.Is(err, catalog.ErrSelection) || errors.Is(err, catalog.ErrMergeConflict) {
		return web.Invalid("target_id", err.Error())
	}
	if db.IsUniqueViolation(err) {
		return web.Invalid("target_id", catalog.ErrMergeConflict.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Series merged.")
	return web.RedirectRoute("series.show", "series", form.TargetID)
}
