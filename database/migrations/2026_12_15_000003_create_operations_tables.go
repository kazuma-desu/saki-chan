package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOperationsTables(ctx context.Context) error {
	steps := []func(context.Context) error{
		func(ctx context.Context) error {
			return schema.Create(ctx, "job_runs", func(table *schema.Blueprint) {
				table.ID()
				table.String("kind")
				table.String("label")
				table.String("status").Default("queued")
				table.BigInteger("subject_id").Nullable()
				table.Integer("progress").Default(0)
				table.Integer("total").Default(0)
				table.Text("message").Nullable()
				table.Text("error").Nullable()
				table.Integer("attempts").Default(0)
				table.Timestamp("cancel_requested_at").Nullable()
				table.Timestamp("started_at").Nullable()
				table.Timestamp("finished_at").Nullable()
				table.Timestamps()

				table.Index("status")
				table.Index("kind", "subject_id")
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "job_attempts", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("job_run_id").Constrained().CascadeOnDelete()
				table.Integer("number")
				table.String("status").Default("running")
				table.Text("error").Nullable()
				table.Timestamp("started_at")
				table.Timestamp("finished_at").Nullable()
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "organize_batches", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("library_id").Constrained().CascadeOnDelete()
				table.String("template")
				table.String("status").Default("planned")
				table.Timestamp("applied_at").Nullable()
				table.Timestamp("reverted_at").Nullable()
				table.Timestamps()
			})
		},
		func(ctx context.Context) error {
			return schema.Create(ctx, "organize_moves", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("organize_batch_id").Constrained().CascadeOnDelete()
				table.ForeignID("release_id").Nullable().Constrained().NullOnDelete()
				table.Text("from_path")
				table.Text("to_path")
				table.String("status").Default("planned")
				table.Text("error").Nullable()
				table.Timestamps()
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
