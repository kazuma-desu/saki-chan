package quarantines

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/library"
	"app/media"
	"app/models"
	"app/profile"
)

type Options struct {
	TransferTo *int64 `json:"transfer_to"`
}

func Store(r *web.Request) *web.Response {
	release, lib, fail := load(r)
	if fail != nil {
		return fail
	}
	form, err := r.Bind[Options]()
	if err != nil {
		return web.Fail(err)
	}
	if fail := Transfer(r, &release, form.TransferTo); fail != nil {
		return fail
	}
	if err := library.Quarantine(r, &lib, &release); err != nil {
		return web.Invalid("release", err.Error())
	}
	inertia.Flash(r, "toast", "Moved to quarantine. Nothing was deleted.")

	return web.Back()
}

// Commit the copy before any irreversible deletion. Retrying a copy is safe...
func Transfer(r *web.Request, source *models.Release, targetID *int64) *web.Response {
	if targetID == nil {
		return nil
	}
	p, fail := profile.Active(r)
	if fail != nil {
		return fail
	}
	target, err := model.Query[models.Release]().WhereEq("id", *targetID).With("library").First(r)
	if err != nil {
		return web.Fail(err)
	}
	if source.ID == target.ID || !target.Readable() || source.PagesHash == nil ||
		target.PagesHash == nil || *target.PagesHash != *source.PagesHash ||
		target.PageCount == 0 || target.PageCount != source.PageCount {
		return web.Invalid("transfer_to", "Choose a different readable release with the same pages.")
	}
	digest, err := media.Hash(r, library.Abs(target.Library, &target), media.Kind(target.Kind), media.DefaultLimits)
	if err != nil || digest.PagesHash != *target.PagesHash {
		return web.Invalid("transfer_to", "The destination changed or cannot be read. Rescan before copying.")
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		return copyReading(ctx, p.ID, source.ID, &target)
	})
	if errors.Is(err, errNoteConflict) {
		return web.Invalid("transfer_to", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return nil
}

var errNoteConflict = errors.New("both copies have different notes on the same page; resolve them before transferring")

func copyReading(ctx context.Context, profileID, sourceID int64, target *models.Release) error {
	progress, err := model.Query[models.ReadingProgress]().
		WhereEq("profile_id", profileID).WhereEq("release_id", sourceID).Get(ctx)
	if err != nil {
		return err
	}
	for _, pos := range progress {
		values := db.Values{"page": pos.Page, "page_count": target.PageCount, "series_id": target.SeriesID, "completed": pos.Completed}
		existing, created, err := model.FirstOrCreate[models.ReadingProgress](ctx,
			db.Values{"profile_id": profileID, "release_id": target.ID}, values)
		if err != nil {
			return err
		}
		if !created && !existing.Completed && (pos.Completed || pos.Page > existing.Page) {
			if err := model.Update(ctx, &existing, values); err != nil {
				return err
			}
		}
	}
	marks, err := model.Query[models.Bookmark]().
		WhereEq("profile_id", profileID).WhereEq("release_id", sourceID).Get(ctx)
	if err != nil {
		return err
	}
	for _, mark := range marks {
		existing, created, err := model.FirstOrCreate[models.Bookmark](ctx,
			db.Values{"profile_id": profileID, "release_id": target.ID, "page": mark.Page}, db.Values{"note": mark.Note})
		if err != nil {
			return err
		}
		if created || mark.Note == nil {
			continue
		}
		if existing.Note == nil {
			if err := model.Update(ctx, &existing, db.Values{"note": mark.Note}); err != nil {
				return err
			}
		} else if *existing.Note != *mark.Note {
			return errNoteConflict
		}
	}
	return nil
}

func Destroy(r *web.Request) *web.Response {
	release, lib, fail := load(r)
	if fail != nil {
		return fail
	}
	if err := library.Restore(r, &lib, &release); err != nil {
		return web.Invalid("release", err.Error())
	}
	inertia.Flash(r, "toast", "Restored to its original location.")

	return web.Back()
}

func load(r *web.Request) (models.Release, models.Library, *web.Response) {
	release, err := model.FromRoute[models.Release](r, "release")
	if err != nil {
		return release, models.Library{}, web.Fail(err)
	}
	lib, err := model.Find[models.Library](r, release.LibraryID)
	if err != nil {
		return release, lib, web.Fail(err)
	}

	return release, lib, nil
}
