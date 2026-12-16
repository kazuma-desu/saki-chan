package profile

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const sessionKey = "profile_id"

func Current(r *web.Request) (*models.Profile, error) {
	if id, ok := r.Session().Value[int64](sessionKey); ok {
		p, err := model.Find[models.Profile](r, id)
		if err == nil {
			return &p, nil
		}
		if _, missing := errors.AsType[*db.NotFoundError](err); !missing {
			return nil, err
		}
		r.Session().Forget(sessionKey)
	}

	profiles, err := model.Query[models.Profile]().Limit(2).Get(r)
	if err != nil || len(profiles) != 1 {
		return nil, err
	}
	Select(r, &profiles[0])

	return &profiles[0], nil
}

func Select(r *web.Request, p *models.Profile) {
	r.Session().Put(sessionKey, p.ID)
}

type Required struct{}

func (Required) Handle(r *web.Request, next web.Next) *web.Response {
	if _, fail := Active(r); fail != nil {
		return fail
	}

	return next(r)
}

func Active(r *web.Request) (*models.Profile, *web.Response) {
	p, err := Current(r)
	switch {
	case err != nil:
		return nil, web.Fail(err)
	case p == nil:
		return nil, web.RedirectRoute("profiles.index")
	}

	return p, nil
}
