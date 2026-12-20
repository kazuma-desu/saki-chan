package library

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanFingerprintDetectsChangesBelowNewestPage(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Volume")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"2.jpg", "10.jpg"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(1700000000+int64(i), 0)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	scan := func() candidate {
		t.Helper()
		found, err := discover(t.Context(), root)
		if err != nil || len(found) != 1 {
			t.Fatalf("discovered %+v: %v", found, err)
		}
		return found[0]
	}
	before := scan()
	if err := os.WriteFile(filepath.Join(dir, ".hidden.png"), []byte("ignored"), 0o644); err != nil {
		t.Fatal(err)
	}
	if scan() != before {
		t.Fatal("hidden file changed the scan")
	}
	page := filepath.Join(dir, "2.jpg")
	stamp := time.Unix(1700000000, 500000000)
	if err := os.Chtimes(page, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	touched := scan()
	if touched.fingerprint == before.fingerprint || touched.size != before.size || !touched.modified.Equal(before.modified) {
		t.Fatal("non-newest page change must affect only the fingerprint")
	}
	if err := os.Rename(page, filepath.Join(dir, "11.jpg")); err != nil {
		t.Fatal(err)
	}
	if scan().fingerprint == touched.fingerprint {
		t.Fatal("page reorder missed")
	}
}
