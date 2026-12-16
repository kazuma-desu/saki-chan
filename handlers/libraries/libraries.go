package libraries

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/runs"
	"app/workflows"
)

type NewLibrary struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	ScanInterval *int   `json:"scan_interval"`
}

func (f *NewLibrary) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Path, rule.Required, rule.Max(1024)),
		rule.Field(&f.ScanInterval, rule.Between(0, 10080)),
	)
}

type Changes struct {
	Name         string `json:"name"`
	ScanEnabled  bool   `json:"scan_enabled"`
	ScanInterval int    `json:"scan_interval"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.ScanInterval, rule.Between(0, 10080)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewLibrary]()
	if err != nil {
		return web.Fail(err)
	}
	path, problem := checkPath(r, form.Path)
	if problem != "" {
		return web.Invalid("path", problem)
	}
	settings, err := models.Settings(r)
	if err != nil {
		return web.Fail(err)
	}

	lib := models.Library{Name: form.Name, Path: path, ScanEnabled: true, ScanInterval: settings.DefaultScanInterval}
	if form.ScanInterval != nil {
		lib.ScanInterval = *form.ScanInterval
	}
	if err := model.Create(r, &lib); err != nil {
		return web.Fail(err)
	}

	if settings.Onboarded() {
		if _, err := workflows.StartScan(r, &lib); err != nil && !errors.Is(err, runs.ErrAlreadyRunning) {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Library added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	lib, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &lib, db.Values{"name": form.Name, "scan_enabled": form.ScanEnabled, "scan_interval": form.ScanInterval}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	lib, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &lib); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Library removed from the catalog. No files were touched.")

	return web.Back()
}

func checkPath(r *web.Request, raw string) (string, string) {
	if !filepath.IsAbs(raw) {
		return "", "Use an absolute path, such as /srv/manga."
	}
	path := filepath.Clean(raw)
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", "That folder doesn't exist or isn't readable by the server."
	}

	existing, err := model.Query[models.Library]().Get(r)
	if err != nil {
		return "", err.Error()
	}
	for _, l := range existing {
		if l.Path == path || strings.HasPrefix(path+"/", l.Path+"/") || strings.HasPrefix(l.Path+"/", path+"/") {
			return "", "This folder overlaps the library \"" + l.Name + "\"."
		}
	}

	return path, ""
}
