package metadata

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

// EHentai enriches from existing gallery URLs; its API has no title search.
type EHentai struct {
	BaseURL string
}

func (EHentai) Name() string           { return "e-hentai" }
func (EHentai) Label() string          { return "E-Hentai" }
func (EHentai) NeedsKey() bool         { return false }
func (EHentai) NSFW() bool             { return true }
func (EHentai) EnrichmentOnly() bool   { return true }
func (EHentai) ConfigurableRole() bool { return false }

var ehGalleryURL = regexp.MustCompile(`(?i)^https?://(?:www\.)?e-hentai\.org/g/([1-9][0-9]*)/([a-f0-9]+)/?$`)
var ehGalleryID = regexp.MustCompile(`^([1-9][0-9]*):([a-f0-9]+)$`)

func (e EHentai) Search(ctx context.Context, apiKey, query string) ([]Candidate, error) {
	match := ehGalleryURL.FindStringSubmatch(strings.TrimSpace(query))
	if match == nil {
		return nil, nil
	}
	details, err := e.Details(ctx, apiKey, match[1]+":"+match[2])
	if err != nil {
		return nil, err
	}
	return []Candidate{details.Candidate}, nil
}

func (e EHentai) Details(ctx context.Context, apiKey, externalID string) (Details, error) {
	match := ehGalleryID.FindStringSubmatch(externalID)
	if match == nil {
		return Details{}, fmt.Errorf("e-hentai: invalid gallery ID and token %q", externalID)
	}
	gid, _ := strconv.ParseInt(match[1], 10, 64)
	res, err := httpclient.Timeout(15*time.Second).AcceptJSON().
		JSON(map[string]any{"method": "gdata", "gidlist": [][]any{{gid, match[2]}}, "namespace": 1}).
		Post(ctx, e.BaseURL)
	if err != nil {
		return Details{}, fmt.Errorf("e-hentai details: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return Details{}, fmt.Errorf("e-hentai details: %w", err)
	}
	body, err := res.JSON[struct {
		Galleries []struct {
			ID       int64    `json:"gid"`
			Token    string   `json:"token"`
			Title    string   `json:"title"`
			Japanese string   `json:"title_jpn"`
			Category string   `json:"category"`
			CoverURL string   `json:"thumb"`
			Uploader string   `json:"uploader"`
			Tags     []string `json:"tags"`
			Error    string   `json:"error"`
		} `json:"gmetadata"`
	}]()
	if err != nil {
		return Details{}, fmt.Errorf("e-hentai details: %w", err)
	}
	if len(body.Galleries) != 1 || body.Galleries[0].Error != "" || body.Galleries[0].ID != gid || !strings.EqualFold(body.Galleries[0].Token, match[2]) {
		return Details{}, fmt.Errorf("e-hentai details: gallery %s was not returned", externalID)
	}
	gallery := body.Galleries[0]
	details := Details{Candidate: Candidate{
		ExternalID: externalID,
		Title:      plainText(gallery.Title),
		AltTitles:  nhAltTitles(plainText(gallery.Title), plainText(gallery.Japanese)),
		Type:       gallery.Category,
		URL:        fmt.Sprintf("https://e-hentai.org/g/%d/%s/", gid, gallery.Token),
		CoverURL:   gallery.CoverURL,
	}, Tags: gallery.Tags}
	for _, tag := range gallery.Tags {
		kind, name, found := strings.Cut(tag, ":")
		if found && (kind == "artist" || kind == "group") {
			details.Creators = append(details.Creators, Person{Name: name, Role: kind})
		}
	}
	if gallery.Uploader != "" {
		details.Creators = append(details.Creators, Person{Name: gallery.Uploader, Role: "uploader"})
	}
	return details, nil
}
