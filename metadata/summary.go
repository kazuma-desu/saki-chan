package metadata

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

type ProviderSummary struct {
	Name             string `json:"name"`
	Label            string `json:"label"`
	NeedsKey         bool   `json:"needs_key"`
	Enabled          bool   `json:"enabled"`
	HasKey           bool   `json:"has_key"`
	NSFW             bool   `json:"nsfw"`
	EnrichmentOnly   bool   `json:"enrichment_only"`
	ConfigurableRole bool   `json:"configurable_role"`
	Mode             string `json:"mode"`
}

func VisibleNames(ctx context.Context, registry *Registry) ([]string, error) {
	settings, err := models.Settings(ctx)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, provider := range registry.providers {
		if !provider.NSFW() || settings.NSFWEnabled {
			names = append(names, provider.Name())
		}
	}
	return names, nil
}

func Summaries(ctx context.Context, registry *Registry) ([]ProviderSummary, error) {
	settings, err := models.Settings(ctx)
	if err != nil {
		return nil, err
	}
	creds, err := model.Query[models.ProviderCredential]().Get(ctx)
	if err != nil {
		return nil, err
	}
	byName := map[string]models.ProviderCredential{}
	for _, c := range creds {
		byName[c.Provider] = c
	}

	summaries := []ProviderSummary{}
	for _, p := range registry.All() {
		if p.NSFW() && !settings.NSFWEnabled {
			continue
		}
		s := ProviderSummary{Name: p.Name(), Label: p.Label(), NeedsKey: p.NeedsKey(), Enabled: true, NSFW: p.NSFW(), EnrichmentOnly: p.EnrichmentOnly(), ConfigurableRole: p.ConfigurableRole()}
		if c, ok := byName[p.Name()]; ok {
			s.Enabled, s.HasKey = c.Enabled, c.Key() != ""
		}
		role, err := Role(ctx, p)
		if err != nil {
			return nil, err
		}
		if role != "" {
			s.Mode = role
		}
		summaries = append(summaries, s)
	}

	return summaries, nil
}
