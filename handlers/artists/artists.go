package artists

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Search struct {
	Q string `json:"q"`
}

func (s *Search) Rules() validation.Rules {
	return validation.For(s, rule.Field(&s.Q, rule.Max(255)))
}

type Artist struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Roles       string `json:"roles"`
	SeriesCount int    `json:"series_count"`
	CoverID     int64  `json:"cover_id"`
}

func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	// #nosec G101 -- SQL fragment, not a credential
	const credits = ` from creators c join creator_series cs on cs.creator_id = c.id
		where strpos(lower(c.name), lower(?)) > 0`
	total, err := db.SelectOne[int](r, "select count(distinct c.id)"+credits, search.Q)
	if err != nil {
		return web.Fail(err)
	}
	page := r.Page(36)
	artists, err := db.Select[Artist](r, `select c.id, c.name, string_agg(distinct cs.role, ', ' order by cs.role) as roles,
		count(distinct cs.series_id) as series_count, min(cs.series_id) as cover_id`+credits+`
		group by c.id order by lower(c.name), c.id limit ? offset ?`, search.Q, page.Size, page.Offset())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Artists/Index", inertia.Props{
		"artists": pagination.New(artists, total, page).WithQueryString(),
		"search":  search.Q,
	})
}
