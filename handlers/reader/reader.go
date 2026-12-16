package reader

import (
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
	ID    int64  `json:"id"`
	Title string `json:"title"`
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
	progress, err := model.Query[models.ReadingProgress]().WhereEq("profile_id", p.ID).WhereEq("release_id", release.ID).First(r)
	startPage := 0
	switch {
	case position.Page != nil:
		startPage = min(max(*position.Page, 0), max(len(pageList)-1, 0))
	case err == nil && !progress.Completed:
		startPage = progress.Page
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

	var readable []Neighbor
	at := -1
	for _, w := range works {
		for _, rel := range w.Releases {
			if rel.ID == release.ID {
				at = len(readable)
			}
			if rel.Readable() && (rel.ID == release.ID || rel.Preferred || !hasPreferred(w)) {
				readable = append(readable, Neighbor{ID: rel.ID, Title: w.Title})
				break
			}
		}
	}

	var previous, next *Neighbor
	if at > 0 {
		previous = &readable[at-1]
	}
	if at >= 0 && at+1 < len(readable) {
		next = &readable[at+1]
	}

	return previous, next, nil
}

func hasPreferred(w models.Work) bool {
	for _, r := range w.Releases {
		if r.Preferred && r.Readable() {
			return true
		}
	}
	return false
}
