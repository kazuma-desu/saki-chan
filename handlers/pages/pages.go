package pages

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/library"
	"app/media"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	release, err := model.FromRoute[models.Release](r, "release")
	if err != nil {
		return web.Fail(err)
	}
	index, err := r.PathInt("page")
	if err != nil {
		return web.Fail(err)
	}

	return Serve(r, &release, int(index))
}

func Serve(r *web.Request, release *models.Release, index int) *web.Response {
	if release.Status == models.Quarantined || release.Status == models.Missing {
		return web.Abort(http.StatusNotFound)
	}
	lib, err := model.Find[models.Library](r, release.LibraryID)
	if err != nil {
		return web.Fail(err)
	}
	abs := library.Abs(&lib, release)

	if media.Kind(release.Kind) == media.KindDirectory {
		pages, err := media.Pages(abs, media.KindDirectory, media.DefaultLimits)
		if err != nil {
			return failure(err)
		}
		if index < 0 || index >= len(pages) {
			return web.Abort(http.StatusNotFound)
		}
		return web.File(filepath.Join(abs, pages[index].Name)).
			WithHeader("Content-Type", media.ContentType(pages[index].Name)).
			WithHeader("Cache-Control", "private, max-age=86400")
	}

	etag := ""
	if release.ContentHash != nil {
		etag = fmt.Sprintf(`"%s-%d"`, (*release.ContentHash)[:16], index)
		if r.Header.Get("If-None-Match") == etag {
			return web.NoContent().WithStatus(http.StatusNotModified)
		}
	}

	rc, page, err := media.OpenPage(abs, media.KindArchive, index, media.DefaultLimits)
	if err != nil {
		return failure(err)
	}

	res := web.Stream(func(w io.Writer) error {
		defer func() { _ = rc.Close() }()
		_, err := io.Copy(w, rc)
		return err
	}).
		WithHeader("Content-Type", media.ContentType(page.Name)).
		WithHeader("Cache-Control", "private, max-age=86400")
	if etag != "" {
		res = res.WithHeader("ETag", etag)
	}

	return res
}

func failure(err error) *web.Response {
	if errors.Is(err, media.ErrPageNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, media.ErrUnsafeArchive) {
		return web.Abortf(http.StatusUnprocessableEntity, "This archive was refused: %v", err)
	}

	return web.Fail(err)
}
