package commands

import (
	"context"
	"os"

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

	f, err := os.Create(c.Args[0])
	if err != nil {
		return err
	}
	if err := catalog.Export(ctx, f); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	c.Successf("Catalog written to %s.", c.Args[0])

	return nil
}

type CatalogImport struct{}

func (*CatalogImport) Name() string        { return "catalog:import" }
func (*CatalogImport) Description() string { return "Merge a catalog export into this database" }

func (*CatalogImport) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "File written by catalog:export", Required: true}}
}

func (*CatalogImport) Run(ctx context.Context, c *console.Console) error {
	f, err := os.Open(c.Args[0])
	if err != nil {
		return err
	}
	defer f.Close()

	result, err := catalog.Import(ctx, f)
	if err != nil {
		return err
	}
	c.Successf("Imported %d libraries, %d series, %d releases and %d profiles.", result.Libraries, result.Series, result.Releases, result.Profiles)

	return nil
}
