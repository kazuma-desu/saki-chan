package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addModeToProviderCredentials(ctx context.Context) error {
	return schema.Alter(ctx, "provider_credentials", func(table *schema.Blueprint) {
		table.String("mode").Default("enrichment")
	})
}
