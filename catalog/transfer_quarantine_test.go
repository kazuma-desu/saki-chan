package catalog

import (
	"os"
	"path/filepath"
	"testing"

	"app/media"
	"app/models"
)

func TestRecoveryHandlesMissingCopy(t *testing.T) {
	lib := models.Library{Path: t.TempDir()}
	if err := os.MkdirAll(lib.QuarantineDir(), 0700); err != nil {
		t.Fatal(err)
	}
	hash := "content-hash"
	for _, kind := range []media.Kind{media.KindDirectory, media.KindArchive} {
		rel := Release{Path: "Shelf/Vol", Kind: string(kind), ContentHash: &hash, QuarantineName: "12-Vol"}
		if got, _, ok := verifiedQuarantine(t.Context(), lib, rel); ok {
			t.Errorf("accepted missing %s copy at %q", kind, got)
		}
	}
}

func TestRecoveryRequiresCanonicalNameAndMatchingContents(t *testing.T) {
	lib := models.Library{Path: t.TempDir()}
	dir := lib.QuarantineDir()
	path := filepath.Join(dir, "12-Vol")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "1.png"), []byte("page"), 0600); err != nil {
		t.Fatal(err)
	}
	digest, err := media.Hash(t.Context(), path, media.KindDirectory, media.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	rel := Release{Path: "Shelf/Vol", Kind: string(media.KindDirectory), ContentHash: &digest.ContentHash, QuarantineName: "12-Vol"}
	if got, _, ok := verifiedQuarantine(t.Context(), lib, rel); !ok || got != path {
		t.Fatalf("valid copy rejected: %q", got)
	}
	for _, invalid := range []string{"../12-Vol", path, "12-Other", "01-Vol"} {
		copy := rel
		copy.QuarantineName = invalid
		if _, _, ok := verifiedQuarantine(t.Context(), lib, copy); ok {
			t.Errorf("accepted %q", invalid)
		}
	}
	copy := rel
	copy.ContentHash = nil
	if _, _, ok := verifiedQuarantine(t.Context(), lib, copy); ok {
		t.Error("accepted unverified copy")
	}
	if err := os.WriteFile(filepath.Join(path, "1.png"), []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := verifiedQuarantine(t.Context(), lib, rel); ok {
		t.Error("accepted changed content")
	}
	if err := os.Rename(dir, filepath.Join(lib.Path, "other")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(lib.Path, "other"), dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "1.png"), []byte("page"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := verifiedQuarantine(t.Context(), lib, rel); ok {
		t.Error("accepted linked quarantine root")
	}
}
