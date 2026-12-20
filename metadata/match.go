package metadata

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/library"
	"app/models"
)

const autoLinkMargin = 0.1

func Enabled(ctx context.Context, provider Source) (string, bool, error) {
	if provider.NSFW() {
		settings, err := models.Settings(ctx)
		if err != nil || !settings.NSFWEnabled {
			return "", false, err
		}
	}

	key, enabled, err := APIKey(ctx, provider.Name())
	if provider.NeedsKey() && key == "" {
		enabled = false
	}
	return key, enabled, err
}

func APIKey(ctx context.Context, provider string) (string, bool, error) {
	cred, err := model.Query[models.ProviderCredential]().WhereEq("provider", provider).First(ctx)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return "", true, nil
	}
	if err != nil {
		return "", false, err
	}

	return cred.Key(), cred.Enabled, nil
}

func Role(ctx context.Context, provider Source) (string, error) {
	if !provider.ConfigurableRole() {
		return "", nil
	}
	cred, err := model.Query[models.ProviderCredential]().WhereEq("provider", provider.Name()).First(ctx)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return "enrichment", nil
	}
	if err != nil {
		return "", err
	}
	if cred.Mode == "" {
		return "enrichment", nil
	}
	return cred.Mode, nil
}

func IsEnrichment(ctx context.Context, provider Source) (bool, error) {
	if provider.EnrichmentOnly() {
		return true, nil
	}
	if !provider.ConfigurableRole() {
		return false, nil
	}
	role, err := Role(ctx, provider)
	return role != "matching", err
}

// Uncertain matches only ever become review candidates; a series is linked
// without a person only when auto-linking is on and one candidate clearly wins...
func FindCandidates(ctx context.Context, provider Provider, series *models.Series, registries ...*Registry) ([]models.MetadataCandidate, error) {
	key, enabled, err := Enabled(ctx, provider)
	if err != nil || !enabled {
		return nil, err
	}

	found, err := provider.Search(ctx, key, series.Title)
	if err != nil {
		return nil, err
	}

	var stored []models.MetadataCandidate
	for _, c := range found {
		candidate, _, err := model.FirstOrCreate[models.MetadataCandidate](ctx,
			db.Values{"series_id": series.ID, "provider": provider.Name(), "external_id": c.ExternalID},
			db.Values{
				"title":      c.Title,
				"year":       nullableYear(c.Year),
				"confidence": Confidence(series.Title, value(series.Year), c),
				"payload": db.NewJSON(models.CandidatePayload{
					AltTitles: c.AltTitles, Description: c.Description, Type: c.Type, URL: c.URL, CoverURL: c.CoverURL,
				}),
			},
		)
		if err != nil {
			return nil, err
		}
		stored = append(stored, candidate)
	}
	slices.SortFunc(stored, func(a, b models.MetadataCandidate) int { return cmp.Compare(b.Confidence, a.Confidence) })

	if err := settleState(ctx, series); err != nil {
		return stored, err
	}

	settings, err := models.Settings(ctx)
	if err != nil {
		return stored, err
	}
	enrich, err := IsEnrichment(ctx, provider)
	if err != nil {
		return stored, err
	}
	if winner, ok := clearWinner(stored, settings); ok && !enrich && series.MatchState != models.Matched {
		return stored, Accept(ctx, provider, &winner, registries...)
	}

	return stored, nil
}

func Accept(ctx context.Context, provider Source, candidate *models.MetadataCandidate, registries ...*Registry) error {
	if candidate.Provider != provider.Name() || candidate.Status != models.CandidatePending {
		return ErrLookup
	}
	if candidate.Provider == "comicinfo" && !strings.HasPrefix(candidate.ExternalID, strconv.FormatInt(candidate.SeriesID, 10)+":") {
		return ErrLookup
	}
	key, enabled, err := Enabled(ctx, provider)
	if err != nil {
		return err
	}
	if !enabled {
		return ErrProviderDisabled
	}
	details, err := provider.Details(ctx, key, candidate.ExternalID)
	if err != nil {
		return err
	}
	if details.ExternalID != candidate.ExternalID {
		return ErrLookup
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockSeries(ctx, candidate.SeriesID); err != nil {
			return err
		}
		pending, err := model.Query[models.MetadataCandidate]().WhereEq("id", candidate.ID).
			WhereEq("status", models.CandidatePending).Exists(ctx)
		if err != nil || !pending {
			return err
		}
		series, err := model.Find[models.Series](ctx, candidate.SeriesID)
		if err != nil {
			return err
		}
		enrich, err := IsEnrichment(ctx, provider)
		if err != nil {
			return err
		}
		if err := apply(ctx, &series, provider, details, enrich); err != nil {
			return err
		}
		if !enrich {
			registry := NewRegistry(provider)
			if len(registries) > 0 {
				registry = registries[0]
			}
			pending, err := model.Query[models.MetadataCandidate]().
				WhereEq("series_id", series.ID).
				WhereEq("status", models.CandidatePending).
				WhereNe("id", candidate.ID).
				Get(ctx)
			if err != nil {
				return err
			}
			var reject []int64
			for _, other := range pending {
				competitor, err := registry.Get(other.Provider)
				if err != nil {
					return err
				}
				enrichment, err := IsEnrichment(ctx, competitor)
				if err != nil {
					return err
				}
				if !enrichment {
					reject = append(reject, other.ID)
				}
			}
			if len(reject) > 0 {
				if _, err := model.Query[models.MetadataCandidate]().WhereIn("id", reject).
					Update(ctx, db.Values{"status": models.CandidateRejected}); err != nil {
					return err
				}
			}
		}

		if err := model.Update(ctx, candidate, db.Values{"status": models.CandidateAccepted}); err != nil {
			return err
		}
		return settleState(ctx, &series)
	})
}

func Reject(ctx context.Context, candidate *models.MetadataCandidate) error {
	if err := model.Update(ctx, candidate, db.Values{"status": models.CandidateRejected}); err != nil {
		return err
	}
	series, err := model.Find[models.Series](ctx, candidate.SeriesID)
	if err != nil {
		return err
	}

	return settleState(ctx, &series)
}

func apply(ctx context.Context, series *models.Series, provider Source, d Details, enrich bool) error {
	locks, err := SeriesLocks(ctx, series.ID)
	if err != nil {
		return err
	}
	values := db.Values{}
	if !enrich {
		values["match_state"] = models.Matched
		values["provider"] = provider.Name()
		values["provider_id"] = d.ExternalID
		values["provider_url"] = nullable(d.URL)
	}
	if !locks.Description && d.Description != "" && (!enrich || series.Description == nil) {
		values["description"] = d.Description
	}
	if !locks.Year && d.Year != 0 && (!enrich || series.Year == nil) {
		values["year"] = d.Year
	}
	if !locks.Status && d.Status != "" && (!enrich || series.Status == nil) {
		values["status"] = d.Status
	}
	if len(values) > 0 {
		if err := model.Update(ctx, series, values); err != nil {
			return err
		}
	}

	if locks.Tags {
		d.Tags = nil
	}
	if locks.Creators {
		d.Creators = nil
	}
	for _, name := range d.Tags {
		tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "insert into series_tag (series_id, tag_id) values (?, ?) on conflict do nothing", series.ID, tag.ID); err != nil {
			return err
		}
	}
	for _, person := range d.Creators {
		if err := library.AttachCreator(ctx, series.ID, person.Name, person.Role); err != nil {
			return err
		}
	}

	return nil
}

func settleState(ctx context.Context, series *models.Series) error {
	if series.MatchState == models.Matched {
		return nil
	}

	pending, err := model.Query[models.MetadataCandidate]().
		WhereEq("series_id", series.ID).
		WhereEq("status", models.CandidatePending).
		Exists(ctx)
	if err != nil {
		return err
	}

	state := models.NoMatch
	if pending {
		state = models.InReview
	}

	return model.Update(ctx, series, db.Values{"match_state": state})
}

func clearWinner(candidates []models.MetadataCandidate, settings models.AppSettings) (models.MetadataCandidate, bool) {
	var pending []models.MetadataCandidate
	for _, c := range candidates {
		if c.Status == models.CandidatePending {
			pending = append(pending, c)
		}
	}
	if !settings.AutoLink || len(pending) == 0 || pending[0].Confidence < settings.AutoLinkThreshold {
		return models.MetadataCandidate{}, false
	}
	if len(pending) > 1 && pending[0].Confidence-pending[1].Confidence < autoLinkMargin {
		return models.MetadataCandidate{}, false
	}

	return pending[0], true
}

func nullableYear(y int) *int {
	if y == 0 {
		return nil
	}
	return &y
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
