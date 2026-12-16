package feature_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
	"app/runs"
	"app/tests"
)

func sampleLibrary(t *testing.T, client *laraveltest.Client) models.Library {
	t.Helper()

	return tests.Library(t, client, map[string][]byte{
		"Alpha/Alpha v01/2.png":  []byte("alpha-two"),
		"Alpha/Alpha v01/10.png": []byte("alpha-ten"),
		"Alpha/Alpha v01/1.png":  []byte("alpha-one"),
		"Alpha/Alpha v02.cbz":    tests.CBZ(t, map[string][]byte{"p1.png": []byte("cbz-one"), "p2.png": []byte("cbz-two")}),
		"Beta c001.cbz":          tests.CBZ(t, map[string][]byte{"1.jpg": []byte("beta")}),
		"notes.txt":              []byte("not manga"),
	})
}

func TestTheScanJobCatalogsFoldersAndArchives(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	run, err := runs.Create(client.Context(), "scan", "Scan", lib.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.ScanLibrary{RunID: run.ID, LibraryID: lib.ID}).AssertSucceeded()

	client.AssertDatabaseCount("releases", 3)
	client.AssertDatabaseCount("series", 2)
	client.AssertDatabaseHas("releases", db.Values{"path": "Alpha/Alpha v01", "kind": "directory", "status": "pending"})
	client.AssertDatabaseHas("releases", db.Values{"path": "Beta c001.cbz", "kind": "archive"})
	client.AssertDatabaseHas("job_runs", db.Values{"id": run.ID, "status": "succeeded", "attempts": 1})
	client.AssertDatabaseHas("job_attempts", db.Values{"job_run_id": run.ID, "number": 1, "status": "succeeded"})
}

func TestScanningIsReadOnlyAndIdempotent(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	archive := filepath.Join(lib.Path, "Alpha", "Alpha v02.cbz")
	before, _ := os.ReadFile(archive)
	info, _ := os.Stat(archive)

	first := tests.Scan(t, client, &lib)
	second := tests.Scan(t, client, &lib)

	if first.Added != 3 || second.Added != 0 || second.Changed != 0 {
		t.Fatalf("first %+v second %+v", first, second)
	}
	after, _ := os.ReadFile(archive)
	again, _ := os.Stat(archive)
	if !bytes.Equal(before, after) || !info.ModTime().Equal(again.ModTime()) {
		t.Fatal("scanning modified a library file")
	}
	client.AssertDatabaseCount("releases", 3)
	client.AssertDatabaseHas("releases", db.Values{"path": "Alpha/Alpha v01", "status": "ready", "page_count": 3})
}

func TestChangedAndMissingFilesAreDetected(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	original := tests.Release(t, client, "Beta c001.cbz")

	changed := filepath.Join(lib.Path, "Beta c001.cbz")
	if err := os.WriteFile(changed, tests.CBZ(t, map[string][]byte{"1.jpg": []byte("beta"), "2.jpg": []byte("beta-two")}), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(changed, future, future); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(lib.Path, "Alpha", "Alpha v01")); err != nil {
		t.Fatal(err)
	}

	result := tests.Scan(t, client, &lib)

	if result.Changed != 1 || result.Missing != 1 {
		t.Fatalf("result %+v", result)
	}
	rehashed := tests.Release(t, client, "Beta c001.cbz")
	if rehashed.PageCount != 2 || *rehashed.ContentHash == *original.ContentHash {
		t.Fatalf("release was not re-hashed: %+v", rehashed)
	}
	client.AssertDatabaseHas("releases", db.Values{"path": "Alpha/Alpha v01", "status": "missing"})
}

func TestUnsafeArchivesAreMarkedUnreadable(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := tests.Library(t, client, map[string][]byte{
		"Evil v01.cbz": tests.CBZ(t, map[string][]byte{"../../escape.png": []byte("x")}),
		"Deep v01.cbz": tests.CBZ(t, map[string][]byte{"inner.cbz": []byte("PK")}),
	})

	tests.Scan(t, client, &lib)

	for _, p := range []string{"Evil v01.cbz", "Deep v01.cbz"} {
		r := tests.Release(t, client, p)
		if r.Status != models.Broken || r.Error == nil {
			t.Fatalf("%s: status %s", p, r.Status)
		}
	}
	evil := tests.Release(t, client, "Evil v01.cbz")
	client.Get(fmt.Sprintf("/releases/%d/read", evil.ID)).AssertOK().AssertInertia("Reader/Show").AssertPropMissing("pages.0")
}

func TestTheLibraryAndSeriesPagesRender(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	alpha, err := model.Query[models.Series]().WhereEq("key", "alpha").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/library").AssertOK().AssertInertia("Library/Index").AssertProp("series.total", 2)
	client.Get("/library?q=alp").AssertProp("series.total", 1).AssertProp("series.data.0.title", "Alpha")
	client.Get("/library?sort=nonsense").AssertOK().AssertProp("series.data.0.title", "Alpha")
	client.Get(fmt.Sprintf("/series/%d", alpha.ID)).AssertOK().AssertInertia("Series/Show").
		AssertProp("series.title", "Alpha").
		AssertProp("works.0.title", "Volume 1").
		AssertProp("works.1.title", "Volume 2")
}

func TestPagesStreamInNaturalOrder(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	folder := tests.Release(t, client, "Alpha/Alpha v01")
	archive := tests.Release(t, client, "Alpha/Alpha v02.cbz")

	client.Get(fmt.Sprintf("/releases/%d/read", folder.ID)).AssertOK().
		AssertProp("pages.0.name", "1.png").
		AssertProp("pages.1.name", "2.png").
		AssertProp("pages.2.name", "10.png")

	client.Get(fmt.Sprintf("/releases/%d/pages/2", folder.ID)).AssertOK().AssertHeader("Content-Type", "image/png").AssertSee("alpha-ten")
	client.Get(fmt.Sprintf("/releases/%d/pages/1", archive.ID)).AssertOK().AssertSee("cbz-two").AssertHeaderPresent("ETag")
	client.Get(fmt.Sprintf("/releases/%d/pages/9", archive.ID)).AssertNotFound()
	client.Get(fmt.Sprintf("/series/%d/cover", folder.SeriesID)).AssertOK().AssertSee("alpha-one")
}

func TestReadingProgressIsSavedPerProfile(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	release := tests.Release(t, client, "Alpha/Alpha v01")

	client.PutJSON(fmt.Sprintf("/releases/%d/progress", release.ID), map[string]int{"page": 1}).AssertNoContent()
	client.AssertDatabaseHas("reading_progress", db.Values{"release_id": release.ID, "page": 1, "completed": false})

	client.PutJSON(fmt.Sprintf("/releases/%d/progress", release.ID), map[string]int{"page": 99}).AssertNoContent()
	client.AssertDatabaseHas("reading_progress", db.Values{"release_id": release.ID, "page": 2, "completed": true})
	client.AssertDatabaseCount("reading_progress", 1)

	client.Get("/").AssertOK().AssertInertia("Dashboard")
}

func TestBookmarksBelongToTheirProfile(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	release := tests.Release(t, client, "Alpha/Alpha v01")
	other := tests.Profile(t, client, "Mika")
	bookmark := models.Bookmark{ProfileID: other.ID, ReleaseID: release.ID, Page: 1}
	if err := model.Create(client.Context(), &bookmark); err != nil {
		t.Fatal(err)
	}

	client.Get("/profiles").AssertOK().AssertInertia("Profiles/Index")
	mine := tests.Profile(t, client, "Ren")
	client.Post(fmt.Sprintf("/profiles/%d/selection", mine.ID), nil).AssertRedirectToRoute("dashboard")

	client.Delete(fmt.Sprintf("/bookmarks/%d", bookmark.ID)).AssertNotFound()
	client.AssertModelExists(&bookmark)

	client.From(fmt.Sprintf("/releases/%d/read", release.ID)).
		Post(fmt.Sprintf("/releases/%d/bookmarks", release.ID), map[string][]string{"page": {"2"}}).
		AssertRedirectBack()
	client.AssertDatabaseHas("bookmarks", db.Values{"profile_id": mine.ID, "release_id": release.ID, "page": 2})
}

func TestWithSeveralProfilesTheReaderMustPickOne(t *testing.T) {
	client, _ := tests.SignedIn(t)
	tests.Profile(t, client, "Mika")

	client.Get("/").AssertRedirectToRoute("profiles.index")
}
