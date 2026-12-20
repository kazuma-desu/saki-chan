package settings

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/metadata"
	"app/models"
	"app/services"
)

type Changes struct {
	NamingTemplate      string  `json:"naming_template"`
	DefaultScanInterval int     `json:"default_scan_interval"`
	AutoLink            bool    `json:"auto_link"`
	AutoLinkThreshold   float64 `json:"auto_link_threshold"`
	NSFWEnabled         bool    `json:"nsfw_enabled"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NamingTemplate, rule.Required, rule.Max(255)),
		rule.Field(&f.DefaultScanInterval, rule.Between(0, 10080)),
		rule.Field(&f.AutoLinkThreshold, rule.Between(0.8, 1.0)),
	)
}

func Show(r *web.Request) *web.Response {
	settings, err := models.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	libraries, err := model.Query[models.Library]().WithCount("releases").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	providers, err := metadata.Summaries(r, services.From(r).Metadata)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Index", inertia.Props{
		"settings":  settings,
		"libraries": libraries,
		"providers": providers,
		"account":   models.CurrentUser(r),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &settings, db.Values{
		"naming_template":       form.NamingTemplate,
		"default_scan_interval": form.DefaultScanInterval,
		"auto_link":             form.AutoLink,
		"auto_link_threshold":   form.AutoLinkThreshold,
		"nsfw_enabled":          form.NSFWEnabled,
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Settings saved.")

	return web.Back()
}
