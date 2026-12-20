package metadata

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

type Preview struct {
	models.MetadataCandidate
	EnrichmentOnly bool        `json:"enrichment_only"`
	Explanation    Explanation `json:"explanation"`
	Changes        []Change    `json:"changes"`
}

type Change struct {
	Field    string `json:"field"`
	Current  string `json:"current"`
	Proposed string `json:"proposed"`
	Locked   bool   `json:"locked"`
}

type snapshot struct {
	models.CandidatePayload
	Status   string   `json:"status"`
	Tags     []string `json:"tags"`
	Creators []Person `json:"creators"`
}

func Previews(ctx context.Context, candidates []models.MetadataCandidate, registry *Registry) ([]Preview, error) {
	ids := make([]int64, len(candidates))
	seriesIDs := make([]int64, len(candidates))
	for i, c := range candidates {
		ids[i], seriesIDs[i] = c.ID, c.SeriesID
	}
	locks, err := loadLocks(ctx, seriesIDs)
	if err != nil {
		return nil, err
	}
	type row struct {
		ID      int64
		Payload db.JSON[snapshot]
	}
	rows, err := db.Table("metadata_candidates").Select("id", "payload").WhereIn("id", ids).Get[row](ctx)
	if err != nil {
		return nil, err
	}
	payloads := make(map[int64]snapshot, len(rows))
	for _, row := range rows {
		payloads[row.ID] = row.Payload.V
	}
	result := make([]Preview, 0, len(candidates))
	modes := make(map[string]bool)
	for _, c := range candidates {
		enrich, ok := modes[c.Provider]
		if !ok {
			source, err := registry.Get(c.Provider)
			if err != nil {
				return nil, err
			}
			enrich, err = IsEnrichment(ctx, source)
			if err != nil {
				return nil, err
			}
			modes[c.Provider] = enrich
		}
		fields := locks[c.SeriesID]
		if enrich {
			fields.Description = fields.Description || c.Series.Description != nil
			fields.Year = fields.Year || c.Series.Year != nil
			fields.Status = fields.Status || c.Series.Status != nil
		}
		p := preview(c, payloads[c.ID], fields)
		p.EnrichmentOnly = enrich
		result = append(result, p)
	}
	return result, nil
}

func preview(c models.MetadataCandidate, payload snapshot, locks Locks) Preview {
	s := c.Series
	c.Series = nil
	proposed := Candidate{Title: c.Title, AltTitles: payload.AltTitles, Year: value(c.Year)}
	e := Explain(s.Title, value(s.Year), proposed)
	p := Preview{MetadataCandidate: c, Explanation: e, Changes: []Change{}}
	add := func(field, current, next string, locked bool) {
		if next != "" && current != next {
			p.Changes = append(p.Changes, Change{field, current, next, locked})
		}
	}
	add("title", s.Title, c.Title, true)
	add("description", value(s.Description), payload.Description, locks.Description)
	add("year", yearText(s.Year), yearText(c.Year), locks.Year)
	add("status", value(s.Status), payload.Status, locks.Status)
	var tags, people, credits []string
	for _, tag := range s.Tags {
		tags = append(tags, tag.Name)
	}
	for _, person := range s.Creators {
		people = append(people, person.Name)
	}
	for _, person := range payload.Creators {
		credits = append(credits, person.Name)
	}
	add("tags", strings.Join(tags, ", "), strings.Join(payload.Tags, ", "), locks.Tags)
	add("creators", strings.Join(people, ", "), strings.Join(credits, ", "), locks.Creators)
	return p
}

func value[T any](v *T) T {
	if v != nil {
		return *v
	}
	var zero T
	return zero
}

func yearText(year *int) string {
	if year == nil {
		return ""
	}
	return strconv.Itoa(*year)
}
