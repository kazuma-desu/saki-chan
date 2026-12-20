package metadata

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

var (
	ErrDisabled = errors.New("metadata provider is disabled")
	ErrLookup   = errors.New("could not find the requested metadata")
)

// A deliberate lookup can reopen a dismissed result, but never auto-links it.
func Suggest(ctx context.Context, series *models.Series, d Details, provider string) error {
	if strings.TrimSpace(d.Title) == "" || d.ExternalID == "" {
		return ErrLookup
	}
	payload := snapshot{
		CandidatePayload: models.CandidatePayload{
			AltTitles: d.AltTitles, Description: d.Description, Type: d.Type, URL: d.URL, CoverURL: d.CoverURL,
		},
		Status: d.Status, Tags: d.Tags, Creators: d.Creators,
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		_, err := db.Table("metadata_candidates").Upsert(ctx, []db.Values{{
			"series_id": series.ID, "provider": provider, "external_id": d.ExternalID,
			"title": d.Title, "year": nullableYear(d.Year), "status": models.CandidatePending,
			"confidence": Confidence(series.Title, value(series.Year), d.Candidate),
			"payload":    db.NewJSON(payload), "created_at": now, "updated_at": now,
		}}, []string{"series_id", "provider", "external_id"},
			[]string{"title", "year", "status", "confidence", "payload", "updated_at"})
		if err != nil {
			return err
		}
		return settleState(ctx, series)
	})
}

func LookupID(ctx context.Context, provider Source, id string) (Details, error) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n <= 0 || strconv.FormatInt(n, 10) != id {
		return Details{}, ErrLookup
	}
	key, enabled, err := APIKey(ctx, provider.Name())
	if err != nil {
		return Details{}, err
	}
	if !enabled {
		return Details{}, ErrDisabled
	}
	d, err := provider.Details(ctx, key, id)
	if err != nil || d.ExternalID != id {
		return Details{}, ErrLookup
	}
	return d, nil
}
