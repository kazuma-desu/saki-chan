package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReadingTables(ctx context.Context) error {
	steps := []func(context.Context) error{
		func(ctx context.Context) error {
			return schema.Create(ctx, "profiles", func(table *schema.Blueprint) {
				table.ID()
				table.String("name").Unique()
				table.String("color").Default("#6366f1")
				table.Timestamps()
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "reading_progress", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("profile_id").Constrained().CascadeOnDelete()
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.ForeignID("release_id").Constrained().CascadeOnDelete()
				table.Integer("page").Default(0)
				table.Integer("page_count").Default(0)
				table.Boolean("completed").Default(false)
				table.Timestamps()

				table.Unique("profile_id", "release_id")
				table.Index("profile_id", "updated_at")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "bookmarks", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("profile_id").Constrained().CascadeOnDelete()
				table.ForeignID("release_id").Constrained().CascadeOnDelete()
				table.Integer("page")
				table.String("note").Nullable()
				table.Timestamps()

				table.Unique("profile_id", "release_id", "page")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "favorites", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("profile_id").Constrained().CascadeOnDelete()
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.Timestamps()

				table.Unique("profile_id", "series_id")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "collections", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("profile_id").Constrained().CascadeOnDelete()
				table.String("name")
				table.Timestamps()

				table.Unique("profile_id", "name")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "collection_series", func(table *schema.Blueprint) {
				table.ForeignID("collection_id").Constrained().CascadeOnDelete()
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.Unique("collection_id", "series_id")
			})
		},
	}

	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}

	return nil
}
