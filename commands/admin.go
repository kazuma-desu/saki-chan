package commands

import (
	"context"
	"errors"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/validation"

	"app/accounts"
)

type AdminCreate struct {
	name     string
	email    string
	password string
}

func (*AdminCreate) Name() string        { return "admin:create" }
func (*AdminCreate) Description() string { return "Create the administrator account" }

func (a *AdminCreate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&a.name, "name", "", "Display name")
	flags.StringVar(&a.email, "email", "", "Login email")
	flags.StringVar(&a.password, "password", "", "Password (prompted when omitted)")
}

func (a *AdminCreate) Run(ctx context.Context, c *console.Console) error {
	var err error
	if a.name == "" {
		if a.name, err = c.Ask(ctx, "Name"); err != nil {
			return err
		}
	}
	if a.email == "" {
		if a.email, err = c.Ask(ctx, "Email"); err != nil {
			return err
		}
	}
	if a.password == "" {
		if a.password, err = c.Secret(ctx, "Password (8+ characters)"); err != nil {
			return err
		}
	}

	form := accounts.NewAdmin{Name: a.name, Email: a.email, Password: a.password, PasswordConfirmation: a.password}
	failed, err := validation.Validate(ctx, &form)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		for field, messages := range failed.All() {
			for _, m := range messages {
				c.Errorf("%s: %s", field, m)
			}
		}
		return errors.New("the administrator was not created")
	}

	user, err := accounts.CreateAdmin(ctx, form)
	if err != nil {
		return err
	}
	c.Successf("Created administrator %s <%s>.", user.Name, user.Email)

	return nil
}
