package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/catalog"
	"app/models"
	"app/tests"
)

func TestSmartShelvesTrackWorksAcrossEditionsAndProfiles(t *testing.T) {
	client, _ := tests.SignedIn(t)
	_, folder, _ := duplicateLibrary(t, client)
	client.Get("/library?reading=unread&recent=1").AssertOK().AssertProp("series.total", 1)
	path := fmt.Sprintf("/releases/%d/progress", folder.ID)
	client.PutJSON(path, map[string]int{"page": 0}).AssertNoContent()
	client.Get("/library?reading=reading").AssertOK().AssertProp("series.total", 1)
	client.PutJSON(path, map[string]int{"page": 1}).AssertNoContent()
	client.Get("/library?reading=finished").AssertOK().AssertProp("series.total", 1)
	client.Get("/library?reading=reading").AssertOK().AssertProp("series.total", 0)
	other := tests.Profile(t, client, "Mika")
	client.Post(fmt.Sprintf("/profiles/%d/selection", other.ID), nil)
	client.Get("/library?reading=unread").AssertOK().AssertProp("series.total", 1)
	client.Travel(31 * 24 * time.Hour)
	client.Post(fmt.Sprintf("/profiles/%d/selection", other.ID), nil).AssertRedirectToRoute("dashboard")
	client.Get("/library?recent=1").AssertOK().AssertProp("series.total", 0)
}

func TestVolumeGapsReportRangesWithoutCountingChapters(t *testing.T) {
	client := tests.New(t)
	lib := tests.Library(t, client, map[string][]byte{
		"Stars/Stars v01/1.jpg":  []byte("a"),
		"Stars/Stars v04/1.jpg":  []byte("b"),
		"Stars/Stars c008/1.jpg": []byte("c"),
	})
	tests.Scan(t, client, &lib)
	issues, err := catalog.Integrity(client.Context())
	if err != nil || len(issues) != 1 || issues[0].Kind != "volume-gap" || issues[0].Detail != "No readable copy for volume numbers: 2–3" {
		t.Fatalf("volume gaps: %+v, %v", issues, err)
	}
}

func TestCollectionPickerExcludesMembersAndRequiresOwnership(t *testing.T) {
	client, _ := tests.SignedIn(t)
	book := seriesNamed(t, client, "Summer Letters")
	seriesNamed(t, client, "Clockwork Garden")
	shelf := models.Collection{ProfileID: tests.Profile(t, client, "Ren").ID, Name: "Weekend"}
	if err := model.Create(client.Context(), &shelf); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/collections/%d/series", shelf.ID)
	client.Get(path+"?q=summer").AssertOK().AssertProp("series.total", 1).AssertProp("series.data.0.id", book.ID)
	client.From(path).Post(path, url.Values{"series_id": {fmt.Sprint(book.ID)}}).AssertRedirect(path)
	client.Get(path).AssertOK().AssertProp("series.total", 1).AssertProp("series.data.0.title", "Clockwork Garden")
	client.Get("/collections").AssertOK().AssertProp("collections.0.series.0.title", book.Title)

	other := tests.Profile(t, client, "Mika")
	client.Post(fmt.Sprintf("/profiles/%d/selection", other.ID), nil)
	client.Get(path).AssertNotFound()
	client.Get("/collections").AssertOK().AssertPropMissing("collections.0")
}
