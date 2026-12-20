package seriessplits

import (
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/library"
)

type Split struct {
	Title   string  `json:"title"`
	WorkIDs []int64 `json:"work_ids"`
}

func (f *Split) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.WorkIDs, rule.Required, rule.Max(5000), rule.Each(rule.Min(1), rule.Distinct)),
	)
}

func Store(r *web.Request) *web.Response {
	source, err := r.PathInt("series")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Split]()
	if err != nil {
		return web.Fail(err)
	}
	if library.SeriesKey(form.Title) == "" {
		return web.Invalid("title", "Include a letter or number in the title.")
	}
	id, err := catalog.SplitSeries(r, source, strings.TrimSpace(form.Title), form.WorkIDs)
	if errors.Is(err, catalog.ErrSelection) {
		return web.Invalid("work_ids", "Choose works from this series and leave at least one behind.")
	}
	if db.IsUniqueViolation(err) {
		return web.Invalid("title", "A series already uses that title. Choose another.")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Selected works moved to a new series.")
	return web.RedirectRoute("series.show", "series", id)
}
