package seriesmatches

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/runs"
)

func Store(r *web.Request) *web.Response {
	series, err := model.FromRoute[models.Series](r, "series")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &series, db.Values{"match_state": models.Unmatched}); err != nil {
		return web.Fail(err)
	}

	_, err = jobs.Launch(r, "match-series", "Find metadata for "+series.Title, series.ID, func(runID int64) any {
		return jobs.MatchSeries{RunID: runID, SeriesID: series.ID}
	})
	if errors.Is(err, runs.ErrAlreadyRunning) {
		inertia.Flash(r, "toast", "A metadata lookup for this series is already queued.")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Looking up metadata. New candidates will appear in the review queue.")

	return web.Back()
}
