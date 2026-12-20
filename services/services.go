package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/metadata"
)

type Services struct {
	Metadata *metadata.Registry
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Metadata: metadata.NewRegistry(
			metadata.ComicInfo{},
			metadata.MangaUpdates{BaseURL: env.String("MANGAUPDATES_URL", "https://api.mangaupdates.com/v1")},
			metadata.MangaDex{BaseURL: env.String("MANGADEX_URL", "https://api.mangadex.org")},
			metadata.NHentai{BaseURL: env.String("NHENTAI_URL", "https://nhentai.net/api/v2")},
			metadata.EHentai{BaseURL: env.String("EHENTAI_URL", "https://api.e-hentai.org/api.php")},
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
