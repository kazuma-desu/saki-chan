package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/media"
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

	dst := quarantinePath(lib, release)
	if err := move(lib, release, Abs(lib, release), dst); err != nil {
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
	if !validQuarantinePath(lib, release) {
		return errors.New("unexpected quarantine location")
	}
	if err := move(lib, release, *release.QuarantinePath, Abs(lib, release)); err != nil {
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
	files, err := AffectedFiles(lib, release)
	if err != nil {
		return err
	}
	p := *release.QuarantinePath
	if release.ContentHash != nil {
		digest, err := media.Hash(ctx, p, media.Kind(release.Kind), media.DefaultLimits)
		if err != nil {
			return err
		}
		if digest.ContentHash != *release.ContentHash {
			return errors.New("quarantined contents changed; refusing to purge")
		}
	}
	root, err := os.OpenRoot(lib.Path)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	rel, err := filepath.Rel(lib.Path, p)
	if err != nil {
		return err
	}
	if media.Kind(release.Kind) == media.KindDirectory {
		for _, name := range files {
			if err := root.Remove(filepath.Join(rel, name)); err != nil {
				return err
			}
		}
	}
	if err := root.Remove(rel); err != nil {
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
		With("series", "library", "work").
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

func quarantinePath(lib *models.Library, r *models.Release) string {
	return filepath.Join(lib.QuarantineDir(), fmt.Sprintf("%d-%s", r.ID, r.Name()))
}

// An import may allocate a new row ID without renaming the verified copy.
func ValidQuarantineName(name, original string) bool {
	prefix, _, ok := strings.Cut(name, "-")
	id, err := strconv.ParseInt(prefix, 10, 64)
	return ok && err == nil && id > 0 && name == fmt.Sprintf("%d-%s", id, filepath.Base(original))
}

func validQuarantinePath(lib *models.Library, r *models.Release) bool {
	if r.QuarantinePath == nil {
		return false
	}
	name := filepath.Base(*r.QuarantinePath)
	return *r.QuarantinePath == filepath.Join(lib.QuarantineDir(), name) && ValidQuarantineName(name, r.Path)
}

func checkPath(lib *models.Library, p string) error {
	rel, err := filepath.Rel(lib.Path, p)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return errors.New("invalid release location")
	}
	for dir := filepath.Dir(p); dir != filepath.Clean(lib.Path); dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return errors.New("release path crosses a link or non-directory")
		}
	}
	return nil
}

// The scanner owns only visible, regular images directly inside a folder...
func releaseFiles(p string, r *models.Release) ([]string, error) {
	info, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if media.Kind(r.Kind) == media.KindArchive && info.Mode().IsRegular() {
		return []string{filepath.Base(p)}, nil
	}
	if media.Kind(r.Kind) != media.KindDirectory || !info.IsDir() {
		return nil, errors.New("release type changed; rescan the library")
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.Type().IsRegular() || strings.HasPrefix(e.Name(), ".") || !media.IsImage(e.Name()) {
			return nil, fmt.Errorf("mixed folder: %q is not a release page", e.Name())
		}
		names = append(names, e.Name())
	}
	if len(names) == 0 || (r.PageCount > 0 && len(names) != r.PageCount) {
		return nil, errors.New("folder page count changed; check its contents")
	}
	return names, nil
}

func AffectedFiles(lib *models.Library, r *models.Release) ([]string, error) {
	p := Abs(lib, r)
	if r.Status == models.Quarantined {
		if !validQuarantinePath(lib, r) {
			return nil, errors.New("unexpected quarantine location")
		}
		p = *r.QuarantinePath
	}
	if err := checkPath(lib, p); err != nil {
		return nil, err
	}
	return releaseFiles(p, r)
}

func move(lib *models.Library, r *models.Release, src, dst string) error {
	if strings.HasPrefix(dst, src+string(filepath.Separator)) {
		return errors.New("cannot move a release into itself")
	}
	for _, p := range []string{src, dst} {
		if err := checkPath(lib, p); err != nil {
			return err
		}
	}
	_, srcErr := os.Lstat(src)
	_, dstErr := os.Lstat(dst)

	switch {
	case errors.Is(srcErr, fs.ErrNotExist) && dstErr == nil:
		_, err := releaseFiles(dst, r)
		return err
	case srcErr != nil:
		return srcErr
	case dstErr == nil:
		return fmt.Errorf("%s already exists; refusing to overwrite", dst)
	case !errors.Is(dstErr, fs.ErrNotExist):
		return dstErr
	}
	if _, err := releaseFiles(src, r); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	return os.Rename(src, dst)
}

func equalHash(a, b *string) bool {
	return a != nil && b != nil && *a == *b
}
