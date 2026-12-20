package metadata

import (
	"context"

	"go.laravel.com/db"
)

// Series titles are always local. These are the fields a provider may change.
type Locks struct {
	Description bool `json:"description"`
	Year        bool `json:"year"`
	Status      bool `json:"status"`
	Tags        bool `json:"tags"`
	Creators    bool `json:"creators"`
}

func SeriesLocks(ctx context.Context, seriesID int64) (Locks, error) {
	bySeries, err := loadLocks(ctx, []int64{seriesID})
	return bySeries[seriesID], err
}

func loadLocks(ctx context.Context, ids []int64) (map[int64]Locks, error) {
	rows, err := db.Table("metadata_locks").WhereIn("series_id", ids).Get[struct {
		SeriesID int64
		Fields   db.JSON[Locks]
	}](ctx)
	if err != nil {
		return nil, err
	}
	bySeries := make(map[int64]Locks, len(rows))
	for _, row := range rows {
		bySeries[row.SeriesID] = row.Fields.V
	}
	return bySeries, nil
}

func lockSeries(ctx context.Context, seriesID int64) error {
	_, err := db.Table("series").WhereEq("id", seriesID).LockForUpdate().Value[int64](ctx, "id")
	return err
}

func SaveLocks(ctx context.Context, seriesID int64, fields Locks) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockSeries(ctx, seriesID); err != nil {
			return err
		}
		_, err := db.Table("metadata_locks").Upsert(ctx,
			[]db.Values{{"series_id": seriesID, "fields": db.NewJSON(fields)}},
			[]string{"series_id"}, []string{"fields"})
		return err
	})
}
