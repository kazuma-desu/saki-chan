package catalog

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/library"
	"app/models"
)

type Stats struct {
	Series      int64         `json:"series"`
	Works       int64         `json:"works"`
	Releases    int64         `json:"releases"`
	Pages       int64         `json:"pages"`
	Bytes       int64         `json:"bytes"`
	Profiles    int64         `json:"profiles"`
	ByStatus    []Count       `json:"by_status"`
	ByLanguage  []Count       `json:"by_language"`
	ByMatch     []Count       `json:"by_match"`
	PerLibrary  []LibraryStat `json:"per_library"`
	Duplicates  int64         `json:"duplicate_groups"`
	ReviewQueue int64         `json:"review_queue"`
}

type Count struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

type LibraryStat struct {
	Name     string `json:"name"`
	Releases int64  `json:"releases"`
	Bytes    int64  `json:"bytes"`
}

type Issue struct {
	Kind      string `json:"kind"`
	ReleaseID *int64 `json:"release_id"`
	SeriesID  *int64 `json:"series_id"`
	Subject   string `json:"subject"`
	Detail    string `json:"detail"`
}

func Gather(ctx context.Context) (Stats, error) {
	var s Stats
	totals, err := db.SelectOne[struct {
		Series   int64
		Works    int64
		Releases int64
		Pages    int64
		Bytes    int64
		Profiles int64
		Dupes    int64
		Review   int64
	}](ctx, `select
		(select count(*) from series) as series,
		(select count(*) from works) as works,
		(select count(*) from releases) as releases,
		(select coalesce(sum(page_count), 0) from releases) as pages,
		(select coalesce(sum(size), 0) from releases) as bytes,
		(select count(*) from profiles) as profiles,
		(select count(*) from (select pages_hash from releases where pages_hash is not null group by pages_hash having count(*) > 1) d) as dupes,
		(select count(*) from metadata_candidates where status = 'pending') as review`)
	if err != nil {
		return s, err
	}
	s.Series, s.Works, s.Releases, s.Pages, s.Bytes, s.Profiles, s.Duplicates, s.ReviewQueue =
		totals.Series, totals.Works, totals.Releases, totals.Pages, totals.Bytes, totals.Profiles, totals.Dupes, totals.Review

	if s.ByStatus, err = db.Select[Count](ctx, "select status as label, count(*) as count from releases group by status order by count desc"); err != nil {
		return s, err
	}
	if s.ByLanguage, err = db.Select[Count](ctx, "select coalesce(language, 'unknown') as label, count(*) as count from series group by 1 order by count desc"); err != nil {
		return s, err
	}
	if s.ByMatch, err = db.Select[Count](ctx, "select match_state as label, count(*) as count from series group by match_state order by count desc"); err != nil {
		return s, err
	}
	s.PerLibrary, err = db.Select[LibraryStat](ctx, "select l.name, count(r.id) as releases, coalesce(sum(r.size), 0) as bytes from libraries l left join releases r on r.library_id = l.id group by l.id, l.name order by l.name")

	return s, err
}

func Integrity(ctx context.Context) ([]Issue, error) {
	issues := []Issue{}

	releases, err := model.Query[models.Release]().With("library").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	for i := range releases {
		r := &releases[i]
		id := r.ID
		switch r.Status {
		case models.Broken:
			detail := "unreadable"
			if r.Error != nil {
				detail = *r.Error
			}
			issues = append(issues, Issue{Kind: "unreadable", ReleaseID: &id, Subject: r.Path, Detail: detail})
		case models.Missing:
			issues = append(issues, Issue{Kind: "missing", ReleaseID: &id, Subject: r.Path, Detail: "Not found during the last scan."})
		case models.Quarantined:
			if r.QuarantinePath != nil && !exists(*r.QuarantinePath) {
				issues = append(issues, Issue{Kind: "quarantine-lost", ReleaseID: &id, Subject: r.Path, Detail: "The quarantined copy is no longer on disk."})
			}
			if exists(library.Abs(r.Library, r)) {
				issues = append(issues, Issue{Kind: "quarantine-conflict", ReleaseID: &id, Subject: r.Path, Detail: "Another file now occupies the original path. Move it aside before restoring."})
			}
		default:
			if !exists(library.Abs(r.Library, r)) {
				issues = append(issues, Issue{Kind: "vanished", ReleaseID: &id, Subject: r.Path, Detail: "Gone from disk since the last scan; re-scan to update."})
			}
		}
	}

	orphans, err := model.Query[models.Series]().
		WhereRaw("not exists (select 1 from releases r where r.series_id = series.id)").
		OrderBy("title").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range orphans {
		id := s.ID
		issues = append(issues, Issue{Kind: "empty-series", SeriesID: &id, Subject: s.Title, Detail: "No releases point at this series."})
	}

	conflicts, err := db.Select[string](ctx, "select pages_hash from releases where preferred and pages_hash is not null group by pages_hash having count(*) > 1")
	if err != nil {
		return nil, err
	}
	for _, h := range conflicts {
		issues = append(issues, Issue{Kind: "preferred-conflict", Subject: h[:12], Detail: "More than one release in this duplicate group is marked preferred."})
	}

	gaps, err := db.Select[struct {
		ID    int64
		Title string
		First int
		Last  int
	}](ctx, `with numbered as (
		select distinct w.series_id, w.number::integer as n from works w
		where w.kind = 'volume' and w.number between 1 and 999999 and w.number = floor(w.number)
		and exists (select 1 from releases r where r.work_id = w.id and r.status = 'ready')
	), spans as (
		select series_id, lag(n, 1, 0) over (partition by series_id order by n) + 1 as first, n - 1 as last
		from numbered
	) select s.id, s.title, spans.first, spans.last from spans join series s on s.id = spans.series_id
	where spans.first <= spans.last order by s.id, spans.first`)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(gaps); {
		g := gaps[i]
		var ranges []string
		for i < len(gaps) && gaps[i].ID == g.ID {
			span := gaps[i]
			label := fmt.Sprint(span.First)
			if span.Last > span.First {
				label = fmt.Sprintf("%d–%d", span.First, span.Last)
			}
			ranges = append(ranges, label)
			i++
		}
		issues = append(issues, Issue{Kind: "volume-gap", SeriesID: &g.ID, Subject: g.Title, Detail: "No readable copy for volume numbers: " + strings.Join(ranges, ", ")})
	}
	return issues, nil
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return !errors.Is(err, fs.ErrNotExist)
}
