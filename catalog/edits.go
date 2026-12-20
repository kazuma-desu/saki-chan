package catalog

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func EditSeries(ctx context.Context, ids []int64, values db.Values, tags []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockSeries(ctx, ids); err != nil {
			return err
		}
		if len(values) > 0 {
			if _, err := model.Query[models.Series]().WhereIn("id", ids).Update(ctx, values); err != nil {
				return err
			}
		}
		slices.Sort(tags)
		for _, name := range slices.Compact(tags) {
			tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
			if err != nil {
				return err
			}
			if _, err := db.Exec(ctx, `insert into series_tag (series_id, tag_id)
				select id, ? from series where id in (?) on conflict do nothing`, tag.ID, db.In(ids)); err != nil {
				return err
			}
		}
		return nil
	})
}
