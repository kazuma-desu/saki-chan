package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestMergeAndSplitKeepReleasesAndProfileHistoryAcrossScans(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := tests.Library(t, client, map[string][]byte{
		"Alpha v01/1.png": []byte("original"),
		"Beta v01/1.png":  []byte("alternate"),
		"Beta v02/1.png":  []byte("second"),
	})
	tests.Scan(t, client, &lib)
	a := tests.Release(t, client, "Alpha v01")
	b := tests.Release(t, client, "Beta v01")
	second := tests.Release(t, client, "Beta v02")
	client.Get("/library").AssertOK()
	client.Put(fmt.Sprintf("/series/%d/metadata-locks", a.SeriesID), url.Values{"year": {"1"}}).AssertValid()
	client.Put(fmt.Sprintf("/series/%d/metadata-locks", b.SeriesID), url.Values{"tags": {"1"}}).AssertValid()
	client.Post(fmt.Sprintf("/series/%d/favorite", a.SeriesID), nil).AssertValid()
	client.Post(fmt.Sprintf("/series/%d/favorite", b.SeriesID), nil).AssertValid()
	other := tests.Profile(t, client, "Mika")
	ctx := client.Context()
	collection := models.Collection{ProfileID: other.ID, Name: "Keep"}
	if err := model.Create(ctx, &collection); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into collection_series (collection_id, series_id) values (?, ?)", collection.ID, b.SeriesID); err != nil {
		t.Fatal(err)
	}
	progress := models.ReadingProgress{ProfileID: other.ID, SeriesID: b.SeriesID, ReleaseID: second.ID, PageCount: 1, Completed: true}
	if err := model.Create(ctx, &progress); err != nil {
		t.Fatal(err)
	}
	bookmark := models.Bookmark{ProfileID: other.ID, ReleaseID: b.ID}
	if err := model.Create(ctx, &bookmark); err != nil {
		t.Fatal(err)
	}
	client.Post(fmt.Sprintf("/series/%d/merges", b.SeriesID), url.Values{"target_id": {fmt.Sprint(a.SeriesID)}}).
		AssertRedirect(fmt.Sprintf("/series/%d", a.SeriesID))
	client.AssertDatabaseCount("series", 1)
	client.AssertDatabaseCount("favorites", 1)
	client.AssertDatabaseHas("releases", db.Values{"id": b.ID, "work_id": a.WorkID, "series_id": a.SeriesID})
	client.AssertDatabaseHas("reading_progress", db.Values{"id": progress.ID, "series_id": a.SeriesID})
	client.AssertModelExists(&bookmark)

	client.Post(fmt.Sprintf("/series/%d/splits", a.SeriesID), url.Values{
		"title": {"The Sequel"}, "work_ids[]": {fmt.Sprint(second.WorkID)},
	}).AssertValid()
	target, err := model.Query[models.Series]().WhereEq("key", "the sequel").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tests.Scan(t, client, &lib)
	client.AssertDatabaseCount("series", 2)
	client.AssertDatabaseCount("works", 2)
	client.AssertDatabaseCount("releases", 3)
	client.AssertDatabaseHas("releases", db.Values{"id": second.ID, "work_id": second.WorkID, "series_id": target.ID})
	client.AssertDatabaseHas("reading_progress", db.Values{"id": progress.ID, "series_id": target.ID, "completed": true})
	for _, id := range []int64{a.SeriesID, target.ID} {
		client.Get(fmt.Sprintf("/series/%d", id)).AssertOK().AssertProp("metadataLocks.year", true).AssertProp("metadataLocks.tags", true)
		client.AssertDatabaseHas("collection_series", db.Values{"collection_id": collection.ID, "series_id": id})
		client.AssertDatabaseHas("favorites", db.Values{"series_id": id})
	}
	client.Get(fmt.Sprintf("/releases/%d/pages/0", b.ID)).AssertSee("alternate")
}

func TestSeriesConflictsDoNotPartiallyMoveWorks(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	a := tests.Release(t, client, "Alpha/Alpha v01")
	b := tests.Release(t, client, "Beta c001.cbz")
	path := fmt.Sprintf("/series/%d", a.SeriesID)
	client.Post(path+"/merges", url.Values{"target_id": {fmt.Sprint(a.SeriesID)}}).AssertInvalid("target_id")
	client.Post(path+"/splits", url.Values{"title": {"New"}, "work_ids[]": {fmt.Sprint(b.WorkID)}}).AssertInvalid("work_ids")
	client.Post(path+"/splits", url.Values{"title": {"BETA!"}, "work_ids[]": {fmt.Sprint(a.WorkID)}}).AssertInvalid("title")
	for _, r := range []models.Release{a, b} {
		client.Post(fmt.Sprintf("/series/%d/cover", r.SeriesID), url.Values{"release_id": {fmt.Sprint(r.ID)}, "page": {"0"}}).AssertValid()
	}
	client.Post(path+"/merges", url.Values{"target_id": {fmt.Sprint(b.SeriesID)}}).AssertInvalid("target_id")
	client.AssertDatabaseCount("series", 2)
	client.AssertDatabaseCount("series_covers", 2)
	client.AssertDatabaseHas("works", db.Values{"id": a.WorkID, "series_id": a.SeriesID})
	client.AssertDatabaseHas("works", db.Values{"id": b.WorkID, "series_id": b.SeriesID})
}

func TestBulkChangesAreAdditiveAndRejectStaleSelections(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	a := tests.Release(t, client, "Alpha/Alpha v01")
	b := tests.Release(t, client, "Beta c001.cbz")
	client.From("/library").Put("/series/bulk", url.Values{
		"series_ids[]": {fmt.Sprint(a.SeriesID)}, "status": {"Finished"}, "tags": {"First"},
	}).AssertRedirectBack()
	client.Put("/series/bulk", url.Values{
		"series_ids[]": {fmt.Sprint(a.SeriesID), fmt.Sprint(b.SeriesID)}, "language": {"en"}, "tags": {"New, New"},
	}).AssertValid()
	client.Put("/series/bulk", url.Values{
		"series_ids[]": {fmt.Sprint(a.SeriesID), "9223372036854775807"}, "status": {"Changed"},
	}).AssertInvalid("series_ids")
	client.AssertDatabaseHas("series", db.Values{"id": a.SeriesID, "status": "Finished", "language": "en"})
	client.AssertDatabaseHas("series", db.Values{"id": b.SeriesID, "status": nil, "language": "en"})
	client.AssertDatabaseCount("series_tag", 3)
}

func TestCoversRequireReadableOwnPagesOrValidUploads(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	a := tests.Release(t, client, "Alpha/Alpha v01")
	b := tests.Release(t, client, "Beta c001.cbz")
	path := fmt.Sprintf("/series/%d/cover", a.SeriesID)
	client.Post(path, url.Values{"release_id": {fmt.Sprint(b.ID)}, "page": {"0"}}).AssertInvalid("page")
	client.Post(path, url.Values{"release_id": {fmt.Sprint(a.ID)}, "page": {"3"}}).AssertInvalid("page")
	client.Post(path, url.Values{"release_id": {fmt.Sprint(a.ID)}, "page": {"1"}}).AssertValid()
	client.Get(path).AssertOK().AssertSee("alpha-two")
	client.Upload(path, nil, webtest.FakeFile("image", "bad.png", 1)).AssertInvalid("image")
	client.Get(path).AssertOK().AssertSee("alpha-two")
	client.Upload(path, nil, webtest.FakeImage("image", "cover.png", 80, 100)).AssertValid()
	client.Get(path).AssertOK().AssertHeader("Content-Type", "image/png").AssertHeader("X-Content-Type-Options", "nosniff")
	client.Delete(path).AssertValid()
	client.Get(path).AssertOK().AssertSee("alpha-one")
}
