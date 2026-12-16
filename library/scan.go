package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/media"
	"app/models"
)

type Progress func(done, total int, message string) error

type ScanResult struct {
	Found   int `json:"found"`
	Added   int `json:"added"`
	Changed int `json:"changed"`
	Missing int `json:"missing"`
}

type candidate struct {
	rel      string
	kind     media.Kind
	size     int64
	modified time.Time
}

func Abs(lib *models.Library, release *models.Release) string {
	return filepath.Join(lib.Path, filepath.FromSlash(release.Path))
}

// Scan only reads the filesystem; every change it makes is to catalog rows,
// keyed by library and relative path so re-running it is always safe...
func Scan(ctx context.Context, lib *models.Library, progress Progress) (ScanResult, error) {
	candidates, err := discover(lib.Path)
	if err != nil {
		return ScanResult{}, err
	}

	result := ScanResult{Found: len(candidates)}
	seen := make(map[string]bool, len(candidates))
	for i, c := range candidates {
		if err := progress(i, len(candidates), c.rel); err != nil {
			return result, err
		}
		seen[c.rel] = true

		added, changed, err := upsert(ctx, lib, c)
		if err != nil {
			return result, fmt.Errorf("scan %s: %w", c.rel, err)
		}
		if added {
			result.Added++
		} else if changed {
			result.Changed++
		}
	}

	if result.Missing, err = markMissing(ctx, lib, seen); err != nil {
		return result, err
	}

	now := date.Now(ctx)
	if err := model.Update(ctx, lib, db.Values{"last_scanned_at": now}); err != nil {
		return result, err
	}

	return result, progress(len(candidates), len(candidates), "Scan complete")
}

func HashPending(ctx context.Context, lib *models.Library, progress Progress) (int, error) {
	return hashReleases(ctx, lib, false, progress)
}

func HashAll(ctx context.Context, lib *models.Library, progress Progress) (int, error) {
	return hashReleases(ctx, lib, true, progress)
}

func hashReleases(ctx context.Context, lib *models.Library, all bool, progress Progress) (int, error) {
	query := model.Query[models.Release]().WhereEq("library_id", lib.ID)
	if all {
		query = query.WhereNotIn("status", []models.ReleaseStatus{models.Missing, models.Quarantined})
	} else {
		query = query.WhereEq("status", models.Pending)
	}
	releases, err := query.OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}

	for i := range releases {
		release := &releases[i]
		if err := progress(i, len(releases), release.Path); err != nil {
			return i, err
		}
		if err := HashRelease(ctx, lib, release); err != nil {
			return i, err
		}
	}

	return len(releases), progress(len(releases), len(releases), "Hashing complete")
}

func HashRelease(ctx context.Context, lib *models.Library, release *models.Release) error {
	digest, err := media.Hash(ctx, Abs(lib, release), media.Kind(release.Kind), media.DefaultLimits)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	if err != nil {
		return model.Update(ctx, release, db.Values{"status": models.Broken, "error": err.Error()})
	}

	return model.Update(ctx, release, db.Values{
		"status":       models.Ready,
		"error":        nil,
		"content_hash": digest.ContentHash,
		"pages_hash":   digest.PagesHash,
		"page_count":   digest.PageCount,
		"hashed_at":    date.Now(ctx),
	})
}

func discover(root string) ([]candidate, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}

	var found []candidate
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != root && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}

		switch {
		case d.IsDir() && p != root:
			if c, ok, err := imageDirectory(p, filepath.ToSlash(rel)); err != nil || ok {
				found = append(found, c)
				return err
			}
		case d.Type().IsRegular() && media.IsArchive(d.Name()):
			info, err := d.Info()
			if err != nil {
				return err
			}
			found = append(found, candidate{rel: filepath.ToSlash(rel), kind: media.KindArchive, size: info.Size(), modified: info.ModTime()})
		}

		return nil
	})

	return found, err
}

func imageDirectory(p, rel string) (candidate, bool, error) {
	entries, err := os.ReadDir(p)
	if err != nil {
		return candidate{}, false, err
	}

	c := candidate{rel: rel, kind: media.KindDirectory}
	images := 0
	for _, e := range entries {
		if !e.Type().IsRegular() || !media.IsImage(e.Name()) || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return candidate{}, false, err
		}
		images++
		c.size += info.Size()
		if info.ModTime().After(c.modified) {
			c.modified = info.ModTime()
		}
	}

	return c, images > 0, nil
}

func upsert(ctx context.Context, lib *models.Library, c candidate) (added, changed bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		series, work, parsed, err := placeRelease(ctx, lib, c.rel)
		if err != nil {
			return err
		}

		modified := c.modified.UTC().Truncate(time.Second)
		existing, err := model.Query[models.Release]().
			WhereEq("library_id", lib.ID).
			WhereEq("path", c.rel).
			First(ctx)
		if _, missing := errors.AsType[*db.NotFoundError](err); missing {
			added = true
			return model.Create(ctx, &models.Release{
				LibraryID:  lib.ID,
				SeriesID:   series.ID,
				WorkID:     work.ID,
				Path:       c.rel,
				Kind:       string(c.kind),
				Size:       c.size,
				ModifiedAt: &modified,
				Language:   optional(parsed.Language),
			})
		}
		if err != nil {
			return err
		}

		values := db.Values{"series_id": series.ID, "work_id": work.ID}
		if existing.Size != c.size || existing.ModifiedAt == nil || !existing.ModifiedAt.Equal(modified) {
			changed = true
			values["size"] = c.size
			values["modified_at"] = modified
			values["content_hash"] = nil
			values["pages_hash"] = nil
			values["hashed_at"] = nil
			values["status"] = models.Pending
		} else if existing.Status == models.Missing {
			changed = true
			values["status"] = models.Pending
		}

		return model.Update(ctx, &existing, values)
	})

	return added, changed, err
}

func placeRelease(ctx context.Context, lib *models.Library, rel string) (models.Series, models.Work, ParsedName, error) {
	parts := strings.Split(rel, "/")
	parsed := ParseName(parts[len(parts)-1])

	seriesName := parsed
	if len(parts) > 1 {
		seriesName = ParseName(parts[0])
	}
	title := seriesName.Title
	if title == "" {
		title = parts[0]
	}

	series, _, err := model.FirstOrCreate[models.Series](ctx,
		db.Values{"key": SeriesKey(title)},
		db.Values{"title": title, "sort_title": SortTitle(title), "language": optional(parsed.Language), "year": optionalInt(seriesName.Year)},
	)
	if err != nil {
		return series, models.Work{}, parsed, err
	}
	if err := attachPeople(ctx, series.ID, seriesName); err != nil {
		return series, models.Work{}, parsed, err
	}

	work, _, err := model.FirstOrCreate[models.Work](ctx,
		db.Values{"series_id": series.ID, "key": parsed.WorkKey()},
		db.Values{"kind": parsed.Kind, "number": parsed.Number, "title": parsed.WorkTitle(title)},
	)

	return series, work, parsed, err
}

func attachPeople(ctx context.Context, seriesID int64, parsed ParsedName) error {
	if parsed.Circle != "" {
		circle, _, err := model.FirstOrCreate[models.Circle](ctx, db.Values{"name": parsed.Circle}, nil)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "insert into circle_series (circle_id, series_id) values (?, ?) on conflict do nothing", circle.ID, seriesID); err != nil {
			return err
		}
	}
	if parsed.Artist != "" {
		return AttachCreator(ctx, seriesID, parsed.Artist, "artist")
	}

	return nil
}

func AttachCreator(ctx context.Context, seriesID int64, name, role string) error {
	creator, _, err := model.FirstOrCreate[models.Creator](ctx, db.Values{"name": name}, nil)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "insert into creator_series (creator_id, series_id, role) values (?, ?, ?) on conflict do nothing", creator.ID, seriesID, role)

	return err
}

func markMissing(ctx context.Context, lib *models.Library, seen map[string]bool) (int, error) {
	releases, err := model.Query[models.Release]().
		WhereEq("library_id", lib.ID).
		WhereNotIn("status", []models.ReleaseStatus{models.Missing, models.Quarantined}).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	var gone []int64
	for _, r := range releases {
		if !seen[r.Path] {
			gone = append(gone, r.ID)
		}
	}
	if len(gone) == 0 {
		return 0, nil
	}

	_, err = model.Query[models.Release]().WhereIn("id", gone).Update(ctx, db.Values{"status": models.Missing})

	return len(gone), err
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func optionalInt(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}
