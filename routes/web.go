package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/artists"
	"app/handlers/bookmarks"
	"app/handlers/candidateacceptances"
	"app/handlers/candidaterejections"
	"app/handlers/collections"
	"app/handlers/collectionseries"
	"app/handlers/covers"
	"app/handlers/dashboard"
	"app/handlers/duplicates"
	"app/handlers/favorites"
	"app/handlers/jobcancellations"
	"app/handlers/jobretries"
	"app/handlers/jobruns"
	"app/handlers/libraries"
	"app/handlers/metadatacandidates"
	"app/handlers/metadatalocks"
	"app/handlers/onboarding"
	"app/handlers/onboardingcompletions"
	"app/handlers/operations"
	"app/handlers/organize"
	"app/handlers/organizeapplications"
	"app/handlers/organizereversions"
	"app/handlers/pages"
	"app/handlers/preferences"
	"app/handlers/profiles"
	"app/handlers/profileselections"
	"app/handlers/progress"
	"app/handlers/providers"
	"app/handlers/purges"
	"app/handlers/quarantines"
	"app/handlers/reader"
	"app/handlers/review"
	"app/handlers/scans"
	"app/handlers/series"
	"app/handlers/seriesedits"
	"app/handlers/seriesmatches"
	"app/handlers/seriesmerges"
	"app/handlers/seriessplits"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/profile"
	"app/setup"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/onboarding", onboarding.Show).Name("onboarding.show")
	route.Post("/onboarding", onboarding.Store).Name("onboarding.store")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
	})

	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Post("/logout", sessions.Destroy).Name("logout")
	signedIn.Post("/onboarding/completion", onboardingcompletions.Store).Name("onboarding.complete")
	signedIn.Post("/libraries", libraries.Store).Name("libraries.store")
	signedIn.Put("/providers/{provider}", providers.Update).Name("providers.update")

	app := signedIn.Middleware(setup.Gate{})
	app.Get("/profiles", profiles.Index).Name("profiles.index")
	app.Post("/profiles", profiles.Store).Name("profiles.store")
	app.Put("/profiles/{profile}", profiles.Update).Name("profiles.update").Where("profile", routing.Number)
	app.Delete("/profiles/{profile}", profiles.Destroy).Name("profiles.destroy").Where("profile", routing.Number)
	app.Post("/profiles/{profile}/selection", profileselections.Store).Name("profiles.select").Where("profile", routing.Number)

	app.Get("/settings", settings.Show).Name("settings.show")
	app.Put("/settings", settings.Update).Name("settings.update")
	app.Put("/account", account.Update).Name("account.update")
	app.Put("/libraries/{library}", libraries.Update).Name("libraries.update").Where("library", routing.Number)
	app.Delete("/libraries/{library}", libraries.Destroy).Name("libraries.destroy").Where("library", routing.Number)
	app.Post("/libraries/{library}/scans", scans.Store).Name("libraries.scan").Where("library", routing.Number)

	app.Get("/review", review.Index).Name("review.index")
	app.Post("/candidates/{candidate}/acceptance", candidateacceptances.Store).Name("candidates.accept").Where("candidate", routing.Number)
	app.Post("/candidates/{candidate}/rejection", candidaterejections.Store).Name("candidates.reject").Where("candidate", routing.Number)

	app.Get("/duplicates", duplicates.Index).Name("duplicates.index")
	app.Post("/releases/{release}/preference", preferences.Store).Name("releases.prefer").Where("release", routing.Number)
	app.Post("/releases/{release}/quarantine", quarantines.Store).Name("releases.quarantine").Where("release", routing.Number)
	app.Delete("/releases/{release}/quarantine", quarantines.Destroy).Name("releases.restore").Where("release", routing.Number)
	app.Post("/releases/{release}/purge", purges.Store).Name("releases.purge").Where("release", routing.Number)

	app.Get("/organize", organize.Index).Name("organize.index")
	app.Post("/organize", organize.Store).Name("organize.store")
	app.Get("/organize/{batch}", organize.Show).Name("organize.show").Where("batch", routing.Number)
	app.Post("/organize/{batch}/application", organizeapplications.Store).Name("organize.apply").Where("batch", routing.Number)
	app.Post("/organize/{batch}/reversion", organizereversions.Store).Name("organize.revert").Where("batch", routing.Number)

	app.Get("/jobs", jobruns.Index).Name("jobs.index")
	app.Get("/jobs/{run}", jobruns.Show).Name("jobs.show").Where("run", routing.Number)
	app.Post("/jobs/{run}/cancellation", jobcancellations.Store).Name("jobs.cancel").Where("run", routing.Number)
	app.Post("/jobs/{run}/retry", jobretries.Store).Name("jobs.retry").Where("run", routing.Number)

	app.Get("/operations", operations.Show).Name("operations.show")
	app.Get("/operations/export", operations.Export).Name("operations.export")
	app.Post("/operations/import", operations.Import).Name("operations.import")

	app.Get("/series/{series}/cover", covers.Show).Name("series.cover").Where("series", routing.Number)
	app.Get("/releases/{release}/pages/{page}", pages.Show).Name("releases.page").Where("release", routing.Number).Where("page", routing.Number)

	reading := app.Middleware(profile.Required{})
	reading.Get("/", dashboard.Show).Name("dashboard")
	reading.Get("/library", series.Index).Name("library.index")
	reading.Get("/artists", artists.Index).Name("artists.index")
	reading.Get("/series/{series}", series.Show).Name("series.show").Where("series", routing.Number)
	reading.Put("/series/bulk", seriesedits.Update).Name("series.bulk")
	reading.Post("/series/{series}/merges", seriesmerges.Store).Name("series.merges.store").Where("series", routing.Number)
	reading.Post("/series/{series}/splits", seriessplits.Store).Name("series.splits.store").Where("series", routing.Number)
	reading.Post("/series/{series}/cover", covers.Store).Name("series.cover.store").Where("series", routing.Number)
	reading.Delete("/series/{series}/cover", covers.Destroy).Name("series.cover.destroy").Where("series", routing.Number)
	reading.Put("/series/{series}", series.Update).Name("series.update").Where("series", routing.Number)
	reading.Post("/series/{series}/matches", seriesmatches.Store).Name("series.match").Where("series", routing.Number)
	reading.Post("/series/{series}/metadata-candidates", metadatacandidates.Store).Name("series.metadata-candidates.store").Where("series", routing.Number)
	reading.Put("/series/{series}/metadata-locks", metadatalocks.Update).Name("series.metadata-locks.update").Where("series", routing.Number)
	reading.Post("/series/{series}/favorite", favorites.Store).Name("series.favorite").Where("series", routing.Number)
	reading.Delete("/series/{series}/favorite", favorites.Destroy).Name("series.unfavorite").Where("series", routing.Number)
	reading.Get("/releases/{release}/read", reader.Show).Name("releases.read").Where("release", routing.Number)
	reading.Put("/releases/{release}/progress", progress.Update).Name("releases.progress").Where("release", routing.Number)
	reading.Post("/releases/{release}/bookmarks", bookmarks.Store).Name("bookmarks.store").Where("release", routing.Number)
	reading.Delete("/bookmarks/{bookmark}", bookmarks.Destroy).Name("bookmarks.destroy").Where("bookmark", routing.Number)
	reading.Get("/collections", collections.Index).Name("collections.index")
	reading.Post("/collections", collections.Store).Name("collections.store")
	reading.Delete("/collections/{collection}", collections.Destroy).Name("collections.destroy").Where("collection", routing.Number)
	reading.Get("/collections/{collection}/series", collectionseries.Index).Name("collections.series.index").Where("collection", routing.Number)
	reading.Post("/collections/{collection}/series", collectionseries.Store).Name("collections.series.store").Where("collection", routing.Number)
	reading.Delete("/collections/{collection}/series/{series}", collectionseries.Destroy).Name("collections.series.destroy").Where("collection", routing.Number).Where("series", routing.Number)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
