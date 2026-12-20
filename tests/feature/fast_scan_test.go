package feature_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/library"
	"app/models"
	"app/tests"
)

func TestRescanPreservesManualGroupingAndSkipsUnchangedRows(t *testing.T) {
	client := tests.New(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	const path = "Alpha/Alpha v01"
	r := tests.Release(t, client, path)
	target := tests.Release(t, client, "Beta c001.cbz")
	if err := model.Update(client.Context(), &r, db.Values{
		"series_id": target.SeriesID, "work_id": target.WorkID, "language": "fr", "preferred": true,
	}); err != nil {
		t.Fatal(err)
	}
	before := tests.Release(t, client, path)
	client.Travel(time.Hour)
	tests.Scan(t, client, &lib)
	if after := tests.Release(t, client, path); !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatal("unchanged release was rewritten")
	}

	dir := library.Abs(&lib, &r)
	if err := os.Rename(filepath.Join(dir, "1.png"), filepath.Join(dir, "11.png")); err != nil {
		t.Fatal(err)
	}
	result := tests.Scan(t, client, &lib)
	after := tests.Release(t, client, path)
	if result.Changed != 1 || after.PagesHash == nil || *after.PagesHash == *before.PagesHash {
		t.Fatalf("page reorder was not rehashed: %+v", result)
	}
	client.AssertDatabaseHas("releases", db.Values{
		"id": r.ID, "series_id": target.SeriesID, "work_id": target.WorkID, "language": "fr", "preferred": true,
	})
}

func TestScanLeavesReplacementAndQuarantinedOriginalSeparate(t *testing.T) {
	client := tests.New(t)
	lib := tests.Library(t, client, map[string][]byte{"Book.cbz": []byte("original")})
	tests.Scan(t, client, &lib)
	r := tests.Release(t, client, "Book.cbz")
	if err := library.Quarantine(client.Context(), &lib, &r); err != nil {
		t.Fatal(err)
	}
	path := library.Abs(&lib, &r)
	if err := os.WriteFile(path, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	result := tests.Scan(t, client, &lib)
	if result != (library.ScanResult{Found: 1, Conflicts: 1}) {
		t.Fatalf("unexpected scan: %+v", result)
	}
	after := tests.Release(t, client, r.Path)
	if after.ID != r.ID || after.Status != models.Quarantined || after.QuarantinePath == nil || after.Size != r.Size {
		t.Fatalf("quarantine lost: %+v", after)
	}
	if err := library.Restore(client.Context(), &lib, &after); err == nil {
		t.Fatal("restore should refuse an occupied path")
	}
	for p, want := range map[string]string{path: "new", *after.QuarantinePath: "original"} {
		if got, err := os.ReadFile(p); err != nil || string(got) != want {
			t.Fatalf("%s: got %q, %v", p, got, err)
		}
	}
}

func TestHashPendingDrainsMultipleBatches(t *testing.T) {
	client := tests.New(t)
	archive := tests.CBZ(t, map[string][]byte{"1.jpg": []byte("page")})
	files := make(map[string][]byte)
	for i := range 257 {
		files[fmt.Sprintf("Book/Book c%04d.cbz", i+1)] = archive
	}
	lib := tests.Library(t, client, files)
	ctx := client.Context()
	if _, err := library.Scan(ctx, &lib, func(int, int, string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	done, err := library.HashPending(ctx, &lib, func(done, total int, _ string) error {
		if total != len(files) {
			t.Fatalf("progress %d/%d", done, total)
		}
		return nil
	})
	if err != nil || done != len(files) {
		t.Fatalf("hashed %d releases: %v", done, err)
	}
	client.AssertDatabaseMissing("releases", db.Values{"status": models.Pending})
}
