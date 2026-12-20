package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addScanFingerprintToReleases(ctx context.Context) error {
	return schema.Alter(ctx, "releases", func(table *schema.Blueprint) {
		table.String("scan_fingerprint").Nullable()
		table.Index("library_id", "status", "id")
	})
}
