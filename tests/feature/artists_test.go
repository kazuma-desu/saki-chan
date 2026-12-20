package feature_test

import (
	"testing"

	"app/library"
	"app/tests"
)

func TestArtistsGroupCreditsAndFilterTheLibrary(t *testing.T) {
	client, _ := tests.SignedIn(t)
	for _, title := range []string{"Summer Letters", "Paper Lanterns", "Clockwork Garden"} {
		series := seriesNamed(t, client, title)
		if title == "Clockwork Garden" {
			continue
		}
		for _, role := range []string{"artist", "writer"} {
			if err := library.AttachCreator(client.Context(), series.ID, "Aoi & Co", role); err != nil {
				t.Fatal(err)
			}
		}
	}

	client.Get("/artists?q=aOI").AssertOK().AssertInertia("Artists/Index").
		AssertProp("artists.total", 1).AssertProp("artists.data.0.series_count", 2).
		AssertProp("artists.data.0.roles", "artist, writer")
	client.Get("/artists?q=other").AssertOK().AssertProp("artists.total", 0)
	client.Get("/library?artist=Aoi+%26+Co").AssertOK().AssertProp("series.total", 2)
	client.Get("/library?artist=Aoi+%26+Co&q=summer").AssertOK().
		AssertProp("series.total", 1).AssertProp("series.data.0.title", "Summer Letters")
}
