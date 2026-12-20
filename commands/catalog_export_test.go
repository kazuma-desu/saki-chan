package commands

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestFailedCatalogExportPreservesBackup(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "backup.json")
	if err := os.WriteFile(file, []byte("previous backup"), 0600); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("export interrupted")
	err := writeCatalogFile(file, func(w io.Writer) error {
		if _, err := io.WriteString(w, "partial"); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("error = %v", err)
	}
	data, err := os.ReadFile(file)
	if err != nil || string(data) != "previous backup" {
		t.Fatalf("backup: %q, %v", data, err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("leftover temporary file: %v, %v", files, err)
	}
}
