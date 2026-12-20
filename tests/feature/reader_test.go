package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/tests"
)

func TestTheReaderSharesSavedProgressAndTheNextReleaseSize(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	first := tests.Release(t, client, "Alpha/Alpha v01")
	second := tests.Release(t, client, "Alpha/Alpha v02.cbz")

	client.Get(fmt.Sprintf("/releases/%d/read", first.ID)).AssertOK().AssertPropMissing("saved.page")

	client.PutJSON(fmt.Sprintf("/releases/%d/progress", first.ID), map[string]int{"page": 2}).AssertNoContent()

	client.Get(fmt.Sprintf("/releases/%d/read", first.ID)).AssertOK().AssertInertia("Reader/Show").
		AssertProp("saved.page", 2).
		AssertProp("saved.completed", true).
		AssertProp("startPage", 0).
		AssertProp("next.id", second.ID).
		AssertProp("next.page_count", 2)
}

func TestReplayedOfflineProgressNeverOverwritesNewerReading(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	release := tests.Release(t, client, "Alpha/Alpha v01")
	url := fmt.Sprintf("/releases/%d/progress", release.ID)

	client.PutJSON(url, map[string]int{"page": 1}).AssertNoContent()

	client.PutJSON(url, map[string]any{"page": 0, "read_at": time.Now().Add(-time.Hour)}).AssertNoContent()
	client.AssertDatabaseHas("reading_progress", db.Values{"release_id": release.ID, "page": 1})

	client.PutJSON(url, map[string]any{"page": 2, "read_at": time.Now().Add(time.Minute)}).AssertNoContent()
	client.AssertDatabaseHas("reading_progress", db.Values{"release_id": release.ID, "page": 2, "completed": true})
}

func TestQueuedOfflineProgressIsSavedWhenNothingWasRead(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	release := tests.Release(t, client, "Alpha/Alpha v01")

	client.PutJSON(fmt.Sprintf("/releases/%d/progress", release.ID), map[string]any{"page": 1, "read_at": time.Now().Add(-time.Hour)}).
		AssertNoContent()
	client.AssertDatabaseHas("reading_progress", db.Values{"release_id": release.ID, "page": 1, "completed": false})
}

func TestStaleReaderTabCannotReplayIntoAnotherProfile(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	release := tests.Release(t, client, "Alpha/Alpha v01")
	ren := tests.Profile(t, client, "Ren")
	mika := tests.Profile(t, client, "Mika")
	client.Post(fmt.Sprintf("/profiles/%d/selection", mika.ID), nil)
	client.PutJSON(fmt.Sprintf("/releases/%d/progress", release.ID), map[string]any{
		"profile_id": ren.ID, "page": 2, "read_at": time.Now(),
	}).AssertStatus(409)
	client.AssertDatabaseCount("reading_progress", 0)
}
