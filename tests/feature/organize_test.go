package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestOrganizeIsPlannedAppliedAndReverted(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := tests.Library(t, client, map[string][]byte{
		"incoming/alpha_v01.cbz": tests.CBZ(t, map[string][]byte{"1.png": []byte("one")}),
		"incoming/alpha_v02.cbz": tests.CBZ(t, map[string][]byte{"1.png": []byte("two")}),
	})
	tests.Scan(t, client, &lib)
	if err := os.WriteFile(filepath.Join(lib.Path, "keep.txt"), []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}

	client.From("/organize").Post("/organize", url.Values{"library_id": {fmt.Sprint(lib.ID)}, "template": {"Volumes only"}}).AssertInvalid("template")

	response := client.Post("/organize", url.Values{"library_id": {fmt.Sprint(lib.ID)}, "template": {"{series}/{series} {volume}"}})
	batch, err := model.Query[models.OrganizeBatch]().WhereEq("library_id", lib.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirectToRoute("organize.show", "batch", batch.ID)
	client.AssertDatabaseHas("organize_moves", db.Values{"organize_batch_id": batch.ID, "from_path": "incoming/alpha_v01.cbz", "to_path": "incoming/incoming v01.cbz", "status": "planned"})
	if _, err := os.Stat(filepath.Join(lib.Path, "incoming", "alpha_v01.cbz")); err != nil {
		t.Fatal("planning must not move anything")
	}

	client.From("/organize").Post(fmt.Sprintf("/organize/%d/application", batch.ID), nil).AssertRedirect("/organize")
	client.AssertDatabaseHas("organize_batches", db.Values{"id": batch.ID, "status": "applied"})
	client.AssertDatabaseHas("releases", db.Values{"path": "incoming/incoming v02.cbz"})
	if _, err := os.Stat(filepath.Join(lib.Path, "incoming", "incoming v01.cbz")); err != nil {
		t.Fatal("apply did not move the file")
	}
	if result := tests.Scan(t, client, &lib); result.Missing != 0 || result.Added != 0 {
		t.Fatalf("catalog drifted from disk after organize: %+v", result)
	}

	client.From("/organize").Post(fmt.Sprintf("/organize/%d/reversion", batch.ID), nil).AssertRedirect("/organize")
	client.AssertDatabaseHas("organize_batches", db.Values{"id": batch.ID, "status": "reverted"})
	client.AssertDatabaseHas("releases", db.Values{"path": "incoming/alpha_v01.cbz"})
	if _, err := os.Stat(filepath.Join(lib.Path, "incoming", "alpha_v02.cbz")); err != nil {
		t.Fatal("revert did not restore the file")
	}
	if body, _ := os.ReadFile(filepath.Join(lib.Path, "keep.txt")); string(body) != "untouched" {
		t.Fatal("organize touched an unrelated file")
	}

	client.From("/organize").Post(fmt.Sprintf("/organize/%d/reversion", batch.ID), nil).AssertForbidden()
	client.Get(fmt.Sprintf("/organize/%d", batch.ID)).AssertOK().AssertInertia("Organize/Show")
}

func TestOrganizeSkipsConflictingTargets(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := tests.Library(t, client, map[string][]byte{
		"Alpha/a v01.cbz":      tests.CBZ(t, map[string][]byte{"1.png": []byte("one")}),
		"Alpha/a volume 1.cbz": tests.CBZ(t, map[string][]byte{"1.png": []byte("uno")}),
		"Alpha/Alpha v02.cbz":  tests.CBZ(t, map[string][]byte{"1.png": []byte("two")}),
	})
	tests.Scan(t, client, &lib)

	client.Post("/organize", url.Values{"library_id": {fmt.Sprint(lib.ID)}, "template": {"{series}/{series} {volume}"}})

	client.AssertDatabaseHas("organize_moves", db.Values{"status": "planned", "to_path": "Alpha/Alpha v01.cbz"})
	client.AssertDatabaseHas("organize_moves", db.Values{"status": "skipped", "to_path": "Alpha/Alpha v01.cbz"})
}
