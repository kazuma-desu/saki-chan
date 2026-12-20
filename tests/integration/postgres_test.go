package integration_test

import (
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPostgresClientsIsolateConcurrentWrites(t *testing.T) {
	// Given
	first := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": databaseURL}))
	second := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": databaseURL}))
	root := t.TempDir()
	start := make(chan struct{})
	results := make(chan error, 2)

	create := func(client *laraveltest.Client, name string) {
		<-start
		results <- model.Create(client.Context(), &models.Library{Name: name, Path: filepath.Join(root, name)})
	}

	// When
	go create(first, "First")
	go create(second, "Second")
	close(start)

	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}

	// Then
	first.AssertDatabaseHas("libraries", db.Values{"name": "First", "path": filepath.Join(root, "First")})
	first.AssertDatabaseCount("libraries", 1)
	second.AssertDatabaseHas("libraries", db.Values{"name": "Second", "path": filepath.Join(root, "Second")})
	second.AssertDatabaseCount("libraries", 1)
}

func TestPostgresUniqueLibraryPathIsEnforced(t *testing.T) {
	// Given
	client := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": databaseURL}))
	path := filepath.Join(t.TempDir(), "shared-library")
	if err := model.Create(client.Context(), &models.Library{Name: "First", Path: path}); err != nil {
		t.Fatal(err)
	}

	// When
	err := model.Create(client.Context(), &models.Library{Name: "Duplicate", Path: path})

	// Then
	if err == nil {
		t.Fatal("expected duplicate library path to fail")
	}
	client.AssertDatabaseCount("libraries", 1)
}
