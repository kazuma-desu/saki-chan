package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
	"app/runs"
	"app/tests"
)

func searchResults(hits ...map[string]any) httpclienttest.Response {
	results := []map[string]any{}
	for _, h := range hits {
		results = append(results, map[string]any{"record": h, "hit_title": h["title"]})
	}

	return httpclienttest.JSON(map[string]any{"total_hits": len(results), "results": results})
}

func seriesNamed(t *testing.T, client *laraveltest.Client, title string) models.Series {
	t.Helper()
	lib := tests.Library(t, client, map[string][]byte{title + " v01.cbz": tests.CBZ(t, map[string][]byte{"1.png": []byte(title)})})
	tests.Scan(t, client, &lib)
	s, err := model.Query[models.Series]().WhereEq("title", title).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func match(t *testing.T, client *laraveltest.Client, series models.Series) {
	t.Helper()
	run, err := runs.Create(client.Context(), "match-series", "Match", series.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.MatchSeries{RunID: run.ID, SeriesID: series.ID}).AssertSucceeded()
}

func TestMatchingCreatesReviewCandidatesWithoutLinking(t *testing.T) {
	client, _ := tests.SignedIn(t)
	http := httpclienttest.New(client).PreventStrayRequests()
	http.Respond("mangaupdates.test/v1/series/search", searchResults(
		map[string]any{"series_id": 101, "title": "Hoshi no Tabi", "year": "2015", "type": "Manga", "url": "https://www.mangaupdates.com/series/101"},
		map[string]any{"series_id": 202, "title": "Hoshi no Koe", "year": "2002"},
	))
	series := seriesNamed(t, client, "Hoshi no Tabi")

	match(t, client, series)

	client.AssertDatabaseHas("metadata_candidates", db.Values{"series_id": series.ID, "external_id": "101", "status": "pending", "confidence": 1.0})
	client.AssertDatabaseHas("metadata_candidates", db.Values{"series_id": series.ID, "external_id": "202", "status": "pending"})
	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": "review", "provider_id": nil})
	http.AssertSent(func(r *httpclienttest.Request) bool {
		body, err := r.JSON[map[string]any]()
		return err == nil && body["search"] == "Hoshi no Tabi"
	})

	client.Get("/review").AssertOK().AssertInertia("Review/Index").AssertProp("groups.0.candidates.0.external_id", "101")
}

func TestAcceptingACandidateAppliesItsMetadata(t *testing.T) {
	client, _ := tests.SignedIn(t)
	http := httpclienttest.New(client).PreventStrayRequests()
	http.Respond("mangaupdates.test/v1/series/search", searchResults(
		map[string]any{"series_id": 101, "title": "Hoshi no Tabi"},
		map[string]any{"series_id": 202, "title": "Hoshi no Koe"},
	))
	http.Respond("mangaupdates.test/v1/series/101", httpclienttest.JSON(map[string]any{
		"series_id":   101,
		"title":       "Hoshi no Tabi",
		"description": "A <i>quiet</i> journey.<br>Across the stars.",
		"year":        "2015",
		"status":      "12 Volumes (Complete)",
		"url":         "https://www.mangaupdates.com/series/101",
		"genres":      []map[string]any{{"genre": "Adventure"}, {"genre": "Slice of Life"}},
		"authors":     []map[string]any{{"name": "Mori Kei", "type": "Author"}},
	}))
	series := seriesNamed(t, client, "Hoshi no Tabi")
	match(t, client, series)
	accepted, err := model.Query[models.MetadataCandidate]().WhereEq("external_id", "101").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From(fmt.Sprintf("/series/%d", series.ID)).Post(fmt.Sprintf("/candidates/%d/acceptance", accepted.ID), nil).AssertRedirectBack()

	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": "matched", "provider": "mangaupdates", "provider_id": "101", "year": 2015, "description": "A quiet journey.\nAcross the stars."})
	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": accepted.ID, "status": "accepted"})
	client.AssertDatabaseHas("metadata_candidates", db.Values{"external_id": "202", "status": "rejected"})
	client.AssertDatabaseHas("tags", db.Values{"name": "Slice of Life"})
	client.AssertDatabaseHas("creators", db.Values{"name": "Mori Kei"})
	client.AssertDatabaseHas("job_runs", db.Values{"kind": "accept", "status": "succeeded"})
}

func TestAutoLinkOnlyTakesAClearWinner(t *testing.T) {
	client, _ := tests.SignedIn(t)
	settings, err := models.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"auto_link": true, "auto_link_threshold": 0.95}); err != nil {
		t.Fatal(err)
	}
	http := httpclienttest.New(client).PreventStrayRequests()
	http.Respond("mangaupdates.test/v1/series/search", httpclienttest.NewSequence(
		searchResults(map[string]any{"series_id": 1, "title": "Clockwork Garden"}, map[string]any{"series_id": 2, "title": "Clockwork Gardens"}),
		searchResults(map[string]any{"series_id": 3, "title": "Paper Lanterns"}),
	))
	http.Respond("mangaupdates.test/v1/series/3", httpclienttest.JSON(map[string]any{"series_id": 3, "title": "Paper Lanterns"}))

	ambiguous := seriesNamed(t, client, "Clockwork Garden")
	match(t, client, ambiguous)
	clear := seriesNamed(t, client, "Paper Lanterns")
	match(t, client, clear)

	client.AssertDatabaseHas("series", db.Values{"id": ambiguous.ID, "match_state": "review"})
	client.AssertDatabaseHas("series", db.Values{"id": clear.ID, "match_state": "matched", "provider_id": "3"})
}

func TestRejectingTheLastCandidateLeavesTheSeriesUnmatched(t *testing.T) {
	client, _ := tests.SignedIn(t)
	http := httpclienttest.New(client).PreventStrayRequests()
	http.Respond("mangaupdates.test/v1/series/search", searchResults(map[string]any{"series_id": 9, "title": "Something Else"}))
	series := seriesNamed(t, client, "Paper Lanterns")
	match(t, client, series)
	candidate, err := model.Query[models.MetadataCandidate]().WhereEq("series_id", series.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/review").Post(fmt.Sprintf("/candidates/%d/rejection", candidate.ID), nil).AssertRedirect("/review")

	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": "no_match"})

	match(t, client, series)
	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": candidate.ID, "status": "rejected"})
}

func TestAProviderOutageFailsTheRunForRetry(t *testing.T) {
	client, _ := tests.SignedIn(t)
	httpclienttest.New(client).PreventStrayRequests().Respond("mangaupdates.test/*", httpclienttest.Status(503))
	series := seriesNamed(t, client, "Paper Lanterns")
	run, err := runs.Create(client.Context(), "match-series", "Match", series.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.MatchSeries{RunID: run.ID, SeriesID: series.ID})

	client.AssertDatabaseHas("job_runs", db.Values{"id": run.ID, "status": "queued", "attempts": 1})
	client.AssertDatabaseHas("job_attempts", db.Values{"job_run_id": run.ID, "status": "failed"})
	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": "unmatched"})
}

func TestReviewShowsThreeHighestCandidatesPerSeries(t *testing.T) {
	client, _ := tests.SignedIn(t)
	first := seriesNamed(t, client, "Paper Lanterns")
	second := seriesNamed(t, client, "Clockwork Garden")
	var candidates []models.MetadataCandidate
	for i, score := range []float64{0.2, 0.9, 0.6, 0.9, 0.8, 0.1} {
		candidate := models.MetadataCandidate{
			SeriesID: first.ID, Provider: "mangaupdates", ExternalID: fmt.Sprint(i),
			Title: fmt.Sprintf("Candidate %d", i), Confidence: score, Status: models.CandidatePending,
		}
		if err := model.Create(client.Context(), &candidate); err != nil {
			t.Fatal(err)
		}
		candidates = append(candidates, candidate)
	}
	other := models.MetadataCandidate{
		SeriesID: second.ID, Provider: "mangaupdates", ExternalID: "other",
		Title: "Other", Confidence: 1, Status: models.CandidatePending,
	}
	if err := model.Create(client.Context(), &other); err != nil {
		t.Fatal(err)
	}

	client.Get("/review").AssertOK().AssertInertia("Review/Index").
		AssertProp("groups.0.candidates.0.id", candidates[1].ID).
		AssertProp("groups.0.candidates.1.id", candidates[3].ID).
		AssertProp("groups.0.candidates.2.id", candidates[4].ID).
		AssertPropMissing("groups.0.candidates.3").
		AssertProp("groups.1.candidates.0.id", other.ID).
		AssertPropMissing("groups.1.candidates.1")

	client.AssertDatabaseCount("metadata_candidates", 7)
}
