package duplicates

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/library"
	"app/models"
	"app/profile"
)

type detail struct {
	Files     []string                `json:"files"`
	Blocked   string                  `json:"blocked"`
	Progress  *models.ReadingProgress `json:"progress"`
	Bookmarks int                     `json:"bookmarks"`
}

func Index(r *web.Request) *web.Response {
	groups, err := library.Duplicates(r)
	if err != nil {
		return web.Fail(err)
	}
	quarantined, err := model.Query[models.Release]().
		WhereEq("status", models.Quarantined).
		With("series", "library").
		Latest("quarantined_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	shorter, err := model.Query[models.Release]().
		WhereEq("status", models.Ready).
		WhereRaw("exists (select 1 from releases longer where longer.work_id = releases.work_id and longer.status = ? and longer.page_count > releases.page_count)", models.Ready).
		With("series", "work", "library").OrderBy("path").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	current, err := profile.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	details := map[int64]*detail{}
	var ids []int64
	inspect := func(releases []models.Release) {
		for _, release := range releases {
			if details[release.ID] != nil {
				continue
			}
			files, err := library.AffectedFiles(release.Library, &release)
			d := &detail{Files: files}
			if err != nil {
				d.Blocked = err.Error()
			}
			details[release.ID] = d
			ids = append(ids, release.ID)
		}
	}
	for _, group := range groups {
		inspect(group.Releases)
	}
	inspect(quarantined)
	if current != nil && len(ids) > 0 {
		if err := addReading(r, current.ID, ids, details); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Duplicates/Index", inertia.Props{
		"groups": groups, "quarantined": quarantined, "details": details, "shorter": shorter,
	})
}

func addReading(ctx context.Context, profileID int64, ids []int64, details map[int64]*detail) error {
	progress, err := model.Query[models.ReadingProgress]().
		WhereEq("profile_id", profileID).WhereIn("release_id", ids).Get(ctx)
	if err != nil {
		return err
	}
	for _, p := range progress {
		details[p.ReleaseID].Progress = &p
	}
	marks, err := model.Query[models.Bookmark]().
		WhereEq("profile_id", profileID).WhereIn("release_id", ids).Get(ctx)
	if err != nil {
		return err
	}
	for _, b := range marks {
		details[b.ReleaseID].Bookmarks++
	}
	return nil
}
