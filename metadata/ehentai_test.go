package metadata_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"app/metadata"
	"app/tests"
)

func TestEHentaiUsesGalleryURLAndPreservesJapaneseTitle(t *testing.T) {
	// Given
	client := tests.New(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Method string  `json:"method"`
			IDs    [][]any `json:"gidlist"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.Method != "gdata" || len(body.IDs) != 1 || body.IDs[0][0] != float64(2231376) || body.IDs[0][1] != "a7584a5932" {
			t.Errorf("request = %#v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"gmetadata":[{"gid":2231376,"token":"a7584a5932","title":"English &amp; title","title_jpn":"Japanese","category":"Doujinshi","thumb":"https://example.test/cover.jpg","uploader":"Uploader","tags":["artist:Creator","female:sample"]}]}`))
	}))
	defer server.Close()
	provider := metadata.EHentai{BaseURL: server.URL}

	// When
	found, err := provider.Search(client.Context(), "", "https://e-hentai.org/g/2231376/a7584a5932/")

	// Then
	if err != nil || len(found) != 1 {
		t.Fatalf("candidates=%v err=%v", found, err)
	}
	candidate := found[0]
	if candidate.Title != "English & title" || candidate.Type != "Doujinshi" || len(candidate.AltTitles) != 1 || candidate.AltTitles[0] != "Japanese" {
		t.Fatalf("candidate=%#v", candidate)
	}
	details, err := provider.Details(client.Context(), "", candidate.ExternalID)
	if err != nil {
		t.Fatal(err)
	}
	if len(details.Tags) != 2 || len(details.Creators) != 2 || details.Creators[0].Role != "artist" {
		t.Fatalf("details=%#v", details)
	}
}

func TestEHentaiDoesNotScrapePlainTitleSearches(t *testing.T) {
	// Given
	client := tests.New(t)
	provider := metadata.EHentai{}

	// When
	found, err := provider.Search(client.Context(), "", "Gallery title")

	// Then
	if err != nil || len(found) != 0 {
		t.Fatalf("candidates=%v err=%v", found, err)
	}
	if _, err := provider.Details(context.Background(), "", "2231376"); err == nil {
		t.Fatal("missing gallery token must be rejected")
	}
}
