package metadata

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

type MangaUpdates struct {
	BaseURL string
}

func (MangaUpdates) Name() string           { return "mangaupdates" }
func (MangaUpdates) Label() string          { return "MangaUpdates" }
func (MangaUpdates) NeedsKey() bool         { return false }
func (MangaUpdates) NSFW() bool             { return false }
func (MangaUpdates) EnrichmentOnly() bool   { return false }
func (MangaUpdates) ConfigurableRole() bool { return false }

type muImage struct {
	URL struct {
		Original string `json:"original"`
	} `json:"url"`
}

type muRecord struct {
	SeriesID    int64    `json:"series_id"`
	Title       string   `json:"title"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Year        flexYear `json:"year"`
	Image       muImage  `json:"image"`
	Status      string   `json:"status"`
	Associated  []struct {
		Title string `json:"title"`
	} `json:"associated"`
	Genres []struct {
		Genre string `json:"genre"`
	} `json:"genres"`
	Categories []struct {
		Category string `json:"category"`
		Votes    int    `json:"votes"`
	} `json:"categories"`
	Authors []struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"authors"`
}

type muSearch struct {
	Results []struct {
		Record   muRecord `json:"record"`
		HitTitle string   `json:"hit_title"`
	} `json:"results"`
}

func (m MangaUpdates) Search(ctx context.Context, apiKey, query string) ([]Candidate, error) {
	res, err := m.client(apiKey).
		JSON(map[string]any{"search": query, "perpage": 10}).
		Post(ctx, m.BaseURL+"/series/search")
	if err != nil {
		return nil, fmt.Errorf("mangaupdates search: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, fmt.Errorf("mangaupdates search: %w", err)
	}
	body, err := res.JSON[muSearch]()
	if err != nil {
		return nil, fmt.Errorf("mangaupdates search: %w", err)
	}

	candidates := make([]Candidate, 0, len(body.Results))
	for _, hit := range body.Results {
		c := hit.Record.candidate()
		if hit.HitTitle != "" && !strings.EqualFold(hit.HitTitle, c.Title) {
			c.AltTitles = append(c.AltTitles, hit.HitTitle)
		}
		candidates = append(candidates, c)
	}

	return candidates, nil
}

func (m MangaUpdates) Details(ctx context.Context, apiKey, externalID string) (Details, error) {
	if _, err := strconv.ParseInt(externalID, 10, 64); err != nil {
		return Details{}, fmt.Errorf("mangaupdates: invalid series id %q", externalID)
	}

	res, err := m.client(apiKey).Get(ctx, m.BaseURL+"/series/"+externalID)
	if err != nil {
		return Details{}, fmt.Errorf("mangaupdates details: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return Details{}, fmt.Errorf("mangaupdates details: %w", err)
	}
	record, err := res.JSON[muRecord]()
	if err != nil {
		return Details{}, fmt.Errorf("mangaupdates details: %w", err)
	}

	d := Details{Candidate: record.candidate(), Status: plainText(record.Status)}
	for _, g := range record.Genres {
		d.Tags = append(d.Tags, g.Genre)
	}
	for _, c := range record.Categories {
		if c.Votes >= 2 && len(d.Tags) < 30 {
			d.Tags = append(d.Tags, c.Category)
		}
	}
	for _, a := range record.Authors {
		d.Creators = append(d.Creators, Person{Name: a.Name, Role: strings.ToLower(a.Type)})
	}

	return d, nil
}

func (m MangaUpdates) client(apiKey string) *httpclient.Client {
	c := httpclient.Timeout(15 * time.Second).AcceptJSON()
	if apiKey != "" {
		c = c.Token(apiKey)
	}

	return c
}

func (r muRecord) candidate() Candidate {
	c := Candidate{
		ExternalID:  strconv.FormatInt(r.SeriesID, 10),
		Title:       html.UnescapeString(r.Title),
		Year:        int(r.Year),
		Type:        r.Type,
		Description: plainText(r.Description),
		URL:         r.URL,
		CoverURL:    r.Image.URL.Original,
	}
	for _, a := range r.Associated {
		c.AltTitles = append(c.AltTitles, html.UnescapeString(a.Title))
	}

	return c
}

// MangaUpdates sends year as a string ("2005") but sometimes empty or numeric...
type flexYear int

func (y *flexYear) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		*y = 0
		return nil
	}
	*y = flexYear(n)

	return nil
}

var tags = regexp.MustCompile(`<[^>]*>`)

func plainText(s string) string {
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<BR>", "\n")

	return strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(s, "")))
}
