package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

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
