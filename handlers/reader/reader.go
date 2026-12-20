package reader

import (
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/series"
	"app/library"
	"app/media"
	"app/models"
	"app/profile"
)

type Position struct {
	Page *int `json:"page"`
}

type Neighbor struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	PageCount int    `json:"page_count"`
}

type Saved struct {
	Page      int       `json:"page"`
	Completed bool      `json:"completed"`
	UpdatedAt time.Time `json:"updated_at"`
}

func Show(r *web.Request) *web.Response {
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	release, err := model.FromRoute[models.Release](r, "release")
	if err != nil {
		return web.Fail(err)
	}
	owner, err := model.Find[models.Series](r, release.SeriesID)
	if err != nil {
		return web.Fail(err)
	}
	work, err := model.Find[models.Work](r, release.WorkID)
	if err != nil {
		return web.Fail(err)
	}
	lib, err := model.Find[models.Library](r, release.LibraryID)
	if err != nil {
		return web.Fail(err)
	}

	pageList := []media.Page{}
	problem := ""
	switch release.Status {
	case models.Missing:
		problem = "This release is missing from disk. Re-scan the library after reconnecting the drive."
	case models.Quarantined:
		problem = "This release is in quarantine. Restore it from the duplicates page to read it."
	default:
		if found, err := media.Pages(library.Abs(&lib, &release), media.Kind(release.Kind), media.DefaultLimits); err != nil {
			problem = "This release can't be opened: " + err.Error()
		} else {
			pageList = found
		}
	}

	position, err := r.Query[Position]()
	if err != nil {
		return web.Fail(err)
	}
	var saved *Saved
	progress, err := model.Query[models.ReadingProgress]().WhereEq("profile_id", p.ID).WhereEq("release_id", release.ID).First(r)
	if _, missing := errors.AsType[*db.NotFoundError](err); err != nil && !missing {
		return web.Fail(err)
	} else if err == nil {
		saved = &Saved{Page: progress.Page, Completed: progress.Completed, UpdatedAt: progress.UpdatedAt}
	}
	startPage := 0
	switch {
	case position.Page != nil:
		startPage = min(max(*position.Page, 0), max(len(pageList)-1, 0))
	case saved != nil && !saved.Completed:
		startPage = saved.Page
	}
	bookmarks, err := model.Query[models.Bookmark]().WhereEq("profile_id", p.ID).WhereEq("release_id", release.ID).OrderBy("page").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	previous, next, err := neighbors(r, &release)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reader/Show", inertia.Props{
		"release":   release,
		"series":    owner,
		"work":      work,
		"pages":     pageList,
		"problem":   problem,
		"startPage": startPage,
		"saved":     saved,
		"bookmarks": bookmarks,
		"previous":  previous,
		"next":      next,
	})
}

func neighbors(r *web.Request, release *models.Release) (*Neighbor, *Neighbor, error) {
	works, err := series.Works(r, release.SeriesID)
	if err != nil {
		return nil, nil, err
	}

	var previous *Neighbor
	pastCurrent := false
	for _, w := range works {
		if w.ID == release.WorkID {
			pastCurrent = true
			continue
		}
		// Works already sorts preferred releases first.
		for _, rel := range w.Releases {
			if !rel.Readable() || rel.PageCount == 0 {
				continue
			}
			n := &Neighbor{ID: rel.ID, Title: w.Title, PageCount: rel.PageCount}
			if pastCurrent {
				return previous, n, nil
			}
			previous = n
			break
		}
	}
	return previous, nil, nil
}
