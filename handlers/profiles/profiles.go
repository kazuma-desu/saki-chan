package profiles

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/profile"
)

var hexColor = rule.Regex(`^#[0-9a-fA-F]{6}$`)

type NewProfile struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (f *NewProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(50), model.Unique[models.Profile]()),
		rule.Field(&f.Color, rule.Required, hexColor),
	)
}

type ProfileChanges struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (f *ProfileChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(50)),
		rule.Field(&f.Color, rule.Required, hexColor),
	)
}

func Index(r *web.Request) *web.Response {
	profiles, err := model.Query[models.Profile]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	current, err := profile.Current(r)
	if err != nil {
		return web.Fail(err)
	}

	var activeID *int64
	if current != nil {
		activeID = &current.ID
	}

	return inertia.Render("Profiles/Index", inertia.Props{"profiles": profiles, "activeId": activeID})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewProfile]()
	if err != nil {
		return web.Fail(err)
	}

	p := models.Profile{Name: form.Name, Color: form.Color}
	if err := model.Create(r, &p); err != nil {
		return web.Fail(err)
	}
	profile.Select(r, &p)
	inertia.Flash(r, "toast", "Profile created.")

	return web.RedirectRoute("profiles.index")
}

func Update(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Profile](r, "profile")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ProfileChanges]()
	if err != nil {
		return web.Fail(err)
	}

	taken, err := model.Query[models.Profile]().WhereEq("name", form.Name).WhereNe("id", p.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "Another profile already uses this name.")
	}

	p.Name, p.Color = form.Name, form.Color
	if err := model.Save(r, &p); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("profiles.index")
}

func Destroy(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Profile](r, "profile")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &p); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Profile deleted with its reading history.")

	return web.RedirectRoute("profiles.index")
}
