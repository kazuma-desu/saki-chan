package onboarding

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/accounts"
	"app/metadata"
	"app/models"
	"app/services"
)

type Filters struct {
	Step string `json:"step"`
}

func Show(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.Settings(r)
	if err != nil {
		return web.Fail(err)
	}

	switch {
	case users == 0:
		return inertia.Render("Onboarding", inertia.Props{"step": "admin"})
	case settings.Onboarded():
		return web.RedirectRoute("dashboard")
	case models.CurrentUser(r) == nil:
		return web.RedirectRoute("login")
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	step := "libraries"
	if filters.Step == "providers" {
		step = filters.Step
	}

	libraries, err := model.Query[models.Library]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	providers, err := metadata.Summaries(r, services.From(r).Metadata)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Onboarding", inertia.Props{
		"step":      step,
		"libraries": libraries,
		"providers": providers,
	})
}

func Store(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if users > 0 {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[accounts.NewAdmin]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := accounts.CreateAdmin(r, form)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("onboarding.show")
}
