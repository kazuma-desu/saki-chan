package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)
	tests.Admin(t, client)

	client.Get("/library").AssertRedirect("/login")
	client.Get("/releases/1/pages/0").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestTheAdminCanSignInAndOut(t *testing.T) {
	client := tests.New(t)
	tests.Admin(t, client)

	client.From("/login").Post("/login", url.Values{"email": {"ren@example.com"}, "password": {"wrong password"}}).
		AssertInvalid("email").
		AssertGuest()

	client.Post("/login", url.Values{"email": {"ren@example.com"}, "password": {tests.AdminPassword}}).
		AssertRedirectToRoute("dashboard").
		AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirectToRoute("login").AssertGuest()
}

func TestLoginIsThrottled(t *testing.T) {
	client := tests.New(t)
	tests.Admin(t, client)

	for range 5 {
		client.From("/login").Post("/login", url.Values{"email": {"ren@example.com"}, "password": {"nope"}})
	}

	client.From("/login").Post("/login", url.Values{"email": {"ren@example.com"}, "password": {tests.AdminPassword}}).
		AssertStatus(429).
		AssertGuest()
}
