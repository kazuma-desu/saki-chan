package catalog

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/library"
	"app/models"
)

var ErrSelection = errors.New("Select distinct, existing entries and try again.")
var ErrMergeConflict = errors.New("Both series have custom covers or incompatible metadata. Resolve the conflict before merging.")

func lockSeries(ctx context.Context, ids []int64) error {
	found, err := db.Select[int64](ctx, "select id from series where id in (?) order by id for update", db.In(ids))
	if err != nil {
		return err
	}
	if len(found) != len(ids) {
		return ErrSelection
	}
	return nil
}

func MergeSeries(ctx context.Context, source, target int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockSeries(ctx, []int64{source, target}); err != nil {
			return err
		}
		conflict, err := db.SelectOne[bool](ctx, `select
			(select count(*) from series_covers where series_id in (?, ?)) > 1
			or exists (select 1 from series s join series t on t.id = ? where s.id = ?
				and s.provider_id is not null and t.provider_id is not null
				and (s.provider, s.provider_id) is distinct from (t.provider, t.provider_id))
			or exists (select 1 from metadata_candidates s join metadata_candidates t using (provider, external_id)
				where s.series_id = ? and t.series_id = ? and s.status <> t.status)
			or exists (select 1 from metadata_candidates where series_id = ? and provider = 'comicinfo' and status = 'pending')`,
			source, target, target, source, source, target, source)
		if err != nil {
			return err
		}
		if conflict {
			return ErrMergeConflict
		}
		if err := copyMemberships(ctx, source, target); err != nil {
			return err
		}

		// Equal work keys denote alternative releases; move those before deleting redundant works.
		for _, statement := range []string{
			`update releases r set work_id = t.id from works s join works t on t.key = s.key
				where r.work_id = s.id and t.series_id = ? and s.series_id = ?`,
			`delete from works s using works t where s.key = t.key and t.series_id = ? and s.series_id = ?`,
			`update works set series_id = ? where series_id = ?`,
			`update releases set series_id = ? where series_id = ?`,
			`update reading_progress set series_id = ? where series_id = ?`,
			`update series_covers set series_id = ? where series_id = ?`,
			`insert into series_tag (series_id, tag_id) select ?, tag_id from series_tag where series_id = ? on conflict do nothing`,
			`insert into creator_series (series_id, creator_id, role) select ?, creator_id, role from creator_series where series_id = ? on conflict do nothing`,
			`insert into circle_series (series_id, circle_id) select ?, circle_id from circle_series where series_id = ? on conflict do nothing`,
			`delete from metadata_candidates s using metadata_candidates t where t.series_id = ? and s.series_id = ?
				and s.provider = t.provider and s.external_id = t.external_id`,
			`update metadata_candidates set series_id = ? where series_id = ?`,
		} {
			if _, err := db.Exec(ctx, statement, target, source); err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, `update series t set updated_at = ?,
			description = coalesce(t.description, s.description), year = coalesce(t.year, s.year),
			status = coalesce(t.status, s.status), language = coalesce(t.language, s.language),
			provider = coalesce(t.provider, s.provider), provider_id = coalesce(t.provider_id, s.provider_id),
			provider_url = coalesce(t.provider_url, s.provider_url),
			match_state = case when t.provider_id is not null then t.match_state
				when s.provider_id is not null then s.match_state
				when s.match_state = 'review' then 'review' else t.match_state end
			from series s where t.id = ? and s.id = ?`, date.Now(ctx), target, source)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, "delete from series where id = ?", source)
		return err
	})
}

func copyMemberships(ctx context.Context, source, target int64) error {
	// A field protected on either series must stay protected after regrouping.
	_, err := db.Exec(ctx, `insert into metadata_locks (series_id, fields)
		select ?, fields from metadata_locks where series_id = ?
		on conflict (series_id) do update set fields = (
			select jsonb_object_agg(key, value::boolean or coalesce((metadata_locks.fields ->> key)::boolean, false))
			from jsonb_each_text(excluded.fields))`, target, source)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `insert into favorites (profile_id, series_id, created_at, updated_at)
		select profile_id, ?, created_at, updated_at from favorites where series_id = ? on conflict do nothing`, target, source)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `insert into collection_series (collection_id, series_id)
		select collection_id, ? from collection_series where series_id = ? on conflict do nothing`, target, source)
	return err
}

func SplitSeries(ctx context.Context, source int64, title string, works []int64) (int64, error) {
	target := models.Series{Title: title, Key: library.SeriesKey(title), SortTitle: library.SortTitle(title)}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockSeries(ctx, []int64{source}); err != nil {
			return err
		}
		total, err := db.SelectOne[int64](ctx, "select count(*) from works where series_id = ?", source)
		if err != nil {
			return err
		}
		if len(works) == 0 || int64(len(works)) >= total {
			return ErrSelection
		}
		if err := model.Create(ctx, &target); err != nil {
			return err
		}
		moved, err := db.Select[int64](ctx, `update works set series_id = ? where series_id = ? and id in (?) returning id`,
			target.ID, source, db.In(works))
		if err != nil {
			return err
		}
		if len(moved) != len(works) {
			return ErrSelection
		}
		if _, err := db.Exec(ctx, `update releases set series_id = ? where series_id = ? and work_id in (?)`,
			target.ID, source, db.In(moved)); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update reading_progress set series_id = ?
			where release_id in (select id from releases where series_id = ?)`, target.ID, target.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update series_covers set series_id = ?
			where release_id in (select id from releases where series_id = ?)`, target.ID, target.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update series set updated_at = ? where id = ?", date.Now(ctx), source); err != nil {
			return err
		}
		return copyMemberships(ctx, source, target.ID)
	})
	return target.ID, err
}
