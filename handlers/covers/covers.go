package covers

import (
	"context"
	"errors"
	"io"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/models"
)

type Cover struct {
	ReleaseID *int64      `json:"release_id"`
	Page      *int        `json:"page"`
	Image     *web.Upload `json:"image"`
}

func (f *Cover) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ReleaseID, rule.Min(1)),
		rule.Field(&f.Page, rule.Min(0)),
		rule.Field(&f.Image, rule.Max(5120)),
	)
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("series")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Cover]()
	if err != nil {
		return web.Fail(err)
	}
	var image []byte
	if form.Image != nil {
		if form.ReleaseID != nil || form.Page != nil {
			return web.Invalid("image", "Choose a page or upload an image, not both.")
		}
		file, err := form.Image.Open()
		if err != nil {
			return web.Fail(err)
		}
		defer func() { _ = file.Close() }()
		image, err = readImage(file)
		if err != nil {
			return web.Invalid("image", "Use a valid JPEG or PNG up to 5 MiB and 16 megapixels.")
		}
	} else if form.ReleaseID == nil || form.Page == nil {
		return web.Invalid("page", "Choose a release and page or upload an image.")
	}
	return change(r, id, func(ctx context.Context) error {
		if form.ReleaseID != nil {
			_, err := db.SelectOne[int64](ctx, `select id from releases where id = ? and series_id = ?
				and status = 'ready' and page_count > ? for update`, *form.ReleaseID, id, *form.Page)
			if _, missing := errors.AsType[*db.NotFoundError](err); missing {
				return errPage
			}
			if err != nil {
				return err
			}
		}
		_, err := db.Exec(ctx, `insert into series_covers (series_id, release_id, page, image)
			values (?, ?, ?, ?) on conflict (series_id) do update set
			release_id = excluded.release_id, page = excluded.page, image = excluded.image`,
			id, form.ReleaseID, form.Page, image)
		return err
	})
}

var errPage = errors.New("choose a readable page from this series")

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("series")
	if err != nil {
		return web.Fail(err)
	}
	return change(r, id, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "delete from series_covers where series_id = ?", id)
		return err
	})
}

func change(r *web.Request, id int64, save func(context.Context) error) *web.Response {
	err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "update series set updated_at = ? where id = ? returning id", date.Now(ctx), id); err != nil {
			return err
		}
		return save(ctx)
	})
	if errors.Is(err, errPage) {
		return web.Invalid("page", errPage.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Cover updated.")
	return web.RedirectRoute("series.show", "series", id)
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("series")
	if err != nil {
		return web.Fail(err)
	}

	custom, err := db.Select[struct {
		ReleaseID *int64
		Page      *int
		Image     []byte
	}](r, "select release_id, page, image from series_covers where series_id = ?", id)
	if err != nil {
		return web.Fail(err)
	}
	if len(custom) > 0 {
		c := custom[0]
		if len(c.Image) > 0 {
			return web.Stream(func(w io.Writer) error {
				_, err := w.Write(c.Image)
				return err
			}).WithHeader("Content-Type", http.DetectContentType(c.Image)).
				WithHeader("X-Content-Type-Options", "nosniff").
				WithHeader("Cache-Control", "private, no-store")
		}
		if c.ReleaseID != nil && c.Page != nil {
			release, err := model.Query[models.Release]().WhereEq("series_id", id).
				WhereEq("id", *c.ReleaseID).WhereEq("status", models.Ready).First(r)
			if err == nil && *c.Page >= 0 && *c.Page < release.PageCount {
				return pages.Serve(r, &release, *c.Page).WithHeader("Cache-Control", "private, no-store")
			}
			if _, missing := errors.AsType[*db.NotFoundError](err); err != nil && !missing {
				return web.Fail(err)
			}
		}
	}

	release, err := model.Query[models.Release]().
		WhereEq("series_id", id).
		WhereEq("status", models.Ready).
		OrderByDesc("preferred").
		OrderBy("path").
		First(r)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return pages.Serve(r, &release, 0).WithHeader("Cache-Control", "private, no-store")
}
