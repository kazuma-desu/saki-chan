package metadata

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/models"
)

func TestPreviewExplainsAlternateTitleAndPreservesLockedFields(t *testing.T) {
	series := &models.Series{Title: "Garden", Year: new(2020), Description: new("My notes")}
	c := models.MetadataCandidate{Series: series, Title: "Niwa", Year: new(2010)}
	payload := snapshot{CandidatePayload: models.CandidatePayload{AltTitles: []string{"Garden!"}, Description: "Synopsis"}}
	p := preview(c, payload, Locks{Description: true})
	if p.Explanation.MatchedTitle != "Garden!" || p.Explanation.YearPoints != -10 || p.Explanation.Score != 0.9 {
		t.Fatalf("unexpected score: %+v", p.Explanation)
	}
	if len(p.Changes) != 3 || !p.Changes[0].Locked || p.Changes[1] != (Change{"description", "My notes", "Synopsis", true}) ||
		p.Changes[2] != (Change{"year", "2020", "2010", false}) {
		t.Fatalf("unexpected changes: %+v", p.Changes)
	}
}

func TestComicInfoReadsOnlyBoundedLocalMetadata(t *testing.T) {
	root := t.TempDir()
	xml := `<ComicInfo><Series>Garden &amp; Sky</Series><Title>Volume 2</Title><Year>2020</Year>
		<Writer>One, Two</Writer><Genre>Adventure</Genre><Web>https://example.org</Web></ComicInfo>`
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, "ComicInfo.xml"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(xml)
	d, err := readSidecar(root, ".")
	if err != nil || d.Title != "Garden & Sky" || d.Year != 2020 || d.URL != "" || len(d.Creators) != 2 ||
		d.Creators[1].Name != "Two" || len(d.Tags) != 1 || d.Tags[0] != "Adventure" {
		t.Fatalf("sidecar: %+v, %v", d, err)
	}
	for _, body := range []string{
		xml + strings.Repeat(" ", maxSidecar), xml + xml, "<Other><Series>X</Series></Other>",
		"<!DOCTYPE ComicInfo>" + xml, "<ComicInfo/>", xml + "junk", strings.Repeat("<x>", 40) + xml + strings.Repeat("</x>", 40),
	} {
		write(body)
		if _, err := readSidecar(root, "."); err == nil {
			t.Errorf("accepted invalid document starting %.40q", body)
		}
	}
}

func TestComicInfoRejectsSymlinksAndEscapingDirectories(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	path := filepath.Join(outside, "ComicInfo.xml")
	if err := os.WriteFile(path, []byte("<ComicInfo><Series>Other</Series></ComicInfo>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(root, "ComicInfo.xml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(root, outside)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{".", "linked", rel} {
		if _, err := readSidecar(root, dir); err == nil {
			t.Fatalf("read outside library via %s", dir)
		}
	}
}
