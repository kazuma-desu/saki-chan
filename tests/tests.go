package tests

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/accounts"
	"app/bootstrap"
	"app/library"
	"app/models"
)

const AdminPassword = "correct horse battery"

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"MANGAUPDATES_URL":     "https://mangaupdates.test/v1",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// SignedIn returns a client for an onboarded app with one admin and one
// profile, which the app selects automatically...
func SignedIn(t testing.TB, with ...laraveltest.Option) (*laraveltest.Client, models.User) {
	t.Helper()
	client := New(t, with...)
	user := Admin(t, client)

	return client.ActingAs(&user), user
}

func Admin(t testing.TB, client *laraveltest.Client) models.User {
	t.Helper()
	ctx := client.Context()

	user, err := accounts.CreateAdmin(ctx, accounts.NewAdmin{
		Name: "Ren", Email: "ren@example.com", Password: AdminPassword, PasswordConfirmation: AdminPassword,
	})
	if err != nil {
		t.Fatal(err)
	}
	settings, err := models.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &settings, db.Values{"onboarded_at": date.Now(ctx)}); err != nil {
		t.Fatal(err)
	}

	return user
}

func Profile(t testing.TB, client *laraveltest.Client, name string) models.Profile {
	t.Helper()
	p, _, err := model.FirstOrCreate[models.Profile](client.Context(), db.Values{"name": name}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

// Library writes files (relative path -> bytes) into a fresh temp folder and
// registers it; a nil value creates an empty directory...
func Library(t testing.TB, client *laraveltest.Client, files map[string][]byte) models.Library {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if body == nil {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, body, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	lib := models.Library{Name: "Test library", Path: root, ScanEnabled: true}
	if err := model.Create(client.Context(), &lib); err != nil {
		t.Fatal(err)
	}

	return lib
}

func Scan(t testing.TB, client *laraveltest.Client, lib *models.Library) library.ScanResult {
	t.Helper()
	quiet := func(int, int, string) error { return nil }
	result, err := library.Scan(client.Context(), lib, quiet)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.HashPending(client.Context(), lib, quiet); err != nil {
		t.Fatal(err)
	}

	return result
}

func CBZ(t testing.TB, pages map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, body := range pages {
		f, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func Release(t testing.TB, client *laraveltest.Client, path string) models.Release {
	t.Helper()
	r, err := model.Query[models.Release]().WhereEq("path", path).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return r
}
