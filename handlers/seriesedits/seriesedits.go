package seriesedits

import (
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
)

type Changes struct {
	SeriesIDs []int64 `json:"series_ids"`
	Status    string  `json:"status"`
	Language  string  `json:"language"`
	Year      *int    `json:"year"`
	Tags      string  `json:"tags"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SeriesIDs, rule.Required, rule.Max(100), rule.Each(rule.Min(1), rule.Distinct)),
		rule.Field(&f.Status, rule.Max(255)),
		rule.Field(&f.Language, rule.Max(255)),
		rule.Field(&f.Year, rule.Between(1900, 2100)),
		rule.Field(&f.Tags, rule.Max(2000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{}
	if status := strings.TrimSpace(form.Status); status != "" {
		values["status"] = status
	}
	if language := strings.TrimSpace(form.Language); language != "" {
		values["language"] = language
	}
	if form.Year != nil {
		values["year"] = *form.Year
	}
	var tags []string
	for _, tag := range strings.Split(form.Tags, ",") {
		tag = strings.TrimSpace(tag)
		if utf8.RuneCountInString(tag) > 255 {
			return web.Invalid("tags", "Each tag must be at most 255 characters.")
		}
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	if len(values) == 0 && len(tags) == 0 {
		return web.Invalid("series_ids", "Enter at least one change.")
	}
	err = catalog.EditSeries(r, form.SeriesIDs, values, tags)
	if errors.Is(err, catalog.ErrSelection) {
		return web.Invalid("series_ids", catalog.ErrSelection.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Selected series updated.")
	return web.Back()
}
