package collections

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/profile"
)

type NewCollection struct {
	Name string `json:"name"`
}

func (f *NewCollection) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

func Index(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	collections, err := model.Query[models.Collection]().
		WhereEq("profile_id", p.ID).
		With("series").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Collections/Index", inertia.Props{"collections": collections})
}

func Store(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[NewCollection]()
	if err != nil {
		return web.Fail(err)
	}

	taken, err := model.Query[models.Collection]().WhereEq("profile_id", p.ID).WhereEq("name", form.Name).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "You already have a collection with this name.")
	}
	if err := model.Create(r, &models.Collection{ProfileID: p.ID, Name: form.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Collection created.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	collection, fail := Owned(r)
	if fail != nil {
		return fail
	}
	if err := model.Delete(r, collection); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("collections.index")
}

func Owned(r *web.Request) (*models.Collection, *web.Response) {
	p, fail := profile.Active(r)
	if fail != nil {
		return nil, fail
	}
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return nil, web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageCollection(p, &collection)); err != nil {
		return nil, web.Fail(err)
	}

	return &collection, nil
}
