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
		Metadata: metadata.NewRegistry(metadata.MangaUpdates{
			BaseURL: env.String("MANGAUPDATES_URL", "https://api.mangaupdates.com/v1"),
		}, metadata.ComicInfo{}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
