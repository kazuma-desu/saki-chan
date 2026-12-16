package profileselections

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/profile"
)

func Store(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Profile](r, "profile")
	if err != nil {
		return web.Fail(err)
	}
	profile.Select(r, &p)

	return web.RedirectRoute("dashboard")
}
