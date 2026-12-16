package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "app_settings", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamp("onboarded_at").Nullable()
		table.String("naming_template").Default("{series}/{series} {volume}")
		table.Integer("default_scan_interval").Default(360)
		table.Boolean("auto_link").Default(false)
		table.Float("auto_link_threshold").Default(0.97)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "provider_credentials", func(table *schema.Blueprint) {
		table.ID()
		table.String("provider").Unique()
		table.Boolean("enabled").Default(true)
		table.Text("api_key").Nullable()
		table.Timestamps()
	})
}
