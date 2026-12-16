package feature_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/catalog"
	"app/models"
	"app/tests"
)

func TestTheOperationsPageReportsStatsAndIntegrity(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	if err := os.Remove(filepath.Join(lib.Path, "Beta c001.cbz")); err != nil {
		t.Fatal(err)
	}

	client.Get("/operations").AssertOK().AssertInertia("Operations/Index").
		AssertProp("stats.releases", 3).
		AssertProp("stats.series", 2).
		AssertDeferred("issues")

	issues, err := catalog.Integrity(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Kind != "vanished" || issues[0].Subject != "Beta c001.cbz" {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestTheExportHasNoSecretsAndImportsBackIdempotently(t *testing.T) {
	client, user := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	ctx := client.Context()
	release := tests.Release(t, client, "Alpha/Alpha v01")
	if _, _, err := model.UpdateOrCreate[models.ReadingProgress](ctx, db.Values{"profile_id": tests.Profile(t, client, "Ren").ID, "release_id": release.ID}, db.Values{"series_id": release.SeriesID, "page": 2, "page_count": 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into provider_credentials (provider, enabled, api_key, created_at, updated_at) values ('mangaupdates', true, 'enc-secret', now(), now())"); err != nil {
		t.Fatal(err)
	}

	client.Get("/operations/export").AssertOK().AssertDownload("saki-catalog-" + client.Now().Format("2006-01-02") + ".json")

	var buf bytes.Buffer
	if err := catalog.Export(ctx, &buf); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"enc-secret", user.Password, user.Email} {
		if strings.Contains(buf.String(), secret) {
			t.Fatalf("export leaked %q", secret)
		}
	}
	var doc catalog.Document
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Series) != 2 || len(doc.Releases) != 3 || len(doc.Profiles) != 1 {
		t.Fatalf("doc %d series %d releases %d profiles", len(doc.Series), len(doc.Releases), len(doc.Profiles))
	}

	if _, err := db.Exec(ctx, "delete from series"); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("releases", 0)

	for range 2 {
		result, err := catalog.Import(ctx, bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		if result.Series != 2 || result.Releases != 3 {
			t.Fatalf("result %+v", result)
		}
	}

	client.AssertDatabaseCount("series", 2)
	client.AssertDatabaseCount("releases", 3)
	client.AssertDatabaseCount("reading_progress", 1)
	client.AssertDatabaseHas("releases", db.Values{"path": "Alpha/Alpha v01", "status": "pending", "content_hash": *release.ContentHash})
}

func TestImportRejectsForeignFiles(t *testing.T) {
	client, _ := tests.SignedIn(t)

	if _, err := catalog.Import(client.Context(), strings.NewReader(`{"format":"something-else","version":1}`)); err == nil {
		t.Fatal("expected an error")
	}
}
