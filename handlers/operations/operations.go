package operations

import (
	"context"
	"fmt"
	"io"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
)

type Upload struct {
	File            *web.Upload `json:"file"`
	RestoreSettings bool        `json:"restore_settings"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required))
}

func Show(r *web.Request) *web.Response {
	stats, err := catalog.Gather(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Operations/Index", inertia.Props{
		"stats": stats,
		"issues": inertia.Defer(func(ctx context.Context) (any, error) {
			return catalog.Integrity(ctx)
		}),
	})
}

func Export(r *web.Request) *web.Response {
	name := fmt.Sprintf("saki-catalog-%s.json", date.Now(r).Format("2006-01-02"))

	return web.StreamDownload(name, func(w io.Writer) error {
		return catalog.Export(r, w)
	}).WithHeader("Content-Type", "application/json")
}

func Import(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	f, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer func() { _ = f.Close() }()

	result, err := catalog.ImportWithOptions(r, f, catalog.ImportOptions{RestoreSettings: form.RestoreSettings})
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	inertia.Flash(r, "toast", result.Summary())

	return web.Back()
}
