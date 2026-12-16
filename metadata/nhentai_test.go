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

type Candidate = metadata.Candidate
type Details = metadata.Details
type NHentai = metadata.NHentai
type Person = metadata.Person

func TestNHentaiDetailsMapsGalleryFields(t *testing.T) {
	// Given
	client := tests.New(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Key secret" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v2/cdn" {
			_, _ = w.Write([]byte(`{"thumb_servers":["https://t.example.test"]}`))
			return
		}
		if r.URL.Path != "/api/v2/galleries/123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{
			"id":123,
			"title":{"english":"English Name","japanese":"Japanese Name","pretty":"Pretty Name"},
			"thumbnail":{"path":"/galleries/123/thumb.jpg"},
			"scanlator":"Scan Team",
			"upload_date":946684800,
			"tags":[{"type":"artist","name":"Artist"},{"type":"group","name":"Group"},{"type":"language","name":"english"}]
		}`))
	}))
	defer server.Close()

	// When
	got, err := (NHentai{BaseURL: server.URL + "/api/v2"}).Details(client.Context(), "secret", "123")

	// Then
	if err != nil {
		t.Fatal(err)
	}
	want := Details{
		Candidate: Candidate{
			ExternalID: "123",
			Title:      "Pretty Name",
			AltTitles:  []string{"English Name", "Japanese Name"},
			URL:        "https://nhentai.net/g/123/",
			CoverURL:   "https://t.example.test/galleries/123/thumb.jpg",
		},
		Tags: []string{"artist:Artist", "group:Group", "language:english"},
		Creators: []Person{
			{Name: "Artist", Role: "artist"},
			{Name: "Group", Role: "group"},
			{Name: "Scan Team", Role: "scanlator"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("details = %#v, want %#v", got, want)
	}
}

func TestNHentaiSearchRoutesDirectTitlesAndURLsToDetails(t *testing.T) {
	for _, query := range []string{"123 - Gallery Name", "https://nhentai.net/g/123/"} {
		t.Run(query, func(t *testing.T) {
			// Given
			client := tests.New(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v2/galleries/123" {
					t.Errorf("path = %q", r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":123,"title":{"english":"English","pretty":"Pretty"}}`))
			}))
			defer server.Close()

			// When
			got, err := (NHentai{BaseURL: server.URL + "/api/v2"}).Search(client.Context(), "key", query)

			// Then
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].ExternalID != "123" || got[0].Title != "Pretty" {
				t.Fatalf("candidates = %#v", got)
			}
		})
	}
}

func TestNHentaiSearchFiltersBlacklistedWithoutDroppingRankedCandidates(t *testing.T) {
	// Given
	client := tests.New(t)
	cdnCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/cdn" {
			cdnCalls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"thumb_servers":["https://t.example.test"]}`))
			return
		}
		if r.URL.Path != "/api/v2/search" || r.URL.Query().Get("query") != "gallery name" ||
			r.URL.Query().Get("sort") != "date" || r.URL.Query().Get("page") != "1" ||
			r.Header.Get("Authorization") != "Key secret" {
			t.Errorf("unexpected request: %s, authorization %q", r.URL.String(), r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":[
			{"id":1,"english_title":"One","japanese_title":"Ichi","thumbnail":"/galleries/1/thumb.jpg"},
			{"id":2,"english_title":"Hidden","blacklisted":true},
			{"id":3,"english_title":"Three"},
			{"id":4,"english_title":"Four"},
			{"id":5,"english_title":"Five"}
		]}`))
	}))
	defer server.Close()

	// When
	got, err := (NHentai{BaseURL: server.URL + "/api/v2"}).Search(client.Context(), "secret", "gallery name")

	// Then
	if err != nil {
		t.Fatal(err)
	}
	want := []Candidate{
		{ExternalID: "1", Title: "One", AltTitles: []string{"Ichi"}, URL: "https://nhentai.net/g/1/", CoverURL: "https://t.example.test/galleries/1/thumb.jpg"},
		{ExternalID: "3", Title: "Three", URL: "https://nhentai.net/g/3/"},
		{ExternalID: "4", Title: "Four", URL: "https://nhentai.net/g/4/"},
		{ExternalID: "5", Title: "Five", URL: "https://nhentai.net/g/5/"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("candidates = %#v, want %#v", got, want)
	}
	if cdnCalls != 1 {
		t.Fatalf("CDN requests = %d, want 1", cdnCalls)
	}
}

func TestNHentaiRejectsHTTPAndMalformedResponses(t *testing.T) {
	testCases := []struct {
		name   string
		path   string
		status int
		body   string
	}{
		{name: "search HTTP error", path: "/search", status: http.StatusForbidden, body: `{}`},
		{name: "search invalid JSON", path: "/search", body: `not-json`},
		{name: "search invalid ID", path: "/search", body: `{"result":[{"id":0}]}`},
		{name: "details HTTP error", path: "/galleries/123", status: http.StatusNotFound, body: `{}`},
		{name: "details invalid JSON", path: "/galleries/123", body: `not-json`},
		{name: "details invalid ID", path: "/galleries/123", body: `{"id":-1}`},
		{name: "details invalid server", path: "/galleries/123", body: `{"id":123,"thumbnail":{"path":"/thumb.jpg"}}`},
	}
	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			// Given
			client := tests.New(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				if r.URL.Path == "/cdn" {
					_, _ = w.Write([]byte(`{"thumb_servers":["://bad"]}`))
					return
				}
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			provider := NHentai{BaseURL: server.URL}

			// When
			var err error
			if tt.path == "/search" {
				_, err = provider.Search(client.Context(), "key", "title")
			} else {
				_, err = provider.Details(client.Context(), "key", "123")
			}

			// Then
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestNHentaiRejectsNonpositiveExternalIDs(t *testing.T) {
	for _, id := range []string{"0", "-1", "abc"} {
		t.Run(id, func(t *testing.T) {
			// When
			_, err := (NHentai{}).Details(context.Background(), "key", id)

			// Then
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
