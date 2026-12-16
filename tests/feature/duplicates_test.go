package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

func duplicateLibrary(t *testing.T, client *laraveltest.Client) (models.Library, models.Release, models.Release) {
	t.Helper()
	lib := tests.Library(t, client, map[string][]byte{
		"Alpha/Alpha v01/1.png":        []byte("page-one"),
		"Alpha/Alpha v01/2.png":        []byte("page-two"),
		"Alpha/Alpha v01 (repack).cbz": tests.CBZ(t, map[string][]byte{"a/1.png": []byte("page-one"), "a/2.png": []byte("page-two")}),
	})
	tests.Scan(t, client, &lib)

	return lib, tests.Release(t, client, "Alpha/Alpha v01"), tests.Release(t, client, "Alpha/Alpha v01 (repack).cbz")
}

func TestNearIdenticalReleasesAreGrouped(t *testing.T) {
	client, _ := tests.SignedIn(t)
	_, folder, archive := duplicateLibrary(t, client)

	if *folder.PagesHash != *archive.PagesHash || *folder.ContentHash == *archive.ContentHash {
		t.Fatal("expected same pages hash and different content hash")
	}
	client.Get("/duplicates").AssertOK().AssertInertia("Duplicates/Index").
		AssertProp("groups.0.exact", false).
		AssertProp("groups.0.releases.0.id", folder.ID)

	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/preference", archive.ID), nil).AssertRedirect("/duplicates")
	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/preference", folder.ID), nil)
	client.AssertDatabaseHas("releases", db.Values{"id": folder.ID, "preferred": true})
	client.AssertDatabaseHas("releases", db.Values{"id": archive.ID, "preferred": false})
}

func TestQuarantineIsReversible(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib, _, archive := duplicateLibrary(t, client)
	original := filepath.Join(lib.Path, "Alpha", "Alpha v01 (repack).cbz")
	before, _ := os.ReadFile(original)

	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/quarantine", archive.ID), nil).AssertRedirect("/duplicates")

	if _, err := os.Stat(original); !os.IsNotExist(err) {
		t.Fatal("expected the file to leave its original location")
	}
	quarantined := filepath.Join(lib.Path, ".saki-quarantine", fmt.Sprintf("%d-Alpha v01 (repack).cbz", archive.ID))
	if _, err := os.Stat(quarantined); err != nil {
		t.Fatalf("quarantined copy missing: %v", err)
	}
	client.AssertDatabaseHas("releases", db.Values{"id": archive.ID, "status": "quarantined"})
	client.Get(fmt.Sprintf("/releases/%d/pages/0", archive.ID)).AssertNotFound()

	tests.Scan(t, client, &lib)
	client.AssertDatabaseCount("releases", 2)
	client.AssertDatabaseHas("releases", db.Values{"id": archive.ID, "status": "quarantined"})

	client.From("/duplicates").Delete(fmt.Sprintf("/releases/%d/quarantine", archive.ID)).AssertRedirect("/duplicates")
	after, err := os.ReadFile(original)
	if err != nil || string(after) != string(before) {
		t.Fatal("restore did not put the original bytes back")
	}
	client.AssertDatabaseHas("releases", db.Values{"id": archive.ID, "status": "ready"})
}

func TestPurgeRequiresQuarantineAndTypedConfirmation(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib, _, archive := duplicateLibrary(t, client)

	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/purge", archive.ID), url.Values{"confirm": {archive.Name()}}).AssertForbidden()

	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/quarantine", archive.ID), nil)
	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/purge", archive.ID), url.Values{"confirm": {"yes"}}).AssertInvalid("confirm")
	client.AssertDatabaseHas("releases", db.Values{"id": archive.ID})

	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/purge", archive.ID), url.Values{"confirm": {archive.Name()}}).AssertRedirect("/duplicates")
	client.AssertDatabaseMissing("releases", db.Values{"id": archive.ID})
	entries, err := os.ReadDir(lib.QuarantineDir())
	if err != nil || len(entries) != 0 {
		t.Fatalf("quarantine not emptied: %v %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(lib.Path, "Alpha", "Alpha v01", "1.png")); err != nil {
		t.Fatal("purge touched another release")
	}
}
