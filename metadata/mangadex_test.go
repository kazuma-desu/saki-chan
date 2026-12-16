package metadata_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"app/metadata"
	"app/tests"
)

type MangaDex = metadata.MangaDex

const mdTestID = "a1c7c817-4e59-43b7-9365-09675a149a6f"

func TestMangaDexSearchUsesAdultFiltersAndMapsLocalizedFields(t *testing.T) {
	// Given
	client := tests.New(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.URL.Path != "/manga" || query.Get("title") != "adult title" ||
			!reflect.DeepEqual(query["includes[]"], []string{"author"}) ||
			!reflect.DeepEqual(query["contentRating[]"], []string{"erotica", "pornographic"}) ||
			query.Get("limit") != "10" {
			t.Errorf("unexpected request: %s", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{
			"id":"a1c7c817-4e59-43b7-9365-09675a149a6f",
			"attributes":{
				"title":{"en":"English Title","ja":"Japanese Title"},
				"altTitles":[{"ja":"Other Japanese"},{"fr":"French Title"}],
				"description":{"en":"Description"},
				"year":2024
			}
		}]}`))
	}))
	defer server.Close()

	// When
	got, err := (MangaDex{BaseURL: server.URL}).Search(client.Context(), "", "adult title")

	// Then
	if err != nil {
		t.Fatal(err)
	}
	want := []metadata.Candidate{{
		ExternalID:  mdTestID,
		Title:       "English Title",
		AltTitles:   []string{"Other Japanese", "French Title"},
		Year:        2024,
		Description: "Description",
		URL:         "https://mangadex.org/title/" + mdTestID,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("candidates = %#v, want %#v", got, want)
	}
}

func TestMangaDexDetailsMapsTagsCreatorsYearAndStatus(t *testing.T) {
	// Given
	client := tests.New(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/manga/"+mdTestID || !reflect.DeepEqual(r.URL.Query()["includes[]"], []string{"author"}) {
			t.Errorf("unexpected request: %s", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{
			"id":"a1c7c817-4e59-43b7-9365-09675a149a6f",
			"attributes":{
				"title":{"ja":"日本語"},"altTitles":[],"description":{},"year":0,"status":"ongoing",
				"tags":[{"attributes":{"name":{"en":"Romance"}}},{"attributes":{"name":{"ja":"无语"}}}]
			},
			"relationships":[
				{"type":"author","attributes":{"name":"Writer"}},
				{"type":"artist","attributes":{"name":"Illustrator"}},
				{"type":"cover_art","attributes":{}}
			]
		}}`))
	}))
	defer server.Close()

	// When
	got, err := (MangaDex{BaseURL: server.URL}).Details(client.Context(), "", mdTestID)

	// Then
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "日本語" || got.Year != 0 || got.Status != "ongoing" {
		t.Fatalf("details = %#v", got)
	}
	if !reflect.DeepEqual(got.Tags, []string{"Romance"}) {
		t.Fatalf("tags = %#v", got.Tags)
	}
	wantCreators := []metadata.Person{{Name: "Writer", Role: "author"}, {Name: "Illustrator", Role: "artist"}}
	if !reflect.DeepEqual(got.Creators, wantCreators) {
		t.Fatalf("creators = %#v, want %#v", got.Creators, wantCreators)
	}
}

func TestMangaDexRejectsHTTPAndMalformedResponses(t *testing.T) {
	testCases := []struct {
		name   string
		path   string
		status int
		body   string
	}{
		{name: "search HTTP error", path: "/manga", status: http.StatusTooManyRequests, body: `{}`},
		{name: "search invalid JSON", path: "/manga", body: `not-json`},
		{name: "search invalid UUID", path: "/manga", body: `{"data":[{"id":"bad","attributes":{"title":{"en":"Title"}}}]}`},
		{name: "details HTTP error", path: "/manga/" + mdTestID, status: http.StatusNotFound, body: `{}`},
		{name: "details invalid JSON", path: "/manga/" + mdTestID, body: `not-json`},
		{name: "details missing title", path: "/manga/" + mdTestID, body: `{"data":{"id":"` + mdTestID + `","attributes":{}}}`},
	}
	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			// Given
			client := tests.New(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			provider := MangaDex{BaseURL: server.URL}

			// When
			var err error
			if tt.path == "/manga" {
				_, err = provider.Search(client.Context(), "", "title")
			} else {
				_, err = provider.Details(client.Context(), "", mdTestID)
			}

			// Then
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestMangaDexRejectsInvalidExternalID(t *testing.T) {
	// When
	_, err := (MangaDex{}).Details(context.Background(), "", "not-a-uuid")

	// Then
	if err == nil {
		t.Fatal("expected an error")
	}
}
