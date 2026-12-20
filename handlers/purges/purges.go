package purges

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/quarantines"
	"app/library"
	"app/models"
)

type Confirmation struct {
	Confirm    string `json:"confirm"`
	TransferTo *int64 `json:"transfer_to"`
}

func (f *Confirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Confirm, rule.Required))
}

func Store(r *web.Request) *web.Response {
	release, err := model.FromRoute[models.Release](r, "release")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.PurgeRelease(&release)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Confirm != release.Name() {
		return web.Invalid("confirm", "Type the file name exactly to confirm the permanent deletion.")
	}

	lib, err := model.Find[models.Library](r, release.LibraryID)
	if err != nil {
		return web.Fail(err)
	}
	if fail := quarantines.Transfer(r, &release, form.TransferTo); fail != nil {
		return fail
	}
	if err := library.Purge(r, &lib, &release); err != nil {
		return web.Invalid("release", err.Error())
	}
	inertia.Flash(r, "toast", release.Name()+" was permanently deleted.")

	return web.Back()
}
