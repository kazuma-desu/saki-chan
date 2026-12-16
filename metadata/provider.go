package metadata

import (
	"context"
	"errors"
	"slices"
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

type Provider interface {
	Name() string
	Label() string
	NeedsKey() bool
	NSFW() bool
	EnrichmentOnly() bool
	ConfigurableRole() bool
	Search(ctx context.Context, apiKey, query string) ([]Candidate, error)
	Details(ctx context.Context, apiKey, externalID string) (Details, error)
}

var ErrUnknownProvider = errors.New("unknown metadata provider")

var ErrProviderDisabled = errors.New("metadata provider is disabled")

type Registry struct {
	providers []Provider
}

func NewRegistry(providers ...Provider) *Registry {
	return &Registry{providers: providers}
}

func DefaultRegistry() *Registry {
	return NewRegistry(MangaUpdates{BaseURL: "https://api.mangaupdates.com/v1"})
}

func (r *Registry) All() []Provider { return slices.Clone(r.providers) }

func (r *Registry) Get(name string) (Provider, error) {
	for _, p := range r.providers {
		if p.Name() == name {
			return p, nil
		}
	}

	return nil, ErrUnknownProvider
}
