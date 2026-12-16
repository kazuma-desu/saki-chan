package metadata

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

type NHentai struct {
	BaseURL string
}

func (NHentai) Name() string           { return "nhentai" }
func (NHentai) Label() string          { return "nhentai" }
func (NHentai) NeedsKey() bool         { return true }
func (NHentai) NSFW() bool             { return true }
func (NHentai) EnrichmentOnly() bool   { return false }
func (NHentai) ConfigurableRole() bool { return true }

type nhTag struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type nhGallery struct {
	ID    int64 `json:"id"`
	Title struct {
		English  string `json:"english"`
		Japanese string `json:"japanese"`
		Pretty   string `json:"pretty"`
	} `json:"title"`
	Media struct {
		Path string `json:"path"`
	} `json:"thumbnail"`
	Scanlator string  `json:"scanlator"`
	Tags      []nhTag `json:"tags"`
}

type nhSearchGallery struct {
	ID            int64  `json:"id"`
	EnglishTitle  string `json:"english_title"`
	JapaneseTitle string `json:"japanese_title"`
	Thumbnail     string `json:"thumbnail"`
	Blacklisted   bool   `json:"blacklisted"`
}

type nhSearch struct {
	Result []nhSearchGallery `json:"result"`
}

type nhCDN struct {
	ThumbServers []string `json:"thumb_servers"`
}

var nhTitleID = regexp.MustCompile(`^([1-9][0-9]*)\s+-\s+.+$`)
var nhURLID = regexp.MustCompile(`(?i)^https?://(?:www\.)?nhentai\.net/g/([1-9][0-9]*)/?$`)

func (n NHentai) Search(ctx context.Context, apiKey, query string) ([]Candidate, error) {
	query = strings.TrimSpace(query)
	if match := nhTitleID.FindStringSubmatch(query); match != nil {
		return n.directCandidate(ctx, apiKey, match[1])
	}
	if match := nhURLID.FindStringSubmatch(query); match != nil {
		return n.directCandidate(ctx, apiKey, match[1])
	}

	res, err := n.client(apiKey).
		QueryParam("query", query).
		QueryParam("sort", "date").
		QueryParam("page", "1").
		Get(ctx, n.BaseURL+"/search")
	if err != nil {
		return nil, fmt.Errorf("nhentai search: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, fmt.Errorf("nhentai search: %w", err)
	}
	body, err := res.JSON[nhSearch]()
	if err != nil {
		return nil, fmt.Errorf("nhentai search: %w", err)
	}

	candidates := make([]Candidate, 0, 3)
	var cdn *nhCDN
	for _, record := range body.Result {
		if record.Blacklisted {
			continue
		}
		candidate, err := record.searchCandidate()
		if err != nil {
			return nil, fmt.Errorf("nhentai search: %w", err)
		}
		if path := record.Thumbnail; path != "" {
			if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
				parsed, err := url.Parse(path)
				if err != nil || parsed.Host == "" {
					return nil, fmt.Errorf("nhentai search: invalid thumbnail URL %q", path)
				}
				candidate.CoverURL = parsed.String()
			} else {
				if cdn == nil {
					cdn, err = n.cdn(ctx, apiKey)
					if err != nil {
						return nil, fmt.Errorf("nhentai search: %w", err)
					}
				}
				candidate.CoverURL, err = cdn.cover(path)
				if err != nil {
					return nil, fmt.Errorf("nhentai search: %w", err)
				}
			}
		}
		candidates = append(candidates, candidate)
		if len(candidates) == 3 {
			break
		}
	}

	return candidates, nil
}

func (n NHentai) Details(ctx context.Context, apiKey, externalID string) (Details, error) {
	id, err := strconv.ParseInt(externalID, 10, 64)
	if err != nil || id <= 0 {
		return Details{}, fmt.Errorf("nhentai: invalid gallery id %q", externalID)
	}

	res, err := n.client(apiKey).Get(ctx, n.BaseURL+"/galleries/"+externalID)
	if err != nil {
		return Details{}, fmt.Errorf("nhentai details: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return Details{}, fmt.Errorf("nhentai details: %w", err)
	}
	record, err := res.JSON[nhGallery]()
	if err != nil {
		return Details{}, fmt.Errorf("nhentai details: %w", err)
	}
	details, err := record.details()
	if err != nil {
		return Details{}, fmt.Errorf("nhentai details: %w", err)
	}
	if record.Media.Path != "" {
		cdn, err := n.cdn(ctx, apiKey)
		if err != nil {
			return Details{}, fmt.Errorf("nhentai details: %w", err)
		}
		details.CoverURL, err = cdn.cover(record.Media.Path)
		if err != nil {
			return Details{}, fmt.Errorf("nhentai details: %w", err)
		}
	}

	return details, nil
}

func (n NHentai) client(apiKey string) *httpclient.Client {
	return httpclient.Timeout(15*time.Second).
		AcceptJSON().
		Header("Authorization", "Key "+apiKey)
}

func (n NHentai) cdn(ctx context.Context, apiKey string) (*nhCDN, error) {
	res, err := n.client(apiKey).Get(ctx, n.BaseURL+"/cdn")
	if err != nil {
		return nil, fmt.Errorf("nhentai cdn: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, fmt.Errorf("nhentai cdn: %w", err)
	}
	cdn, err := res.JSON[nhCDN]()
	if err != nil {
		return nil, fmt.Errorf("nhentai cdn: %w", err)
	}

	return &cdn, nil
}

func (n NHentai) directCandidate(ctx context.Context, apiKey, id string) ([]Candidate, error) {
	details, err := n.Details(ctx, apiKey, id)
	if err != nil {
		return nil, err
	}

	return []Candidate{details.Candidate}, nil
}

func (r nhGallery) details() (Details, error) {
	if r.ID <= 0 {
		return Details{}, fmt.Errorf("invalid gallery id %d", r.ID)
	}

	title := r.Title.Pretty
	if title == "" {
		title = r.Title.English
	}
	d := Details{Candidate: Candidate{
		ExternalID: strconv.FormatInt(r.ID, 10),
		Title:      title,
		URL:        fmt.Sprintf("https://nhentai.net/g/%d/", r.ID),
	}}
	d.AltTitles = nhAltTitles(title, r.Title.English, r.Title.Japanese)
	for _, tag := range r.Tags {
		if tag.Name == "" {
			continue
		}
		d.Tags = append(d.Tags, tag.Type+":"+tag.Name)
		if tag.Type == "artist" || tag.Type == "group" {
			d.Creators = append(d.Creators, Person{Name: tag.Name, Role: tag.Type})
		}
	}
	if r.Scanlator != "" {
		d.Creators = append(d.Creators, Person{Name: r.Scanlator, Role: "scanlator"})
	}

	return d, nil
}

func (r nhSearchGallery) searchCandidate() (Candidate, error) {
	if r.ID <= 0 {
		return Candidate{}, fmt.Errorf("invalid gallery id %d", r.ID)
	}
	title := r.EnglishTitle
	if title == "" {
		title = r.JapaneseTitle
	}
	c := Candidate{
		ExternalID: strconv.FormatInt(r.ID, 10),
		Title:      title,
		AltTitles:  nhAltTitles(title, r.EnglishTitle, r.JapaneseTitle),
		URL:        fmt.Sprintf("https://nhentai.net/g/%d/", r.ID),
	}

	return c, nil
}

func nhAltTitles(title string, titles ...string) []string {
	var alt []string
	seen := map[string]bool{strings.ToLower(title): true}
	for _, candidate := range titles {
		key := strings.ToLower(candidate)
		if candidate != "" && !seen[key] {
			alt = append(alt, candidate)
			seen[key] = true
		}
	}

	return alt
}

func (c nhCDN) cover(path string) (string, error) {
	if len(c.ThumbServers) == 0 {
		return "", fmt.Errorf("no thumbnail server")
	}

	return nhServerURL(c.ThumbServers[0], path)
}

func nhServerURL(server, path string) (string, error) {
	parsed, err := url.Parse(server)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("invalid thumbnail server %q", server)
	}

	return strings.TrimRight(server, "/") + "/" + strings.TrimLeft(path, "/"), nil
}
