package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type DuplicateGroup struct {
	PagesHash string           `json:"pages_hash"`
	Exact     bool             `json:"exact"`
	Releases  []models.Release `json:"releases"`
}

// The rename happens before the row update, so a crash in between leaves the
// file in quarantine with a stale row; a retry sees that state and completes it...
func Quarantine(ctx context.Context, lib *models.Library, release *models.Release) error {
	if release.Status == models.Quarantined {
		return nil
	}

	src := Abs(lib, release)
	dst := filepath.Join(lib.QuarantineDir(), fmt.Sprintf("%d-%s", release.ID, filepath.Base(src)))
	if err := os.MkdirAll(lib.QuarantineDir(), 0o755); err != nil {
		return err
	}
	if err := move(src, dst); err != nil {
		return err
	}

	return model.Update(ctx, release, db.Values{
		"status":          models.Quarantined,
		"quarantine_path": dst,
		"quarantined_at":  date.Now(ctx),
		"preferred":       false,
	})
}

func Restore(ctx context.Context, lib *models.Library, release *models.Release) error {
	if release.Status != models.Quarantined || release.QuarantinePath == nil {
		return nil
	}
	if err := move(*release.QuarantinePath, Abs(lib, release)); err != nil {
		return err
	}

	status := models.Pending
	if release.ContentHash != nil {
		status = models.Ready
	}

	return model.Update(ctx, release, db.Values{"status": status, "quarantine_path": nil, "quarantined_at": nil})
}

func Purge(ctx context.Context, lib *models.Library, release *models.Release) error {
	if release.Status != models.Quarantined || release.QuarantinePath == nil {
		return errors.New("only quarantined releases can be purged")
	}
	rel, err := filepath.Rel(lib.QuarantineDir(), *release.QuarantinePath)
	if err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("refusing to purge %s: outside the quarantine folder", *release.QuarantinePath)
	}

	if err := os.RemoveAll(*release.QuarantinePath); err != nil {
		return err
	}

	return model.Delete(ctx, release)
}

func SetPreferred(ctx context.Context, release *models.Release) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if release.PagesHash != nil {
			if _, err := model.Query[models.Release]().
				WhereEq("pages_hash", *release.PagesHash).
				Update(ctx, db.Values{"preferred": false}); err != nil {
				return err
			}
		}

		return model.Update(ctx, release, db.Values{"preferred": true})
	})
}

func Duplicates(ctx context.Context) ([]DuplicateGroup, error) {
	releases, err := model.Query[models.Release]().
		WhereRaw("pages_hash in (select pages_hash from releases where pages_hash is not null group by pages_hash having count(*) > 1)").
		With("series", "library").
		OrderBy("pages_hash").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	groups := []DuplicateGroup{}
	for _, r := range releases {
		if len(groups) == 0 || groups[len(groups)-1].PagesHash != *r.PagesHash {
			groups = append(groups, DuplicateGroup{PagesHash: *r.PagesHash, Exact: true})
		}
		g := &groups[len(groups)-1]
		if len(g.Releases) > 0 && !equalHash(g.Releases[0].ContentHash, r.ContentHash) {
			g.Exact = false
		}
		g.Releases = append(g.Releases, r)
	}
	slices.SortStableFunc(groups, func(a, b DuplicateGroup) int {
		return len(b.Releases) - len(a.Releases)
	})

	return groups, nil
}

func move(src, dst string) error {
	_, srcErr := os.Lstat(src)
	_, dstErr := os.Lstat(dst)

	switch {
	case errors.Is(srcErr, fs.ErrNotExist) && dstErr == nil:
		return nil
	case srcErr != nil:
		return srcErr
	case dstErr == nil:
		return fmt.Errorf("%s already exists; refusing to overwrite", dst)
	case !errors.Is(dstErr, fs.ErrNotExist):
		return dstErr
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	return os.Rename(src, dst)
}

func equalHash(a, b *string) bool {
	return a != nil && b != nil && *a == *b
}
