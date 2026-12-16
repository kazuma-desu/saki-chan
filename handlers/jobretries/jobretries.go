package jobretries

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/runs"
	"app/workflows"
)

func Store(r *web.Request) *web.Response {
	run, err := model.FromRoute[models.JobRun](r, "run")
	if err != nil {
		return web.Fail(err)
	}
	if run.Status != models.RunFailed && run.Status != models.RunCancelled {
		return web.Invalid("run", "Only failed or cancelled jobs can be retried.")
	}
	if run.SubjectID == nil {
		return web.Invalid("run", "This job has nothing to retry.")
	}

	if err := retry(r, run.Kind, run.Label, *run.SubjectID); errors.Is(err, runs.ErrAlreadyRunning) {
		return web.Invalid("run", "This job is already running again.")
	} else if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Retry queued.")

	return web.RedirectRoute("jobs.index")
}

func retry(r *web.Request, kind, label string, subject int64) error {
	var job func(runID int64) any
	switch kind {
	case "scan", "hash", "match":
		lib, err := model.Find[models.Library](r, subject)
		if err != nil {
			return err
		}
		_, err = workflows.StartScan(r, &lib)
		return err
	case "match-series":
		job = func(id int64) any { return jobs.MatchSeries{RunID: id, SeriesID: subject} }
	case "accept":
		job = func(id int64) any { return jobs.AcceptCandidate{RunID: id, CandidateID: subject} }
	case "organize-apply":
		job = func(id int64) any { return jobs.ApplyOrganize{RunID: id, BatchID: subject} }
	case "organize-revert":
		job = func(id int64) any { return jobs.RevertOrganize{RunID: id, BatchID: subject} }
	default:
		return errors.New("unknown job kind " + kind)
	}

	_, err := jobs.Launch(r, kind, label, subject, job)

	return err
}
