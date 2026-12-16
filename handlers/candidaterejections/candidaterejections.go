package candidaterejections

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/metadata"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	candidate, err := model.FromRoute[models.MetadataCandidate](r, "candidate")
	if err != nil {
		return web.Fail(err)
	}
	if err := metadata.Reject(r, &candidate); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
