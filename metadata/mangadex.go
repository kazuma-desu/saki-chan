package metadata

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

type MangaDex struct {
	BaseURL string
}

func (MangaDex) Name() string           { return "mangadex-adult" }
func (MangaDex) Label() string          { return "MangaDex (Adult)" }
func (MangaDex) NeedsKey() bool         { return false }
func (MangaDex) NSFW() bool             { return true }
func (MangaDex) EnrichmentOnly() bool   { return false }
func (MangaDex) ConfigurableRole() bool { return false }

type mdManga struct {
	ID         string `json:"id"`
	Attributes struct {
		Title       map[string]string   `json:"title"`
		AltTitles   []map[string]string `json:"altTitles"`
		Description map[string]string   `json:"description"`
		Year        int                 `json:"year"`
		Status      string              `json:"status"`
		Tags        []struct {
			Attributes struct {
				Name map[string]string `json:"name"`
			} `json:"attributes"`
		} `json:"tags"`
	} `json:"attributes"`
	Relationships []struct {
		Type       string `json:"type"`
		Attributes struct {
			Name string `json:"name"`
		} `json:"attributes"`
	} `json:"relationships"`
}

type mdSearch struct {
	Data []mdManga `json:"data"`
}

type mdDetails struct {
	Data mdManga `json:"data"`
}

var mdUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (m MangaDex) Search(ctx context.Context, apiKey, query string) ([]Candidate, error) {
	res, err := m.client().
		QueryParam("title", query).
		QueryParam("includes[]", "author").
		QueryParam("contentRating[]", "erotica").
		QueryParam("contentRating[]", "pornographic").
		QueryParam("limit", "10").
		Get(ctx, m.BaseURL+"/manga")
	if err != nil {
		return nil, fmt.Errorf("mangadex search: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, fmt.Errorf("mangadex search: %w", err)
	}
	body, err := res.JSON[mdSearch]()
	if err != nil {
		return nil, fmt.Errorf("mangadex search: %w", err)
	}

	candidates := make([]Candidate, 0, len(body.Data))
	for _, record := range body.Data {
		candidate, err := record.candidate()
		if err != nil {
			return nil, fmt.Errorf("mangadex search: %w", err)
		}
		candidates = append(candidates, candidate)
	}

	return candidates, nil
}

func (m MangaDex) Details(ctx context.Context, apiKey, externalID string) (Details, error) {
	if !validMangaDexID(externalID) {
		return Details{}, fmt.Errorf("mangadex: invalid manga id %q", externalID)
	}

	res, err := m.client().
		QueryParam("includes[]", "author").
		Get(ctx, m.BaseURL+"/manga/"+externalID)
	if err != nil {
		return Details{}, fmt.Errorf("mangadex details: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return Details{}, fmt.Errorf("mangadex details: %w", err)
	}
	body, err := res.JSON[mdDetails]()
	if err != nil {
		return Details{}, fmt.Errorf("mangadex details: %w", err)
	}
	candidate, err := body.Data.candidate()
	if err != nil {
		return Details{}, fmt.Errorf("mangadex details: %w", err)
	}
	d := Details{Candidate: candidate, Status: plainText(body.Data.Attributes.Status)}
	for _, tag := range body.Data.Attributes.Tags {
		if name := tag.Attributes.Name["en"]; name != "" {
			d.Tags = append(d.Tags, name)
		}
	}
	for _, relationship := range body.Data.Relationships {
		if relationship.Type != "author" && relationship.Type != "artist" {
			continue
		}
		if relationship.Attributes.Name != "" {
			d.Creators = append(d.Creators, Person{Name: relationship.Attributes.Name, Role: relationship.Type})
		}
	}

	return d, nil
}

func (MangaDex) client() *httpclient.Client {
	return httpclient.Timeout(15 * time.Second).AcceptJSON()
}

func (r mdManga) candidate() (Candidate, error) {
	if !validMangaDexID(r.ID) {
		return Candidate{}, fmt.Errorf("invalid manga id %q", r.ID)
	}
	title := mdPreferredTitle(r.Attributes.Title)
	if title == "" {
		return Candidate{}, fmt.Errorf("manga %s has no title", r.ID)
	}

	c := Candidate{
		ExternalID:  r.ID,
		Title:       title,
		Description: r.Attributes.Description["en"],
		Year:        r.Attributes.Year,
		URL:         "https://mangadex.org/title/" + r.ID,
	}
	seen := map[string]bool{strings.ToLower(c.Title): true}
	for _, localized := range r.Attributes.AltTitles {
		for _, title := range localized {
			key := strings.ToLower(title)
			if title != "" && !seen[key] {
				c.AltTitles = append(c.AltTitles, title)
				seen[key] = true
			}
		}
	}

	return c, nil
}

func mdPreferredTitle(titles map[string]string) string {
	for _, locale := range []string{"en", "ja", "ja-ro"} {
		if title := titles[locale]; title != "" {
			return title
		}
	}
	locales := make([]string, 0, len(titles))
	for locale := range titles {
		locales = append(locales, locale)
	}
	slices.Sort(locales)
	for _, locale := range locales {
		if title := titles[locale]; title != "" {
			return title
		}
	}

	return ""
}

func validMangaDexID(id string) bool {
	return mdUUID.MatchString(id)
}
