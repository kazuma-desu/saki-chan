package account

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Changes struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.CurrentPassword, rule.Required),
		rule.Field(&f.Password, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}
	if !hash.Check(form.CurrentPassword, user.Password) {
		return web.Invalid("current_password", "That password is incorrect.")
	}

	values := db.Values{"name": form.Name, "email": form.Email}
	if form.Password != "" {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = hashed
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Account updated.")

	return web.Back()
}
