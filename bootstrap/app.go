package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/metadata"
	"app/models"
	"app/profile"
	"app/resources"
	"app/routes"
	"app/services"
	"app/workflows"
)

func Options() laravel.Options {
	var trustedProxies []string
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.App.Name = "saki-chan"
			trustedProxies = env.List("TRUSTED_PROXIES")
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if len(trustedProxies) > 0 {
				m.Proxies = trustedProxies
			}
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Workflows: workflows.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":    config.From(r).App.Name,
		"status":  r.Session().Get("status"),
		"user":    nil,
		"profile": nil,
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}
	props["user"] = user

	current, err := profile.Current(r)
	if err != nil {
		return nil, err
	}
	profiles, err := model.Query[models.Profile]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	providers, err := metadata.VisibleNames(r, services.From(r).Metadata)
	if err != nil {
		return nil, err
	}
	reviewCount, err := model.Query[models.MetadataCandidate]().WhereEq("status", models.CandidatePending).WhereIn("provider", providers).Count(r)
	if err != nil {
		return nil, err
	}
	props["profile"] = current
	props["profiles"] = profiles
	props["reviewCount"] = reviewCount

	return props, nil
}
