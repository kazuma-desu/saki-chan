package commands

import (
	"context"
	"flag"
	"io"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/catalog"
)

type CatalogExport struct{}

func (*CatalogExport) Name() string { return "catalog:export" }
func (*CatalogExport) Description() string {
	return "Export catalog data as JSON (no secrets, no media)"
}

func (*CatalogExport) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "Output file, or omit for stdout"}}
}

func (*CatalogExport) Run(ctx context.Context, c *console.Console) error {
	if len(c.Args) == 0 {
		return catalog.Export(ctx, c.Stdout())
	}

	if err := writeCatalogFile(c.Args[0], func(w io.Writer) error { return catalog.Export(ctx, w) }); err != nil {
		return err
	}
	c.Successf("Catalog written to %s.", c.Args[0])
	return nil
}

func writeCatalogFile(path string, export func(io.Writer) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".catalog-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err := export(f); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

type CatalogImport struct{ restoreSettings bool }

func (cmd *CatalogImport) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.restoreSettings, "restore-settings", false, "Replace local catalog settings with the exported settings")
}

func (*CatalogImport) Name() string        { return "catalog:import" }
func (*CatalogImport) Description() string { return "Merge a catalog export into this database" }

func (*CatalogImport) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "File written by catalog:export", Required: true}}
}

func (cmd *CatalogImport) Run(ctx context.Context, c *console.Console) error {
	f, err := os.Open(c.Args[0])
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	result, err := catalog.ImportWithOptions(ctx, f, catalog.ImportOptions{RestoreSettings: cmd.restoreSettings})
	if err != nil {
		return err
	}
	c.Successf("%s", result.Summary())

	return nil
}
