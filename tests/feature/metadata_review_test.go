package feature_test

import (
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

func TestEnrichmentPreviewAndAcceptanceRespectLocalFields(t *testing.T) {
	client, _ := tests.SignedIn(t)
	ctx := client.Context()
	settings, err := models.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &settings, db.Values{"nsfw_enabled": true}); err != nil {
		t.Fatal(err)
	}
	series := seriesNamed(t, client, "Paper Lanterns")
	if err := model.Update(ctx, &series, db.Values{"description": "My notes"}); err != nil {
		t.Fatal(err)
	}
	if err := metadata.SaveLocks(ctx, series.ID, metadata.Locks{Year: true}); err != nil {
		t.Fatal(err)
	}
	provider := &adultProvider{}
	services.From(ctx).Metadata = metadata.NewRegistry(provider)
	details, err := provider.Details(ctx, "", "1")
	if err != nil {
		t.Fatal(err)
	}
	if err := metadata.Suggest(ctx, &series, details, provider.Name()); err != nil {
		t.Fatal(err)
	}
	client.Get("/review").AssertOK().AssertProp("groups.0.candidates.0.enrichment_only", true).
		AssertProp("groups.0.candidates.0.changes.0.locked", true).
		AssertProp("groups.0.candidates.0.changes.1.locked", true)
	c, err := model.Query[models.MetadataCandidate]().WhereEq("series_id", series.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := metadata.Accept(ctx, provider, &c); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "description": "My notes", "year": nil, "provider_id": nil})
	client.AssertDatabaseHas("tags", db.Values{"name": "color"})
}

func TestManualLookupPreviewsDetailsAndAcceptanceHonorsSavedLocks(t *testing.T) {
	client, _ := tests.SignedIn(t)
	series := seriesNamed(t, client, "Blue Sky")
	path := fmt.Sprintf("/series/%d", series.ID)
	http := httpclienttest.New(client).PreventStrayRequests()
	http.Respond("mangaupdates.test/v1/series/51", httpclienttest.JSON(map[string]any{
		"series_id": 51, "title": "Sky", "year": 2020, "description": "New notes", "status": "Complete",
		"genres": []map[string]any{{"genre": "Adventure"}}, "authors": []map[string]any{{"name": "Kei", "type": "Author"}},
	}))
	client.From(path).Post(path+"/metadata-candidates", url.Values{
		"provider": {"mangaupdates"}, "external_id": {"../51"},
	}).AssertInvalid("external_id")
	client.From(path).Post(path+"/metadata-candidates", url.Values{
		"provider": {"mangaupdates"}, "external_id": {"51"},
	}).AssertRedirectBack()
	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": "review", "provider_id": nil})
	client.From(path).Put(path+"/metadata-locks", url.Values{
		"description": {"1"}, "tags": {"1"}, "creators": {"1"}, "year": {"1"},
	}).AssertRedirectBack()
	client.Get("/review").AssertOK().AssertInertia("Review/Index").
		AssertProp("groups.0.candidates.0.changes.1.locked", true).
		AssertProp("groups.0.candidates.0.changes.1.proposed", "New notes")
	c, err := model.Query[models.MetadataCandidate]().WhereEq("series_id", series.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.From("/review").Post(fmt.Sprintf("/candidates/%d/acceptance", c.ID), nil).AssertRedirectBack()
	client.AssertDatabaseHas("series", db.Values{
		"id": series.ID, "provider_id": "51", "title": "Blue Sky", "description": nil, "year": nil, "status": "Complete",
	})
	client.AssertDatabaseMissing("series_tag", db.Values{"series_id": series.ID})
	client.AssertDatabaseMissing("creator_series", db.Values{"series_id": series.ID})
}

func TestComicInfoCandidateUsesOnlyTheSelectedSeriesLibrary(t *testing.T) {
	client, _ := tests.SignedIn(t)
	httpclienttest.New(client).PreventStrayRequests()
	lib := tests.Library(t, client, map[string][]byte{
		"Garden/v01.cbz":       tests.CBZ(t, map[string][]byte{"1.png": []byte("page")}),
		"Garden/ComicInfo.xml": []byte("<ComicInfo><Series>Garden</Series><Summary>Local notes</Summary></ComicInfo>"),
	})
	tests.Scan(t, client, &lib)
	release := tests.Release(t, client, "Garden/v01.cbz")
	client.From("/review").Post(fmt.Sprintf("/series/%d/metadata-candidates", release.SeriesID),
		url.Values{"provider": {"comicinfo"}}).AssertRedirectBack()
	c, err := model.Query[models.MetadataCandidate]().WhereEq("series_id", release.SeriesID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.From("/review").Post(fmt.Sprintf("/candidates/%d/acceptance", c.ID), nil).AssertRedirectBack()
	client.AssertDatabaseHas("series", db.Values{"id": release.SeriesID, "provider": "comicinfo", "description": "Local notes"})
}
