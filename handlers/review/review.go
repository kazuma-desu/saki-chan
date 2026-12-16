package review

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Group struct {
	Series     models.Series              `json:"series"`
	Candidates []models.MetadataCandidate `json:"candidates"`
}

func Index(r *web.Request) *web.Response {
	candidates, err := model.Query[models.MetadataCandidate]().
		WhereEq("status", models.CandidatePending).
		With("series").
		OrderBy("series_id").
		OrderByDesc("confidence").
		Limit(500).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	groups := []Group{}
	for _, c := range candidates {
		if len(groups) == 0 || groups[len(groups)-1].Series.ID != c.SeriesID {
			groups = append(groups, Group{Series: *c.Series})
		}
		c.Series = nil
		groups[len(groups)-1].Candidates = append(groups[len(groups)-1].Candidates, c)
	}

	unmatched, err := model.Query[models.Series]().
		WhereIn("match_state", []models.MatchState{models.NoMatch, models.Unmatched}).
		OrderBy("sort_title").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Review/Index", inertia.Props{"groups": groups, "unmatched": unmatched})
}
