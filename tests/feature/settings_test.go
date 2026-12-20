package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/metadata"
	"app/models"
	"app/tests"
)

func TestProviderKeysAreStoredEncrypted(t *testing.T) {
	client, _ := tests.SignedIn(t)

	client.From("/settings").Put("/providers/mangaupdates", url.Values{"enabled": {"1"}, "api_key": {"sekrit-token"}}).AssertRedirect("/settings")

	raw, err := db.Table("provider_credentials").WhereEq("provider", "mangaupdates").Value[string](client.Context(), "api_key")
	if err != nil {
		t.Fatal(err)
	}
	if raw == "" || raw == "sekrit-token" {
		t.Fatalf("api key stored as %q", raw)
	}
	key, enabled, err := metadata.APIKey(client.Context(), "mangaupdates")
	if err != nil || key != "sekrit-token" || !enabled {
		t.Fatalf("key %q enabled %v err %v", key, enabled, err)
	}

	client.From("/settings").Put("/providers/mangaupdates", url.Values{"enabled": {"0"}, "clear_key": {"1"}})
	if key, enabled, _ := metadata.APIKey(client.Context(), "mangaupdates"); key != "" || enabled {
		t.Fatalf("key %q enabled %v after clearing", key, enabled)
	}

	client.Put("/providers/nope", url.Values{}).AssertNotFound()
}

func TestSettingsAndLibrariesCanBeChanged(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := tests.Library(t, client, nil)

	client.From("/settings").Put("/settings", url.Values{
		"naming_template": {"{series}/{series} {chapter}"}, "default_scan_interval": {"60"}, "auto_link": {"1"}, "auto_link_threshold": {"0.9"},
	}).AssertRedirect("/settings")
	client.AssertDatabaseHas("app_settings", db.Values{"naming_template": "{series}/{series} {chapter}", "auto_link": true})

	client.From("/settings").Put("/settings", url.Values{"naming_template": {"x"}, "auto_link_threshold": {"0.2"}}).AssertInvalid("auto_link_threshold")

	client.From("/settings").Put(fmt.Sprintf("/libraries/%d", lib.ID), url.Values{"name": {"Shelf"}, "scan_interval": {"30"}}).AssertRedirect("/settings")
	client.AssertDatabaseHas("libraries", db.Values{"id": lib.ID, "name": "Shelf", "scan_enabled": false, "scan_interval": 30})

	client.From("/settings").Delete(fmt.Sprintf("/libraries/%d", lib.ID)).AssertRedirect("/settings")
	client.AssertModelMissing(&lib)
}

func TestNSFWFeaturesRequireAnExplicitSetting(t *testing.T) {
	client, _ := tests.SignedIn(t)
	client.Get("/settings").AssertOK().AssertInertia("Settings/Index").
		AssertProp("settings.nsfw_enabled", false)

	client.From("/settings").Put("/settings", url.Values{
		"naming_template": {"{series}/{series} {volume}"}, "default_scan_interval": {"60"},
		"auto_link_threshold": {"0.97"}, "nsfw_enabled": {"1"},
	}).AssertRedirect("/settings")
	client.AssertDatabaseHas("app_settings", db.Values{"nsfw_enabled": true})

	client.From("/settings").Put("/settings", url.Values{
		"naming_template": {"{series}/{series} {volume}"}, "default_scan_interval": {"60"},
		"auto_link_threshold": {"0.97"}, "nsfw_enabled": {"0"},
	}).AssertRedirect("/settings")
	client.AssertDatabaseHas("app_settings", db.Values{"nsfw_enabled": false})
}

func TestTheAccountNeedsTheCurrentPassword(t *testing.T) {
	client, user := tests.SignedIn(t)

	client.From("/settings").Put("/account", url.Values{"name": {"Ren"}, "email": {"ren@example.com"}, "current_password": {"wrong"}}).AssertInvalid("current_password")
	client.From("/settings").Put("/account", url.Values{
		"name": {"Ren K"}, "email": {"ren@example.com"}, "current_password": {tests.AdminPassword},
		"password": {"a brand new secret"}, "password_confirmation": {"a brand new secret"},
	}).AssertRedirect("/settings")

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Ren K" || updated.Password == user.Password {
		t.Fatal("account was not updated")
	}
}

func TestCollectionsAndFavoritesStayWithTheirProfile(t *testing.T) {
	client, _ := tests.SignedIn(t)
	series := seriesNamed(t, client, "Paper Lanterns")
	mine := tests.Profile(t, client, "Ren")
	theirs := models.Collection{ProfileID: tests.Profile(t, client, "Mika").ID, Name: "Hers"}
	if err := model.Create(client.Context(), &theirs); err != nil {
		t.Fatal(err)
	}
	client.Post(fmt.Sprintf("/profiles/%d/selection", mine.ID), nil)

	client.From("/collections").Post("/collections", url.Values{"name": {"Mine"}}).AssertRedirect("/collections")
	client.From("/collections").Post("/collections", url.Values{"name": {"Mine"}}).AssertInvalid("name")
	client.From("/library").Post(fmt.Sprintf("/collections/%d/series", theirs.ID), url.Values{"series_id": {fmt.Sprint(series.ID)}}).AssertNotFound()
	client.From("/library").Post(fmt.Sprintf("/series/%d/favorite", series.ID), nil).AssertRedirect("/library")

	client.AssertDatabaseHas("favorites", db.Values{"profile_id": mine.ID, "series_id": series.ID})
	client.AssertDatabaseCount("collection_series", 0)
}
