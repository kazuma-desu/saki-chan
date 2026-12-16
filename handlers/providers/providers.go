package providers

import (
	"net/http"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Credentials struct {
	Enabled  bool   `json:"enabled"`
	APIKey   string `json:"api_key"`
	ClearKey bool   `json:"clear_key"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.APIKey, rule.Max(500)))
}

func Update(r *web.Request) *web.Response {
	provider, err := services.From(r).Metadata.Get(r.PathValue("provider"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	cred, _, err := model.FirstOrCreate[models.ProviderCredential](r, db.Values{"provider": provider.Name()}, nil)
	if err != nil {
		return web.Fail(err)
	}
	cred.Enabled = form.Enabled
	switch {
	case form.ClearKey:
		cred.APIKey = nil
	case form.APIKey != "":
		key := crypt.NewEncrypted(form.APIKey)
		cred.APIKey = &key
	}
	if err := model.Save(r, &cred); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", provider.Label()+" settings saved.")

	return web.Back()
}
