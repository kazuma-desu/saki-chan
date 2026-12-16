package organize

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/library"
	"app/models"
)

type NewPlan struct {
	LibraryID int64  `json:"library_id"`
	Template  string `json:"template"`
}

func (f *NewPlan) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LibraryID, rule.Required, model.Exists[models.Library]()),
		rule.Field(&f.Template, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	libraries, err := model.Query[models.Library]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	batches, err := model.Query[models.OrganizeBatch]().With("library").Latest("created_at").OrderByDesc("id").Limit(25).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.Settings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organize/Index", inertia.Props{
		"libraries": libraries,
		"batches":   batches,
		"template":  settings.NamingTemplate,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPlan]()
	if err != nil {
		return web.Fail(err)
	}
	if !strings.Contains(form.Template, "{series}") {
		return web.Invalid("template", "The template must include {series} so releases stay grouped.")
	}
	lib, err := model.Find[models.Library](r, form.LibraryID)
	if err != nil {
		return web.Fail(err)
	}

	batch, err := library.Plan(r, &lib, form.Template)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("organize.show", "batch", batch.ID)
}

func Show(r *web.Request) *web.Response {
	batch, err := model.FromRoute[models.OrganizeBatch](r, "batch")
	if err != nil {
		return web.Fail(err)
	}
	lib, err := model.Find[models.Library](r, batch.LibraryID)
	if err != nil {
		return web.Fail(err)
	}
	moves, err := model.Query[models.OrganizeMove]().WhereEq("organize_batch_id", batch.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organize/Show", inertia.Props{"batch": batch, "library": lib, "moves": moves})
}
