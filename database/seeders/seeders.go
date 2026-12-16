package seeders

import (
	"context"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/accounts"
	"app/demo"
	"app/library"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "demo", Run: demoLibrary, WithoutEvents: true},
}

func demoLibrary(ctx context.Context) error {
	path := os.Getenv("DEMO_LIBRARY_PATH")
	if path == "" {
		path = "storage/app/demo-library"
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if err := demo.Build(root); err != nil {
		return err
	}

	if err := demoAdmin(ctx); err != nil {
		return err
	}
	settings, err := models.Settings(ctx)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &settings, db.Values{"onboarded_at": date.Now(ctx)}); err != nil {
		return err
	}

	lib, _, err := model.FirstOrCreate[models.Library](ctx, db.Values{"path": root}, db.Values{"name": "Demo library", "scan_interval": 0})
	if err != nil {
		return err
	}
	quiet := func(int, int, string) error { return nil }
	if _, err := library.Scan(ctx, &lib, quiet); err != nil {
		return err
	}
	if _, err := library.HashPending(ctx, &lib, quiet); err != nil {
		return err
	}

	return demoReading(ctx)
}

func demoAdmin(ctx context.Context) error {
	users, err := model.Query[models.User]().Count(ctx)
	if err != nil || users > 0 {
		return err
	}

	_, err = accounts.CreateAdmin(ctx, accounts.NewAdmin{
		Name: "Demo Admin", Email: "admin@example.com", Password: "password", PasswordConfirmation: "password",
	})

	return err
}

func demoReading(ctx context.Context) error {
	aki, _, err := model.FirstOrCreate[models.Profile](ctx, db.Values{"name": "Aki"}, db.Values{"color": "#f43f5e"})
	if err != nil {
		return err
	}
	if _, _, err := model.FirstOrCreate[models.Profile](ctx, db.Values{"name": "Mika"}, db.Values{"color": "#22c55e"}); err != nil {
		return err
	}

	hoshi, err := model.Query[models.Series]().WhereEq("key", "hoshi no tabi").First(ctx)
	if err != nil {
		return err
	}
	garden, err := model.Query[models.Series]().WhereEq("key", "clockwork garden").First(ctx)
	if err != nil {
		return err
	}

	first, err := model.Query[models.Release]().WhereEq("series_id", hoshi.ID).WhereEq("kind", "directory").First(ctx)
	if err != nil {
		return err
	}
	if _, _, err := model.UpdateOrCreate[models.ReadingProgress](ctx,
		db.Values{"profile_id": aki.ID, "release_id": first.ID},
		db.Values{"series_id": hoshi.ID, "page": 3, "page_count": first.PageCount, "completed": false},
	); err != nil {
		return err
	}
	if _, _, err := model.FirstOrCreate[models.Favorite](ctx, db.Values{"profile_id": aki.ID, "series_id": garden.ID}, nil); err != nil {
		return err
	}
	collection, _, err := model.FirstOrCreate[models.Collection](ctx, db.Values{"profile_id": aki.ID, "name": "Weekend reads"}, nil)
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "insert into collection_series (collection_id, series_id) values (?, ?), (?, ?) on conflict do nothing", collection.ID, hoshi.ID, collection.ID, garden.ID); err != nil {
		return err
	}

	return demoCandidate(ctx, garden)
}

func demoCandidate(ctx context.Context, series models.Series) error {
	_, _, err := model.FirstOrCreate[models.MetadataCandidate](ctx,
		db.Values{"series_id": series.ID, "provider": "demo", "external_id": "clockwork-garden"},
		db.Values{
			"title":      "Clockwork Garden",
			"year":       2018,
			"confidence": 0.82,
			"payload": db.NewJSON(models.CandidatePayload{
				AltTitles:   []string{"Tokei no Niwa"},
				Description: "A sample review candidate created by the demo seeder. Accepting it needs a provider named \"demo\", so reject it to see the queue empty out.",
				Type:        "Manga",
			}),
		},
	)
	if err != nil {
		return err
	}

	return model.Update(ctx, &series, db.Values{"match_state": models.InReview})
}
