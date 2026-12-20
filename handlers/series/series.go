package series

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/library"
	"app/metadata"
	"app/models"
	"app/profile"
	"app/services"
)

type Filters struct {
	Q         string `json:"q"`
	Artist    string `json:"artist"`
	Year      string `json:"year"`
	Reading   string `json:"reading"`
	Recent    bool   `json:"recent"`
	Tag       string `json:"tag"`
	State     string `json:"state"`
	Language  string `json:"language"`
	Favorites bool   `json:"favorites"`
	Sort      string `json:"sort"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Q, rule.Max(200)),
		rule.Field(&f.Artist, rule.Max(255)),
		rule.Field(&f.Year, rule.Max(4)),
		rule.Field(&f.Reading, rule.In("", "unread", "reading", "finished")),
		rule.Field(&f.State, rule.In("", "unmatched", "review", "matched", "no_match")),
		rule.Field(&f.Sort, rule.In("", "title", "recent", "year")),
	)
}

type Changes struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Year        *int    `json:"year"`
	Status      *string `json:"status"`
	Tags        string  `json:"tags"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(10000)),
		rule.Field(&f.Year, rule.Between(1900, 2100)),
		rule.Field(&f.Status, rule.Max(255)),
		rule.Field(&f.Tags, rule.Max(2000)),
	)
}

type Credit struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

func Index(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Series]().WithCount("releases")
	if filters.Q != "" {
		query = query.WhereRaw("(series.title ilike ? or series.key like ?)", "%"+filters.Q+"%", "%"+library.SeriesKey(filters.Q)+"%")
	}
	if filters.Artist != "" {
		query = query.WhereRaw("exists (select 1 from creator_series cs join creators c on c.id = cs.creator_id where cs.series_id = series.id and c.name = ?)", filters.Artist)
	}
	if filters.Tag != "" {
		query = query.WhereRaw("exists (select 1 from series_tag st join tags t on t.id = st.tag_id where st.series_id = series.id and t.name = ?)", filters.Tag)
	}
	if filters.State != "" {
		query = query.WhereEq("match_state", filters.State)
	}
	if filters.Language != "" {
		query = query.WhereEq("language", filters.Language)
	}
	if filters.Year != "" {
		query = query.WhereRaw("series.year::text = ?", filters.Year)
	}
	if filters.Recent {
		query = query.WhereRaw("series.created_at >= ?", date.Now(r).AddDate(0, 0, -30))
	}
	query = byReadingState(query, filters.Reading, p.ID)
	if filters.Favorites {
		query = query.WhereRaw("exists (select 1 from favorites f where f.series_id = series.id and f.profile_id = ?)", p.ID)
	}
	switch filters.Sort {
	case "recent":
		query = query.OrderByDesc("created_at")
	case "year":
		query = query.OrderByDesc("year")
	default:
		query = query.OrderBy("sort_title")
	}

	page, err := query.OrderBy("id").Paginate(r, r.Page(36))
	if err != nil {
		return web.Fail(err)
	}
	tags, err := db.Select[string](r, "select t.name from tags t join series_tag st on st.tag_id = t.id group by t.name order by count(*) desc, t.name limit 40")
	if err != nil {
		return web.Fail(err)
	}
	languages, err := db.Select[string](r, "select distinct language from series where language is not null order by language")
	if err != nil {
		return web.Fail(err)
	}

	years, err := db.Select[int](r, "select distinct year from series where year is not null order by year desc")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Library/Index", inertia.Props{
		"years":     years,
		"series":    page.WithQueryString(),
		"filters":   filters,
		"tags":      tags,
		"languages": languages,
	})
}

func byReadingState(query *model.Builder[models.Series], state string, profileID int64) *model.Builder[models.Series] {
	if state == "" {
		return query
	}
	// A finished alternative edition counts for the entire work.
	const available = `select 1 from releases r where r.series_id = series.id and r.status = 'ready'`
	const started = `exists (` + available + ` and exists (
		select 1 from reading_progress p where p.release_id = r.id and p.profile_id = ?))`
	const unfinished = `exists (` + available + ` and not exists (
		select 1 from releases alt join reading_progress p on p.release_id = alt.id
		where alt.work_id = r.work_id and alt.status = 'ready' and p.completed and p.profile_id = ?))`
	switch state {
	case "unread":
		return query.WhereRaw("exists ("+available+") and not "+started, profileID)
	case "reading":
		return query.WhereRaw(started+" and "+unfinished, profileID, profileID)
	default:
		return query.WhereRaw(started+" and not "+unfinished, profileID, profileID)
	}
}

func Show(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	series, err := model.FromRoute[models.Series](r, "series")
	if err != nil {
		return web.Fail(err)
	}

	tags, err := model.Related[models.Tag](&series, "tags").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	circles, err := model.Related[models.Circle](&series, "circles").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	credits, err := db.Select[Credit](r, "select c.name, cs.role from creators c join creator_series cs on cs.creator_id = c.id where cs.series_id = ? order by cs.role, c.name", series.ID)
	if err != nil {
		return web.Fail(err)
	}
	works, err := Works(r, series.ID)
	if err != nil {
		return web.Fail(err)
	}
	progress, err := model.Query[models.ReadingProgress]().WhereEq("profile_id", p.ID).WhereEq("series_id", series.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	favorite, err := model.Query[models.Favorite]().WhereEq("profile_id", p.ID).WhereEq("series_id", series.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	collections, err := db.Select[struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		Contains bool   `json:"contains"`
	}](r, "select c.id, c.name, exists (select 1 from collection_series cs where cs.collection_id = c.id and cs.series_id = ?) as contains from collections c where c.profile_id = ? order by c.name", series.ID, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	providers, err := metadata.VisibleNames(r, services.From(r).Metadata)
	if err != nil {
		return web.Fail(err)
	}
	pending, err := model.Query[models.MetadataCandidate]().WhereEq("series_id", series.ID).WhereEq("status", models.CandidatePending).WhereIn("provider", providers).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	locks, err := metadata.SeriesLocks(r, series.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Series/Show", inertia.Props{
		"metadataLocks":     locks,
		"series":            series,
		"tags":              tags,
		"circles":           circles,
		"credits":           credits,
		"works":             works,
		"progress":          progress,
		"favorite":          favorite,
		"collections":       collections,
		"pendingCandidates": pending,
	})
}

func Update(r *web.Request) *web.Response {
	series, err := model.FromRoute[models.Series](r, "series")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &series, db.Values{
			"title":       form.Title,
			"sort_title":  library.SortTitle(form.Title),
			"description": form.Description,
			"year":        form.Year,
			"status":      form.Status,
		}); err != nil {
			return err
		}

		if _, err := db.Exec(ctx, "delete from series_tag where series_id = ?", series.ID); err != nil {
			return err
		}
		for _, name := range strings.Split(form.Tags, ",") {
			if name = strings.TrimSpace(name); name == "" {
				continue
			}
			tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
			if err != nil {
				return err
			}
			if _, err := db.Exec(ctx, "insert into series_tag (series_id, tag_id) values (?, ?) on conflict do nothing", series.ID, tag.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Series updated.")

	return web.RedirectRoute("series.show", "series", series.ID)
}

func Works(ctx context.Context, seriesID int64) ([]models.Work, error) {
	works, err := model.Query[models.Work]().
		WhereEq("series_id", seriesID).
		WithQuery("releases", func(q *model.Builder[models.Release]) *model.Builder[models.Release] {
			return q.OrderByDesc("preferred").OrderBy("path")
		}).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rank := map[models.WorkKind]int{models.Volume: 0, models.Chapter: 1, models.OneShot: 2}
	slices.SortFunc(works, func(a, b models.Work) int {
		if c := cmp.Compare(rank[a.Kind], rank[b.Kind]); c != 0 {
			return c
		}
		if a.Number != nil && b.Number != nil {
			if c := cmp.Compare(*a.Number, *b.Number); c != 0 {
				return c
			}
		}
		return strings.Compare(a.Title, b.Title)
	})

	return works, nil
}
