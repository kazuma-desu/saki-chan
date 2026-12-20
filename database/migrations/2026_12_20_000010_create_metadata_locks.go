package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMetadataLocks(ctx context.Context) error {
	return schema.Create(ctx, "metadata_locks", func(table *schema.Blueprint) {
		table.ForeignID("series_id").Constrained().CascadeOnDelete()
		table.Unique("series_id")
		table.JSONB("fields")
	})
}
