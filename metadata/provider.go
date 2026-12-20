package metadata

import (
	"context"
	"errors"
)

type Candidate struct {
	ExternalID  string
	Title       string
	AltTitles   []string
	Year        int
	Type        string
	Description string
	URL         string
	CoverURL    string
}

type Person struct {
	Name string
	Role string
}

type Details struct {
	Candidate
	Status   string
	Tags     []string
	Creators []Person
}

type Source interface {
	Name() string
	Label() string
	NeedsKey() bool
	NSFW() bool
	EnrichmentOnly() bool
	ConfigurableRole() bool
	Details(ctx context.Context, apiKey, externalID string) (Details, error)
}

type Provider interface {
	Source
	Search(ctx context.Context, apiKey, query string) ([]Candidate, error)
}

var ErrUnknownProvider = errors.New("unknown metadata provider")

var ErrProviderDisabled = errors.New("metadata provider is disabled")

type Registry struct {
	providers []Source
}

func NewRegistry(providers ...Source) *Registry {
	return &Registry{providers: providers}
}

func DefaultRegistry() *Registry {
	return NewRegistry(MangaUpdates{BaseURL: "https://api.mangaupdates.com/v1"}, ComicInfo{})
}

// All lists providers for background title searches and their settings.
// Sidecars are requested explicitly for a single series, never by title.
func (r *Registry) All() []Provider {
	var providers []Provider
	for _, source := range r.providers {
		if p, ok := source.(Provider); ok {
			providers = append(providers, p)
		}
	}
	return providers
}

func (r *Registry) Get(name string) (Source, error) {
	for _, p := range r.providers {
		if p.Name() == name {
			return p, nil
		}
	}

	return nil, ErrUnknownProvider
}
