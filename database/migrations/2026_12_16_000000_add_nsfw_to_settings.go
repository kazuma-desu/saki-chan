package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNSFWToSettings(ctx context.Context) error {
	return schema.Alter(ctx, "app_settings", func(table *schema.Blueprint) {
		table.Boolean("nsfw_enabled").Default(false)
	})
}
