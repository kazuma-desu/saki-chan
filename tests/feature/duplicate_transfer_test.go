package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestShorterEditionIsFlaggedWithoutCallingItADuplicate(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := tests.Library(t, client, map[string][]byte{
		"Book/Book v01/1.png": []byte("one"),
		"Book/Book v01.cbz": tests.CBZ(t, map[string][]byte{
			"1.png": []byte("one"), "2.png": []byte("two"),
		}),
	})
	tests.Scan(t, client, &lib)
	client.Get("/duplicates").AssertOK().AssertProp("shorter.0.path", "Book/Book v01").
		AssertPropMissing("shorter.1").AssertPropMissing("groups.0")
}

func TestQuarantineCopiesOnlyActiveProfileReadingData(t *testing.T) {
	client, _ := tests.SignedIn(t)
	_, folder, archive := duplicateLibrary(t, client)
	mine := tests.Profile(t, client, "Ren")
	other := tests.Profile(t, client, "Mika")
	client.Post(fmt.Sprintf("/profiles/%d/selection", mine.ID), nil).AssertRedirectToRoute("dashboard")
	client.PutJSON(fmt.Sprintf("/releases/%d/progress", folder.ID), map[string]int{"page": 1}).AssertNoContent()
	note := "Chapter end"
	for _, mark := range []models.Bookmark{
		{ProfileID: mine.ID, ReleaseID: folder.ID, Page: 1, Note: &note},
		{ProfileID: other.ID, ReleaseID: folder.ID, Page: 0},
	} {
		if err := model.Create(client.Context(), &mark); err != nil {
			t.Fatal(err)
		}
	}
	key := fmt.Sprintf("details.%d.", folder.ID)
	client.Get("/duplicates").AssertOK().
		AssertProp(key+"progress.page", 1).
		AssertProp(key+"bookmarks", 1).
		AssertProp(key+"files.0", "1.png").
		AssertProp(key+"files.1", "2.png")

	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/quarantine", folder.ID),
		url.Values{"transfer_to": {fmt.Sprint(archive.ID)}}).AssertRedirect("/duplicates")
	client.AssertDatabaseHas("releases", db.Values{"id": folder.ID, "status": "quarantined"})
	client.AssertDatabaseHas("reading_progress", db.Values{"profile_id": mine.ID, "release_id": archive.ID, "page": 1, "completed": true})
	client.AssertDatabaseHas("bookmarks", db.Values{"profile_id": mine.ID, "release_id": archive.ID, "page": 1, "note": note})
	client.AssertDatabaseMissing("bookmarks", db.Values{"profile_id": other.ID, "release_id": archive.ID})
	client.AssertDatabaseHas("bookmarks", db.Values{"profile_id": other.ID, "release_id": folder.ID})
}

func TestPurgeTransferPreservesFurtherProgressAndRejectsConflictingNotes(t *testing.T) {
	client, _ := tests.SignedIn(t)
	_, folder, archive := duplicateLibrary(t, client)
	mine := tests.Profile(t, client, "Ren")
	for page, release := range []models.Release{folder, archive} {
		client.PutJSON(fmt.Sprintf("/releases/%d/progress", release.ID), map[string]int{"page": page}).AssertNoContent()
		client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/bookmarks", release.ID),
			url.Values{"page": {"0"}, "note": {release.Name()}}).AssertRedirectBack()
	}
	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/quarantine", folder.ID), nil).AssertRedirectBack()
	path := fmt.Sprintf("/releases/%d/purge", folder.ID)
	form := url.Values{"transfer_to": {fmt.Sprint(archive.ID)}, "confirm": {folder.Name()}}
	client.From("/duplicates").Post(path, form).AssertInvalid("transfer_to")
	client.AssertModelExists(&folder)
	client.AssertDatabaseHas("bookmarks", db.Values{"release_id": archive.ID, "note": archive.Name()})

	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/bookmarks", archive.ID), url.Values{"page": {"0"}}).AssertRedirectBack()
	client.From("/duplicates").Post(path, form).AssertRedirectBack()
	client.AssertModelMissing(&folder)
	client.AssertDatabaseHas("bookmarks", db.Values{"profile_id": mine.ID, "release_id": archive.ID, "note": folder.Name()})
	client.AssertDatabaseHas("reading_progress", db.Values{"release_id": archive.ID, "page": 1, "completed": true})
}

func TestTransferRejectsDifferentPagesBeforeQuarantine(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := tests.Library(t, client, map[string][]byte{"A/1.png": []byte("one"), "B/1.png": []byte("two")})
	tests.Scan(t, client, &lib)
	a, b := tests.Release(t, client, "A"), tests.Release(t, client, "B")
	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/quarantine", a.ID),
		url.Values{"transfer_to": {fmt.Sprint(b.ID)}}).AssertInvalid("transfer_to")
	client.AssertDatabaseHas("releases", db.Values{"id": a.ID, "status": "ready"})
}
