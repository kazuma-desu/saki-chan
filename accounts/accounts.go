package accounts

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type NewAdmin struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *NewAdmin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func CreateAdmin(ctx context.Context, form NewAdmin) (models.User, error) {
	var user models.User
	err := db.Transaction(ctx, func(ctx context.Context) error {
		hashed, err := hash.Make(ctx, form.Password)
		if err != nil {
			return err
		}
		user = models.User{Name: form.Name, Email: form.Email, Password: hashed}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		_, _, err = model.FirstOrCreate[models.Profile](ctx, db.Values{"name": form.Name}, nil)
		return err
	})

	return user, err
}
