package quarantines

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/library"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	release, lib, fail := load(r)
	if fail != nil {
		return fail
	}
	if err := library.Quarantine(r, &lib, &release); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Moved to quarantine. Nothing was deleted.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	release, lib, fail := load(r)
	if fail != nil {
		return fail
	}
	if err := library.Restore(r, &lib, &release); err != nil {
		return web.Invalid("release", err.Error())
	}
	inertia.Flash(r, "toast", "Restored to its original location.")

	return web.Back()
}

func load(r *web.Request) (models.Release, models.Library, *web.Response) {
	release, err := model.FromRoute[models.Release](r, "release")
	if err != nil {
		return release, models.Library{}, web.Fail(err)
	}
	lib, err := model.Find[models.Library](r, release.LibraryID)
	if err != nil {
		return release, lib, web.Fail(err)
	}

	return release, lib, nil
}
