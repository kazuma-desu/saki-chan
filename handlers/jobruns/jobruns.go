package jobruns

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Status string `json:"status"`
}

type QueueStats struct {
	Waiting  int64 `json:"waiting"`
	Reserved int64 `json:"reserved"`
	Failed   int64 `json:"failed"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.JobRun]()
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	page, err := query.Latest("created_at").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	stats, err := db.SelectOne[QueueStats](r, `select
		(select count(*) from jobs where reserved_at is null) as waiting,
		(select count(*) from jobs where reserved_at is not null) as reserved,
		(select count(*) from failed_jobs) as failed`)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Jobs/Index", inertia.Props{
		"runs":    page.WithQueryString(),
		"queue":   stats,
		"filters": filters,
	})
}

func Show(r *web.Request) *web.Response {
	run, err := model.FromRoute[models.JobRun](r, "run")
	if err != nil {
		return web.Fail(err)
	}
	attempts, err := model.Query[models.JobAttempt]().WhereEq("job_run_id", run.ID).OrderBy("number").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Jobs/Show", inertia.Props{"run": run, "attempts": attempts})
}
