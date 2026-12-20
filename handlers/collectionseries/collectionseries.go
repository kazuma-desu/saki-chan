package collectionseries

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/collections"
	"app/models"
)

type Search struct {
	Q string `json:"q"`
}

func (s *Search) Rules() validation.Rules {
	return validation.For(s, rule.Field(&s.Q, rule.Max(200)))
}

func Index(r *web.Request) *web.Response {
	collection, fail := collections.Owned(r)
	if fail != nil {
		return fail
	}
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Series]().
		WhereRaw("not exists (select 1 from collection_series cs where cs.series_id = series.id and cs.collection_id = ?)", collection.ID)
	if search.Q != "" {
		query = query.WhereRaw("strpos(lower(series.title), lower(?)) > 0", search.Q)
	}
	page, err := query.OrderBy("sort_title").OrderBy("id").Paginate(r, r.Page(36))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Collections/Series", inertia.Props{
		"collection": collection,
		"series":     page.WithQueryString(),
		"search":     search.Q,
	})
}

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
	inertia.Flash(r, "toast", "Added to "+collection.Name+".")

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
