package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSeriesCoversTable(ctx context.Context) error {
	return schema.Create(ctx, "series_covers", func(table *schema.Blueprint) {
		table.ForeignID("series_id").Constrained().CascadeOnDelete()
		table.Unique("series_id")
		table.ForeignID("release_id").Nullable().Constrained().CascadeOnDelete()
		table.Integer("page").Nullable()
		table.Binary("image").Nullable()
	})
}
