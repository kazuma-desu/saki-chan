package review

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/metadata"
	"app/models"
	"app/services"
)

type Group struct {
	Series     models.Series `json:"series"`
	Candidates []Candidate   `json:"candidates"`
}

type Candidate struct {
	models.MetadataCandidate
	EnrichmentOnly bool `json:"enrichment_only"`
}

func Index(r *web.Request) *web.Response {
	providers, err := metadata.VisibleNames(r, services.From(r).Metadata)
	if err != nil {
		return web.Fail(err)
	}
	candidates, err := model.Query[models.MetadataCandidate]().
		WhereEq("status", models.CandidatePending).
		WhereIn("provider", providers).
		WhereRaw(`(select count(*) from metadata_candidates ranked
			where ranked.series_id = metadata_candidates.series_id
			and ranked.status = ? and ranked.provider in (?)
			and (ranked.confidence > metadata_candidates.confidence
				or (ranked.confidence = metadata_candidates.confidence and ranked.id < metadata_candidates.id))) < ?`,
			models.CandidatePending, db.In(providers), 3).
		With("series").
		OrderBy("series_id").
		OrderByDesc("confidence").
		OrderBy("id").
		Limit(500).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	groups := []Group{}
	providersByName := map[string]metadata.Provider{}
	for _, provider := range services.From(r).Metadata.All() {
		providersByName[provider.Name()] = provider
	}
	for _, c := range candidates {
		if len(groups) == 0 || groups[len(groups)-1].Series.ID != c.SeriesID {
			groups = append(groups, Group{Series: *c.Series})
		}
		c.Series = nil
		enrich, err := metadata.IsEnrichment(r, providersByName[c.Provider])
		if err != nil {
			return web.Fail(err)
		}
		groups[len(groups)-1].Candidates = append(groups[len(groups)-1].Candidates, Candidate{MetadataCandidate: c, EnrichmentOnly: enrich})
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
