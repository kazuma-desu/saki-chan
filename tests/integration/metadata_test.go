package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
	"app/runs"
	"app/tests"
)

func TestPostgresMetadataFlowUsesProviderWireContract(t *testing.T) {
	// Given
	searches := make(chan string, 1)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/series/search":
			var request struct {
				Search string `json:"search"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			searches <- request.Search
			_, _ = fmt.Fprint(w, `{"results":[{"record":{"series_id":101,"title":"Hoshi no Tabi","year":"2015","type":"Manga"},"hit_title":"Hoshi no Tabi"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/series/101":
			_, _ = fmt.Fprint(w, `{"series_id":101,"title":"Hoshi no Tabi","description":"A <i>quiet</i> journey.","year":"2015","status":"Complete","genres":[{"genre":"Adventure"}],"authors":[{"name":"Mori Kei","type":"Author"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()

	client, _ := tests.SignedIn(t, laraveltest.Env(map[string]string{
		"DATABASE_URL":     databaseURL,
		"MANGAUPDATES_URL": provider.URL,
	}))
	series := scannedSeries(t, client, "Hoshi no Tabi")
	match, err := runs.Create(client.Context(), "match-series", "Match", series.ID)
	if err != nil {
		t.Fatal(err)
	}

	// When
	client.Attempt(jobs.MatchSeries{RunID: match.ID, SeriesID: series.ID}).AssertSucceeded()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	select {
	case query := <-searches:
		if query != series.Title {
			t.Fatalf("search query=%q", query)
		}
	case <-ctx.Done():
		t.Fatal("provider did not receive search request")
	}

	candidate, err := model.Query[models.MetadataCandidate]().
		WhereEq("series_id", series.ID).
		WhereEq("external_id", "101").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	accept, err := runs.Create(client.Context(), "accept", "Accept", candidate.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.AcceptCandidate{RunID: accept.ID, CandidateID: candidate.ID}).AssertSucceeded()

	// Then
	client.AssertDatabaseHas("series", db.Values{
		"id":          series.ID,
		"match_state": models.Matched,
		"provider":    "mangaupdates",
		"provider_id": "101",
		"year":        2015,
	})
	client.AssertDatabaseHas("metadata_candidates", db.Values{"id": candidate.ID, "status": models.CandidateAccepted})
	client.AssertDatabaseHas("tags", db.Values{"name": "Adventure"})
	client.AssertDatabaseHas("creators", db.Values{"name": "Mori Kei"})
}

func TestPostgresMetadataFailureRecordsRetryableAttempt(t *testing.T) {
	// Given
	requested := make(chan struct{}, 1)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requested <- struct{}{}
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer provider.Close()

	client, _ := tests.SignedIn(t, laraveltest.Env(map[string]string{
		"DATABASE_URL":     databaseURL,
		"MANGAUPDATES_URL": provider.URL,
	}))
	series := scannedSeries(t, client, "Paper Lanterns")
	run, err := runs.Create(client.Context(), "match-series", "Match", series.ID)
	if err != nil {
		t.Fatal(err)
	}

	// When
	client.Attempt(jobs.MatchSeries{RunID: run.ID, SeriesID: series.ID})

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	select {
	case <-requested:
	case <-ctx.Done():
		t.Fatal("provider did not receive failed request")
	}

	// Then
	client.AssertDatabaseHas("job_runs", db.Values{"id": run.ID, "status": models.RunQueued, "attempts": 1})
	client.AssertDatabaseHas("job_attempts", db.Values{"job_run_id": run.ID, "status": "failed"})
	client.AssertDatabaseMissing("metadata_candidates", db.Values{"series_id": series.ID})
	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": models.Unmatched})
}

func scannedSeries(t *testing.T, client *laraveltest.Client, title string) models.Series {
	t.Helper()
	lib := tests.Library(t, client, map[string][]byte{
		title + " v01.cbz": tests.CBZ(t, map[string][]byte{"1.png": []byte(title)}),
	})
	tests.Scan(t, client, &lib)

	series, err := model.Query[models.Series]().WhereEq("title", title).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return series
}
