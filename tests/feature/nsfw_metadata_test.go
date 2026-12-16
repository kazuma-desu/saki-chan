package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/metadata"
	"app/models"
	"app/services"
	"app/tests"
)

type adultProvider struct {
	searches int
	details  int
}

func (*adultProvider) Name() string           { return "adult-test" }
func (*adultProvider) Label() string          { return "Adult test" }
func (*adultProvider) NeedsKey() bool         { return false }
func (*adultProvider) NSFW() bool             { return true }
func (*adultProvider) EnrichmentOnly() bool   { return true }
func (*adultProvider) ConfigurableRole() bool { return false }

func (p *adultProvider) Search(context.Context, string, string) ([]metadata.Candidate, error) {
	p.searches++
	return []metadata.Candidate{{ExternalID: "1", Title: "Paper Lanterns"}}, nil
}

func (p *adultProvider) Details(context.Context, string, string) (metadata.Details, error) {
	p.details++
	return metadata.Details{
		Candidate: metadata.Candidate{ExternalID: "1", Title: "Paper Lanterns", Description: "Gallery description", Year: 2020},
		Tags:      []string{"color"},
		Creators:  []metadata.Person{{Name: "Test artist", Role: "artist"}},
	}, nil
}

func TestAdultMetadataIsGatedBeforeAnyProviderRequest(t *testing.T) {
	client, _ := tests.SignedIn(t)
	series := seriesNamed(t, client, "Paper Lanterns")
	provider := &adultProvider{}
	services.From(client.Context()).Metadata = metadata.NewRegistry(metadata.MangaUpdates{}, provider)
	candidate := models.MetadataCandidate{
		SeriesID: series.ID, Provider: provider.Name(), ExternalID: "1", Title: series.Title,
		Confidence: 1, Status: models.CandidatePending,
	}
	if err := model.Create(client.Context(), &candidate); err != nil {
		t.Fatal(err)
	}

	found, err := metadata.FindCandidates(client.Context(), provider, &series)
	if err != nil || len(found) != 0 {
		t.Fatalf("disabled lookup: %v, %v", found, err)
	}
	if err := metadata.Accept(client.Context(), provider, &candidate); !errors.Is(err, metadata.ErrProviderDisabled) {
		t.Fatalf("disabled acceptance: %v", err)
	}
	if provider.searches != 0 || provider.details != 0 {
		t.Fatalf("disabled provider contacted: searches=%d details=%d", provider.searches, provider.details)
	}
	client.Get("/review").AssertOK().AssertInertia("Review/Index").
		AssertPropMissing("groups.0").AssertProp("reviewCount", 0)
	client.Get("/settings").AssertOK().AssertInertia("Settings/Index").
		AssertProp("providers.0.name", "mangaupdates").AssertPropMissing("providers.1")
	client.From("/settings").Put("/providers/adult-test", nil).AssertInvalid("enabled")
	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": candidate.ID, "status": "pending"})
}

func TestAcceptedEnrichmentStaysAcceptedAfterAnotherLookup(t *testing.T) {
	client, _ := tests.SignedIn(t)
	settings, err := models.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"nsfw_enabled": true}); err != nil {
		t.Fatal(err)
	}
	series := seriesNamed(t, client, "Paper Lanterns")
	provider := &adultProvider{}
	candidate := models.MetadataCandidate{
		SeriesID: series.ID, Provider: provider.Name(), ExternalID: "1", Title: series.Title,
		Confidence: 1, Status: models.CandidateAccepted,
	}
	if err := model.Create(client.Context(), &candidate); err != nil {
		t.Fatal(err)
	}

	found, err := metadata.FindCandidates(client.Context(), provider, &series)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].ID != candidate.ID {
		t.Fatalf("candidates=%v", found)
	}
	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": candidate.ID, "status": models.CandidateAccepted})
}

func TestAcceptingAMatchDoesNotRejectPendingEnrichment(t *testing.T) {
	client, _ := tests.SignedIn(t)
	settings, err := models.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"nsfw_enabled": true}); err != nil {
		t.Fatal(err)
	}
	primary := metadata.MangaUpdates{BaseURL: "https://mangaupdates.test/v1"}
	httpclienttest.New(client).PreventStrayRequests().Respond("mangaupdates.test/v1/series/101", httpclienttest.JSON(
		map[string]any{"series_id": 101, "title": "Paper Lanterns"},
	))
	series := seriesNamed(t, client, "Paper Lanterns")
	match := models.MetadataCandidate{
		SeriesID: series.ID, Provider: primary.Name(), ExternalID: "101", Title: series.Title,
		Confidence: 1, Status: models.CandidatePending,
	}
	enrichment := models.MetadataCandidate{
		SeriesID: series.ID, Provider: "adult-test", ExternalID: "1", Title: series.Title,
		Confidence: 0.9, Status: models.CandidatePending,
	}
	if err := model.Create(client.Context(), &match); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &enrichment); err != nil {
		t.Fatal(err)
	}

	err = metadata.Accept(client.Context(), primary, &match, metadata.NewRegistry(primary, &adultProvider{}))
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": match.ID, "status": models.CandidateAccepted})
	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": enrichment.ID, "status": models.CandidatePending})
}

func TestAdultEnrichmentNeverAutoLinksOrReplacesCanonicalMetadata(t *testing.T) {
	client, _ := tests.SignedIn(t)
	settings, err := models.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"nsfw_enabled": true, "auto_link": true}); err != nil {
		t.Fatal(err)
	}
	series := seriesNamed(t, client, "Paper Lanterns")
	if err := model.Update(client.Context(), &series, db.Values{
		"provider": "mangaupdates", "provider_id": "canonical", "match_state": models.Matched,
		"description": "Curated description", "year": 2015,
	}); err != nil {
		t.Fatal(err)
	}
	provider := &adultProvider{}

	found, err := metadata.FindCandidates(client.Context(), provider, &series)
	if err != nil || len(found) != 1 {
		t.Fatalf("enrichment lookup: %v, %v", found, err)
	}
	if provider.details != 0 {
		t.Fatal("enrichment was accepted automatically")
	}
	if err := metadata.Accept(client.Context(), provider, &found[0]); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("series", db.Values{
		"id": series.ID, "provider": "mangaupdates", "provider_id": "canonical",
		"match_state": models.Matched, "description": "Curated description", "year": 2015,
	})
	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": found[0].ID, "status": "accepted"})
	client.AssertDatabaseHas("tags", db.Values{"name": "color"})
	client.AssertDatabaseHas("creators", db.Values{"name": "Test artist"})
}

func TestNHentaiModeCanPromoteAnExistingCandidateWithoutAutomaticMatching(t *testing.T) {
	client, _ := tests.SignedIn(t)
	series := seriesNamed(t, client, "Paper Lanterns")
	settings, err := models.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"nsfw_enabled": true}); err != nil {
		t.Fatal(err)
	}
	nhentai := metadata.NHentai{}

	role, err := metadata.Role(client.Context(), nhentai)
	if err != nil || role != "enrichment" {
		t.Fatalf("default role=%q err=%v", role, err)
	}
	candidate := models.MetadataCandidate{SeriesID: series.ID, Provider: "nhentai", ExternalID: "1", Title: series.Title, Confidence: 1, Status: models.CandidatePending}
	if err := model.Create(client.Context(), &candidate); err != nil {
		t.Fatal(err)
	}
	client.From("/settings").Put("/providers/nhentai", url.Values{"mode": {"matching"}}).AssertRedirect("/settings")
	client.AssertDatabaseHas("provider_credentials", db.Values{"provider": "nhentai", "mode": "matching"})
	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": models.Unmatched})

	client.From("/review").Post(fmt.Sprintf("/candidates/%d/acceptance", candidate.ID), nil)
	client.AssertDatabaseHas("job_runs", db.Values{"kind": "accept", "subject_id": candidate.ID})

	enrich, err := metadata.IsEnrichment(client.Context(), nhentai)
	if err != nil || enrich {
		t.Fatalf("enrichment=%v err=%v", enrich, err)
	}
	client.From("/settings").Put("/providers/nhentai", url.Values{"mode": {"other"}}).AssertInvalid("mode")
}

func TestDisablingNSFWStopsQueuedCandidateAcceptance(t *testing.T) {
	client, _ := tests.SignedIn(t)
	settings, err := models.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"nsfw_enabled": true}); err != nil {
		t.Fatal(err)
	}
	series := seriesNamed(t, client, "Paper Lanterns")
	provider := &adultProvider{}
	found, err := metadata.FindCandidates(client.Context(), provider, &series)
	if err != nil || len(found) != 1 {
		t.Fatalf("lookup: %v, %v", found, err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"nsfw_enabled": false}); err != nil {
		t.Fatal(err)
	}

	if err := metadata.Accept(client.Context(), provider, &found[0]); !errors.Is(err, metadata.ErrProviderDisabled) {
		t.Fatalf("acceptance after disabling: %v", err)
	}
	if provider.details != 0 {
		t.Fatal("disabled provider fetched details")
	}
	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": found[0].ID, "status": "pending"})
}
