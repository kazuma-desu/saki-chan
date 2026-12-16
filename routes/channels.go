package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("jobs", func(_ *web.Request, user *models.User) (bool, error) {
		return user != nil, nil
	})
}
