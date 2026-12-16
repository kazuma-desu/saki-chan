package setup

import (
	"go.laravel.com/web"

	"app/models"
)

type Gate struct{}

func (Gate) Handle(r *web.Request, next web.Next) *web.Response {
	settings, err := models.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	if !settings.Onboarded() {
		return web.RedirectRoute("onboarding.show")
	}

	return next(r)
}
