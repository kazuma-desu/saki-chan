package metadata

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

type ProviderSummary struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	NeedsKey bool   `json:"needs_key"`
	Enabled  bool   `json:"enabled"`
	HasKey   bool   `json:"has_key"`
}

func Summaries(ctx context.Context, registry *Registry) ([]ProviderSummary, error) {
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
		s := ProviderSummary{Name: p.Name(), Label: p.Label(), NeedsKey: p.NeedsKey(), Enabled: true}
		if c, ok := byName[p.Name()]; ok {
			s.Enabled, s.HasKey = c.Enabled, c.Key() != ""
		}
		summaries = append(summaries, s)
	}

	return summaries, nil
}
