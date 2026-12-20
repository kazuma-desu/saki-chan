package feature_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/catalog"
	"app/library"
	"app/models"
	"app/tests"
)

func TestCatalogRestoresVerifiedQuarantineWithoutMovingMedia(t *testing.T) {
	client, _ := tests.SignedIn(t)
	ctx := client.Context()
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	local := tests.Release(t, client, "Beta c001.cbz")
	if err := library.Quarantine(ctx, &lib, &local); err != nil {
		t.Fatal(err)
	}
	var backup bytes.Buffer
	if err := catalog.Export(ctx, &backup); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(backup.Bytes(), []byte(lib.QuarantineDir())) {
		t.Fatal("export included physical quarantine path")
	}
	result, err := catalog.Import(ctx, bytes.NewReader(backup.Bytes()))
	if err != nil || result.Preserved != 1 {
		t.Fatalf("existing quarantine: %+v, %v", result, err)
	}
	client.AssertDatabaseHas("releases", db.Values{"id": local.ID, "status": models.Quarantined, "quarantine_path": *local.QuarantinePath})
	if err := model.Delete(ctx, &local); err != nil {
		t.Fatal(err)
	}
	result, err = catalog.Import(ctx, bytes.NewReader(backup.Bytes()))
	if err != nil || result.Recovered != 1 {
		t.Fatalf("recovery: %+v, %v", result, err)
	}
	restored := tests.Release(t, client, local.Path)
	if restored.ID == local.ID || restored.QuarantinePath == nil || *restored.QuarantinePath != *local.QuarantinePath {
		t.Fatalf("recovered release: %+v", restored)
	}
	if err := library.Restore(ctx, &lib, &restored); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("releases", db.Values{"id": restored.ID, "status": models.Ready, "quarantine_path": nil})
}

func TestCatalogImportReportsReferencesAndRestoresOnlySelectedSettings(t *testing.T) {
	client, _ := tests.SignedIn(t)
	ctx := client.Context()
	local, err := models.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	doc := catalog.Document{Format: "saki-catalog", Version: catalog.FormatVersion,
		Settings: catalog.Settings{NamingTemplate: "restored/{title}", AutoLinkThreshold: 0.95},
		Releases: []catalog.Release{{Path: "unknown.cbz"}},
		Profiles: []catalog.Profile{{Name: "Reader", Color: "#aaaaaa", Favorites: []string{"unknown"},
			Progress: []catalog.Progress{{}}, Bookmarks: []catalog.Bookmark{{}},
			Collections: []catalog.Collection{{Name: "Unresolved", Series: []string{"unknown"}}}}}}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	result, err := catalog.Import(ctx, bytes.NewReader(data))
	if err != nil || result.Created != 2 || result.Unresolved != 5 || result.Skipped != 5 || result.SettingsRestored {
		t.Fatalf("default import: %+v, %v", result, err)
	}
	client.AssertDatabaseHas("app_settings", db.Values{"id": local.ID, "naming_template": local.NamingTemplate})
	result, err = catalog.ImportWithOptions(ctx, bytes.NewReader(data), catalog.ImportOptions{RestoreSettings: true})
	if err != nil || !result.SettingsRestored || result.Created != 0 || result.Updated != 1 || result.Unchanged != 2 {
		t.Fatalf("explicit restore: %+v, %v", result, err)
	}
	client.AssertDatabaseHas("app_settings", db.Values{"id": local.ID, "naming_template": doc.Settings.NamingTemplate, "onboarded_at": local.OnboardedAt})
}

func TestCatalogExportCrossesMultipleBatches(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if _, err := db.Exec(ctx, `insert into libraries (name, path, created_at, updated_at)
		select 'shelf-' || n, '/shelf/' || n, now(), now() from generate_series(1,300) as n order by n`); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := catalog.Export(ctx, &out); err != nil {
		t.Fatal(err)
	}
	var doc catalog.Document
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Libraries) != 300 {
		t.Fatalf("exported %d libraries", len(doc.Libraries))
	}
	for i, lib := range doc.Libraries {
		if lib.Path != filepath.Join("/shelf", fmt.Sprint(i+1)) {
			t.Fatalf("library %d: %+v", i, lib)
		}
	}
}
