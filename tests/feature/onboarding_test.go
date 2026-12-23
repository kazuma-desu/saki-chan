package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/workflowtest"

	"app/accounts"
	"app/models"
	"app/tests"
	"app/workflows"
)

func TestFirstRunShowsTheAdminStep(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_NAME": "Other name"}))

	client.Get("/").AssertRedirect("/login")
	client.Get("/login").AssertRedirectToRoute("onboarding.show")
	client.Get("/onboarding").AssertOK().AssertInertia("Onboarding").
		AssertProp("step", "admin").AssertProp("name", "saki-chan")
}

func TestOnboardingRedirectsKeepHTTPSBehindATrustedProxy(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL":         "https://saki.example",
		"TRUSTED_PROXIES": "10.0.0.2",
	}))
	proxied := client.WithIP("10.0.0.2").WithHeader("X-Forwarded-Proto", "https").WithoutRedirects()

	proxied.WithIP("10.0.0.3").Get("http://saki.example/").
		AssertHeader("Location", "http://saki.example/login")
	proxied.Post("http://saki.example/onboarding", url.Values{
		"name":                  {"Ren"},
		"email":                 {"ren@example.com"},
		"password":              {tests.AdminPassword},
		"password_confirmation": {tests.AdminPassword},
	}).AssertHeader("Location", "https://saki.example/onboarding").AssertAuthenticated()

	proxied.Get("http://saki.example/onboarding").AssertProp("step", "libraries")
	proxied.Get("http://saki.example/onboarding?step=providers").AssertProp("step", "providers")
	proxied.Post("http://saki.example/onboarding/completion", nil).
		AssertHeader("Location", "https://saki.example")
	proxied.Get("http://saki.example/").AssertOK()
}

func TestGuestsCannotContinueOnboardingAfterAdminCreation(t *testing.T) {
	client := tests.New(t)
	createUnonboardedAdmin(t, client)

	client.Get("/onboarding?step=providers").AssertRedirectToRoute("login")
	client.Post("/libraries", url.Values{"name": {"Manga"}, "path": {t.TempDir()}}).
		AssertRedirectToRoute("login")
	client.Put("/providers/mangaupdates", url.Values{"enabled": {"true"}}).
		AssertRedirectToRoute("login")
	client.Post("/onboarding/completion", nil).AssertRedirectToRoute("login")

	client.AssertDatabaseCount("libraries", 0)
	client.AssertDatabaseCount("provider_credentials", 0)
	settings, err := models.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if settings.Onboarded() {
		t.Fatal("guest request completed onboarding")
	}
}

func TestTheWizardCreatesTheAdminAndSignsIn(t *testing.T) {
	client := tests.New(t)

	client.Post("/onboarding", url.Values{
		"name":                  {"Ren"},
		"email":                 {"ren@example.com"},
		"password":              {"long enough secret"},
		"password_confirmation": {"long enough secret"},
	}).AssertRedirectToRoute("onboarding.show").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "ren@example.com"})
	client.AssertDatabaseHas("profiles", db.Values{"name": "Ren"})
	client.Get("/onboarding").AssertProp("step", "libraries")
	client.Get("/library").AssertRedirectToRoute("onboarding.show")
}

func TestASecondAdminCannotBeCreatedThroughTheWizard(t *testing.T) {
	client := tests.New(t)
	tests.Admin(t, client)

	client.Post("/onboarding", url.Values{
		"name": {"Intruder"}, "email": {"x@example.com"}, "password": {"long enough secret"}, "password_confirmation": {"long enough secret"},
	}).AssertForbidden()
	client.AssertDatabaseMissing("users", db.Values{"email": "x@example.com"})
}

func TestTheAdminStepValidatesInput(t *testing.T) {
	client := tests.New(t)

	client.From("/onboarding").Post("/onboarding", url.Values{
		"name": {""}, "email": {"not-an-email"}, "password": {"short"}, "password_confirmation": {"other"},
	}).AssertInvalid("name", "email", "password")
	client.AssertDatabaseCount("users", 0)
}

func TestFinishingOnboardingStartsAScanForEachLibrary(t *testing.T) {
	client := tests.New(t)
	started := workflowtest.New(client)
	user := createUnonboardedAdmin(t, client)
	lib := tests.Library(t, client, map[string][]byte{"Series v01.cbz": tests.CBZ(t, map[string][]byte{"1.png": []byte("x")})})

	client.ActingAs(&user).Post("/onboarding/completion", nil).AssertRedirectToRoute("dashboard")

	started.AssertStarted(func(p workflows.ScanPipeline) bool { return p.LibraryID == lib.ID })
	settings, err := models.Settings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !settings.Onboarded() {
		t.Fatal("expected onboarding to be complete")
	}
}

func TestLibraryPathsMustExist(t *testing.T) {
	client, _ := tests.SignedIn(t)

	client.From("/settings").Post("/libraries", url.Values{"name": {"Nope"}, "path": {"/definitely/not/here"}}).AssertInvalid("path")
	client.From("/settings").Post("/libraries", url.Values{"name": {"Relative"}, "path": {"manga"}}).AssertInvalid("path")
	client.AssertDatabaseCount("libraries", 0)
}

func createUnonboardedAdmin(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()
	user, err := accounts.CreateAdmin(client.Context(), accounts.NewAdmin{
		Name: "Ren", Email: "ren@example.com", Password: tests.AdminPassword, PasswordConfirmation: tests.AdminPassword,
	})
	if err != nil {
		t.Fatal(err)
	}

	return user
}
