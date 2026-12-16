package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCatalogTables(ctx context.Context) error {
	steps := []func(context.Context) error{
		func(ctx context.Context) error {
			return schema.Create(ctx, "libraries", func(table *schema.Blueprint) {
				table.ID()
				table.String("name")
				table.Text("path").Unique()
				table.Boolean("scan_enabled").Default(true)
				table.Integer("scan_interval").Default(360)
				table.Timestamp("last_scanned_at").Nullable()
				table.Timestamps()
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "series", func(table *schema.Blueprint) {
				table.ID()
				table.String("key").Unique()
				table.String("title")
				table.String("sort_title")
				table.Text("description").Nullable()
				table.Integer("year").Nullable()
				table.String("status").Nullable()
				table.String("language").Nullable()
				table.String("match_state").Default("unmatched")
				table.String("provider").Nullable()
				table.String("provider_id").Nullable()
				table.Text("provider_url").Nullable()
				table.Timestamps()

				table.Index("sort_title")
				table.Index("match_state")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "works", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.String("key")
				table.String("kind")
				table.Float("number").Nullable()
				table.String("title")
				table.Timestamps()

				table.Unique("series_id", "key")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "releases", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("library_id").Constrained().CascadeOnDelete()
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.ForeignID("work_id").Constrained().CascadeOnDelete()
				table.Text("path")
				table.String("kind")
				table.String("status").Default("pending")
				table.Text("error").Nullable()
				table.BigInteger("size").Default(0)
				table.Timestamp("modified_at").Nullable()
				table.String("content_hash").Nullable()
				table.String("pages_hash").Nullable()
				table.Integer("page_count").Default(0)
				table.String("language").Nullable()
				table.Boolean("preferred").Default(false)
				table.Text("quarantine_path").Nullable()
				table.Timestamp("quarantined_at").Nullable()
				table.Timestamp("hashed_at").Nullable()
				table.Timestamps()

				table.Unique("library_id", "path")
				table.Index("content_hash")
				table.Index("pages_hash")
				table.Index("status")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "tags", func(table *schema.Blueprint) {
				table.ID()
				table.String("name").Unique()
				table.Timestamps()
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "series_tag", func(table *schema.Blueprint) {
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.ForeignID("tag_id").Constrained().CascadeOnDelete()
				table.Unique("series_id", "tag_id")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "creators", func(table *schema.Blueprint) {
				table.ID()
				table.String("name").Unique()
				table.Timestamps()
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "creator_series", func(table *schema.Blueprint) {
				table.ForeignID("creator_id").Constrained().CascadeOnDelete()
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.String("role").Default("author")
				table.Unique("creator_id", "series_id")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "circles", func(table *schema.Blueprint) {
				table.ID()
				table.String("name").Unique()
				table.Timestamps()
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "circle_series", func(table *schema.Blueprint) {
				table.ForeignID("circle_id").Constrained().CascadeOnDelete()
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.Unique("circle_id", "series_id")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "metadata_candidates", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("series_id").Constrained().CascadeOnDelete()
				table.String("provider")
				table.String("external_id")
				table.String("title")
				table.Integer("year").Nullable()
				table.Float("confidence")
				table.String("status").Default("pending")
				table.JSONB("payload")
				table.Timestamps()

				table.Unique("series_id", "provider", "external_id")
				table.Index("status")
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
