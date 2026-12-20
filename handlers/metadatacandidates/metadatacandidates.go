package metadatacandidates

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/metadata"
	"app/models"
	"app/services"
)

type Lookup struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
}

func (f *Lookup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Provider, rule.Required, rule.In("mangaupdates", "comicinfo")),
		rule.Field(&f.ExternalID, rule.Max(19)),
	)
}

func Store(r *web.Request) *web.Response {
	series, err := model.FromRoute[models.Series](r, "series")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Lookup]()
	if err != nil {
		return web.Fail(err)
	}
	provider, err := services.From(r).Metadata.Get(form.Provider)
	if err != nil {
		return web.Invalid("provider", "This provider is unavailable.")
	}
	var details metadata.Details
	if form.Provider == "comicinfo" {
		details, err = metadata.LocalDetails(r, series.ID)
	} else {
		details, err = metadata.LookupID(r, provider, form.ExternalID)
	}
	if err == nil {
		err = metadata.Suggest(r, &series, details, provider.Name())
	}
	switch {
	case errors.Is(err, metadata.ErrProviderDisabled):
		return web.Invalid("provider", "Enable this provider in Settings first.")
	case errors.Is(err, metadata.ErrLookup):
		if form.Provider == "comicinfo" {
			return web.Invalid("provider", "No valid ComicInfo.xml found for this series.")
		}
		return web.Invalid("external_id", "Check the numeric MangaUpdates series ID or try again later.")
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Candidate added to Review. Accept it there to link the series.")
	return web.Back()
}
