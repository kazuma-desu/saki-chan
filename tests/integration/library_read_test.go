package integration_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/jobs"
	"app/models"
	"app/runs"
	"app/tests"
)

func TestPostgresScanHashAndReadFlow(t *testing.T) {
	// Given
	client, _ := tests.SignedIn(t, laraveltest.Env(map[string]string{"DATABASE_URL": databaseURL}))
	lib := tests.Library(t, client, map[string][]byte{
		"Moon/Moon v01.cbz": tests.CBZ(t, map[string][]byte{
			"1.png": []byte("first-page"),
			"2.png": []byte("second-page"),
		}),
	})
	scan, err := runs.Create(client.Context(), "scan", "Scan", lib.ID)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := runs.Create(client.Context(), "hash", "Hash", lib.ID)
	if err != nil {
		t.Fatal(err)
	}

	// When
	client.Attempt(jobs.ScanLibrary{RunID: scan.ID, LibraryID: lib.ID}).AssertSucceeded()
	client.Attempt(jobs.HashLibrary{RunID: hash.ID, LibraryID: lib.ID}).AssertSucceeded()

	// Then
	release := tests.Release(t, client, "Moon/Moon v01.cbz")
	if release.Status != models.Ready || release.PageCount != 2 {
		t.Fatalf("release status=%s pages=%d", release.Status, release.PageCount)
	}
	client.AssertDatabaseHas("job_runs", db.Values{"id": scan.ID, "status": models.RunSucceeded})
	client.AssertDatabaseHas("job_runs", db.Values{"id": hash.ID, "status": models.RunSucceeded})
	client.Get(fmt.Sprintf("/releases/%d/read", release.ID)).
		AssertOK().
		AssertInertia("Reader/Show").
		AssertProp("pages.1.name", "2.png")
	client.Get(fmt.Sprintf("/releases/%d/pages/1", release.ID)).
		AssertOK().
		AssertSee("second-page")
}
