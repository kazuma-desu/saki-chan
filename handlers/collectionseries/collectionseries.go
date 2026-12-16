package collectionseries

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/collections"
	"app/models"
)

type Entry struct {
	SeriesID int64 `json:"series_id"`
}

func (f *Entry) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SeriesID, rule.Required, model.Exists[models.Series]()))
}

func Store(r *web.Request) *web.Response {
	collection, fail := collections.Owned(r)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[Entry]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r, "insert into collection_series (collection_id, series_id) values (?, ?) on conflict do nothing", collection.ID, form.SeriesID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	collection, fail := collections.Owned(r)
	if fail != nil {
		return fail
	}
	seriesID, err := r.PathInt("series")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r, "delete from collection_series where collection_id = ? and series_id = ?", collection.ID, seriesID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
