package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestAdminCreateBootstrapsTheAccount(t *testing.T) {
	client := tests.New(t)

	client.Command("admin:create --name=Ren --email=ren@example.com --password=long-enough-secret").AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"email": "ren@example.com"})
	client.AssertDatabaseHas("profiles", db.Values{"name": "Ren"})

	client.Command("admin:create --name=Ren --email=ren@example.com --password=long-enough-secret").AssertFailed()
	client.Command("admin:create --name=X --email=bad --password=short").AssertFailed()
	client.AssertDatabaseCount("users", 1)
}

func TestLibraryCommandsAddAndScan(t *testing.T) {
	client := tests.New(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Solo v01.cbz"), tests.CBZ(t, map[string][]byte{"1.png": []byte("x")}), 0o644); err != nil {
		t.Fatal(err)
	}

	client.Command("library:add --name=Shelf " + root).AssertSuccessful()
	client.Command("library:scan --sync").AssertSuccessful().AssertErrorOutputContains("1 found, 1 new")

	client.AssertDatabaseHas("releases", db.Values{"path": "Solo v01.cbz", "status": "ready"})
	client.Command("library:add /nope/never").AssertFailed()
}

func TestCatalogExportCommandWritesAFile(t *testing.T) {
	client := tests.New(t)
	out := filepath.Join(t.TempDir(), "catalog.json")

	client.Command("catalog:export " + out).AssertSuccessful()
	client.Command("catalog:import " + out).AssertSuccessful()

	if info, err := os.Stat(out); err != nil || info.Size() == 0 {
		t.Fatalf("export file: %v", err)
	}
}
