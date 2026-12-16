package candidateacceptances

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/runs"
)

func Store(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.MetadataCandidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}
	if candidate.Status != models.CandidatePending {
		return web.Invalid("candidate", "This candidate has already been reviewed.")
	}

	_, err = jobs.Launch(r, "accept", "Link "+candidate.Title, candidate.ID, func(runID int64) any {
		return jobs.AcceptCandidate{RunID: runID, CandidateID: candidate.ID}
	})
	if err != nil && !errors.Is(err, runs.ErrAlreadyRunning) {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Linking metadata from "+candidate.Title+".")

	return web.Back()
}
