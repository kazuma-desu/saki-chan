package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/library"
	"app/models"
	"app/workflows"
)

type LibraryAdd struct {
	name string
}

func (*LibraryAdd) Name() string        { return "library:add" }
func (*LibraryAdd) Description() string { return "Register a library folder" }

func (l *LibraryAdd) Flags(flags *flag.FlagSet) {
	flags.StringVar(&l.name, "name", "", "Library name (defaults to the folder name)")
}

func (*LibraryAdd) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "PATH", Description: "Absolute path of the folder", Required: true}}
}

func (l *LibraryAdd) Run(ctx context.Context, c *console.Console) error {
	path, err := filepath.Abs(c.Args[0])
	if err != nil {
		return err
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return fmt.Errorf("%s is not a readable folder", path)
	}
	if l.name == "" {
		l.name = filepath.Base(path)
	}
	settings, err := models.Settings(ctx)
	if err != nil {
		return err
	}

	lib := models.Library{Name: l.name, Path: path, ScanEnabled: true, ScanInterval: settings.DefaultScanInterval}
	if err := model.Create(ctx, &lib); err != nil {
		return err
	}
	c.Successf("Added library #%d %s (%s).", lib.ID, lib.Name, lib.Path)

	return nil
}

type LibraryScan struct {
	sync bool
}

func (*LibraryScan) Name() string { return "library:scan" }
func (*LibraryScan) Description() string {
	return "Scan a library (or all) for new and changed releases"
}

func (l *LibraryScan) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&l.sync, "sync", false, "Scan and hash in this process instead of queueing the pipeline")
}

func (*LibraryScan) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "ID", Description: "Library ID, or omit for every library"}}
}

func (l *LibraryScan) Run(ctx context.Context, c *console.Console) error {
	query := model.Query[models.Library]().OrderBy("id")
	if len(c.Args) > 0 {
		id, err := strconv.ParseInt(c.Args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid library id %q", c.Args[0])
		}
		query = query.WhereEq("id", id)
	}
	libraries, err := query.Get(ctx)
	if err != nil {
		return err
	}
	if len(libraries) == 0 {
		return errors.New("no matching libraries; add one with library:add")
	}

	for i := range libraries {
		lib := &libraries[i]
		if !l.sync {
			if _, err := workflows.StartScan(ctx, lib); err != nil {
				return err
			}
			c.Infof("Queued scan pipeline for %s. Run queue:work to process it.", lib.Name)
			continue
		}

		quiet := func(int, int, string) error { return nil }
		result, err := library.Scan(ctx, lib, quiet)
		if err != nil {
			return err
		}
		hashed, err := library.HashPending(ctx, lib, quiet)
		if err != nil {
			return err
		}
		c.Successf("%s: %d found, %d new, %d changed, %d missing, %d quarantine conflicts, %d hashed.", lib.Name, result.Found, result.Added, result.Changed, result.Missing, result.Conflicts, hashed)
	}

	return nil
}
