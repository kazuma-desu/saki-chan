package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/library"
	"app/models"
	"app/tests"
)

func TestMixedFolderCannotBeQuarantinedOrOrganized(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := tests.Library(t, client, map[string][]byte{
		"Alpha/v01/1.jpg":        []byte("page"),
		"Alpha/v01/other/1.jpg":  []byte("nested release"),
		"Alpha/v02/1.jpg":        []byte("another page"),
		"Alpha/v02/.private.jpg": []byte("hidden"),
	})
	tests.Scan(t, client, &lib)
	if _, err := library.Plan(client.Context(), &lib, "Sorted/{series}/{title}"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"Alpha/v01", "Alpha/v02"} {
		r := tests.Release(t, client, path)
		client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/quarantine", r.ID), nil).AssertInvalid("release")
		client.AssertDatabaseHas("organize_moves", db.Values{"release_id": r.ID, "status": library.MoveSkipped})
		if _, err := os.Stat(filepath.Join(lib.Path, path, "1.jpg")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPurgeRefusesMixedQuarantineBeforeRemovingAnyPage(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib, folder, _ := duplicateLibrary(t, client)
	if err := library.Quarantine(client.Context(), &lib, &folder); err != nil {
		t.Fatal(err)
	}
	folder = tests.Release(t, client, folder.Path)
	if err := os.WriteFile(filepath.Join(*folder.QuarantinePath, "notes.txt"), []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	client.From("/duplicates").Post(fmt.Sprintf("/releases/%d/purge", folder.ID),
		url.Values{"confirm": {folder.Name()}}).AssertInvalid("release")
	client.AssertModelExists(&folder)
	for _, name := range []string{"1.png", "2.png", "notes.txt"} {
		if _, err := os.Stat(filepath.Join(*folder.QuarantinePath, name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestQuarantineAndRestoreResumeAfterRename(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib, folder, _ := duplicateLibrary(t, client)
	original := library.Abs(&lib, &folder)
	held := filepath.Join(lib.QuarantineDir(), fmt.Sprintf("%d-%s", folder.ID, folder.Name()))
	if err := os.Mkdir(lib.QuarantineDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(original, held); err != nil {
		t.Fatal(err)
	}
	if err := library.Quarantine(client.Context(), &lib, &folder); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("releases", db.Values{"id": folder.ID, "quarantine_path": held, "status": "quarantined"})
	if err := os.Rename(held, original); err != nil {
		t.Fatal(err)
	}
	folder = tests.Release(t, client, folder.Path)
	if err := library.Restore(client.Context(), &lib, &folder); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("releases", db.Values{"id": folder.ID, "status": "ready", "quarantine_path": nil})
}

func TestOrganizeResumesRenamesAndRechecksFolderAtExecution(t *testing.T) {
	client, _ := tests.SignedIn(t)
	ctx := client.Context()
	lib := tests.Library(t, client, map[string][]byte{"Alpha/v01/1.png": []byte("one")})
	tests.Scan(t, client, &lib)
	batch, err := library.Plan(ctx, &lib, "Sorted/{series}/{title}")
	if err != nil {
		t.Fatal(err)
	}
	move, err := model.Query[models.OrganizeMove]().WhereEq("organize_batch_id", batch.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	from, to := filepath.Join(lib.Path, move.FromPath), filepath.Join(lib.Path, move.ToPath)
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(from, to); err != nil {
		t.Fatal(err)
	}
	quiet := func(int, int, string) error { return nil }
	if err := library.Apply(ctx, &batch, quiet); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("releases", db.Values{"id": *move.ReleaseID, "path": move.ToPath})
	if err := os.MkdirAll(filepath.Dir(from), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(to, from); err != nil {
		t.Fatal(err)
	}
	if err := library.Revert(ctx, &batch, quiet); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("releases", db.Values{"id": *move.ReleaseID, "path": move.FromPath})
	client.AssertDatabaseHas("organize_moves", db.Values{"id": move.ID, "status": library.MoveReverted})

	next, err := library.Plan(ctx, &lib, batch.Template)
	if err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(from, "notes.txt")
	if err := os.WriteFile(notes, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := library.Apply(ctx, &next, quiet); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("organize_moves", db.Values{"organize_batch_id": next.ID, "status": library.MoveFailed})
	if _, err := os.Stat(notes); err != nil {
		t.Fatal(err)
	}
}
