package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func preserveCreatorRoles(ctx context.Context) error {
	return schema.Alter(ctx, "creator_series", func(table *schema.Blueprint) {
		table.DropUnique("creator_series_creator_id_series_id_unique")
		table.Unique("creator_id", "series_id", "role")
	})
}
