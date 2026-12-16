package library

import (
	"testing"

	"app/models"
)

func TestParseName(t *testing.T) {
	cases := []struct {
		in       string
		title    string
		kind     models.WorkKind
		number   float64
		language string
		year     int
		circle   string
		artist   string
	}{
		{in: "Hoshi no Tabi v01.cbz", title: "Hoshi no Tabi", kind: models.Volume, number: 1},
		{in: "Hoshi no Tabi Vol. 12 (2020) (Digital).cbz", title: "Hoshi no Tabi", kind: models.Volume, number: 12, year: 2020},
		{in: "Clockwork_Garden_c012.5", title: "Clockwork Garden", kind: models.Chapter, number: 12.5},
		{in: "Clockwork Garden Chapter 7", title: "Clockwork Garden", kind: models.Chapter, number: 7},
		{in: "Some Series 042", title: "Some Series", kind: models.Chapter, number: 42},
		{in: "[Moonlit Circle (Aoi Sora)] Summer Letters (2019) [English].cbz", title: "Summer Letters", kind: models.OneShot, language: "en", year: 2019, circle: "Moonlit Circle", artist: "Aoi Sora"},
		{in: "[English] Plain Title.zip", title: "Plain Title", kind: models.OneShot, language: "en"},
		{in: "Vol 03", title: "", kind: models.Volume, number: 3},
	}

	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			p := ParseName(tc.in)
			if p.Title != tc.title || p.Kind != tc.kind || p.Language != tc.language || p.Year != tc.year || p.Circle != tc.circle || p.Artist != tc.artist {
				t.Fatalf("got %+v", p)
			}
			if tc.number == 0 && p.Number != nil || tc.number != 0 && (p.Number == nil || *p.Number != tc.number) {
				t.Fatalf("number = %v, want %v", p.Number, tc.number)
			}
		})
	}
}

func TestSeriesKeyIgnoresPunctuationAndCase(t *testing.T) {
	if SeriesKey("Hoshi-no  Tabi!") != SeriesKey("hoshi no tabi") {
		t.Fatal("keys differ")
	}
	if SortTitle("The Clockwork Garden") != "clockwork garden" {
		t.Fatalf("sort title %q", SortTitle("The Clockwork Garden"))
	}
}

func TestRenderPath(t *testing.T) {
	year := 2019
	vol := 2.0
	series := &models.Series{Title: "Hoshi: no/Tabi?", Year: &year}
	work := &models.Work{Kind: models.Volume, Number: &vol, Title: "Volume 2"}
	release := &models.Release{Kind: "archive", Path: "x/whatever.CBZ"}

	got := RenderPath("{series}/{series} {volume} ({year})", series, work, release)
	if got != "Hoshi noTabi/Hoshi noTabi v02 (2019).cbz" {
		t.Fatalf("got %q", got)
	}

	escape := RenderPath("../../{series}", series, work, release)
	if escape != "Hoshi noTabi.cbz" {
		t.Fatalf("template escaped the library: %q", escape)
	}
}
