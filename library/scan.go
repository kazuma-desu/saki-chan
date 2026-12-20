package library

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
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
	Found     int `json:"found"`
	Added     int `json:"added"`
	Changed   int `json:"changed"`
	Missing   int `json:"missing"`
	Conflicts int `json:"conflicts,omitempty"`
}

type scanRow struct {
	ID              int64
	Path            string
	Kind            string
	Status          models.ReleaseStatus
	ScanFingerprint *string
}

func Abs(lib *models.Library, release *models.Release) string {
	return filepath.Join(lib.Path, filepath.FromSlash(release.Path))
}

// Scan only reads the filesystem; every change it makes is to catalog rows,
// keyed by library and relative path so re-running it is always safe...
func Scan(ctx context.Context, lib *models.Library, progress Progress) (ScanResult, error) {
	candidates, err := discover(ctx, lib.Path)
	if err != nil {
		return ScanResult{}, err
	}

	result := ScanResult{Found: len(candidates)}
	rows, err := db.Table("releases").WhereEq("library_id", lib.ID).
		Select("id", "path", "kind", "status", "scan_fingerprint").Get[scanRow](ctx)
	if err != nil {
		return result, err
	}
	unseen := make(map[string]*scanRow, len(rows))
	for i := range rows {
		unseen[rows[i].Path] = &rows[i]
	}
	for i, c := range candidates {
		if err := progress(i, len(candidates), c.rel); err != nil {
			return result, err
		}
		r := unseen[c.rel]
		delete(unseen, c.rel)
		switch {
		case r == nil:
			err = addRelease(ctx, lib, c)
			if err == nil {
				result.Added++
			}
		case r.Status == models.Quarantined:
			// Restore still owns this path; never hash its replacement as the original.
			result.Conflicts++
		case r.Status == models.Missing || r.Kind != string(c.kind) || r.ScanFingerprint == nil || *r.ScanFingerprint != c.fingerprint:
			var changed int64
			changed, err = model.Query[models.Release]().WhereEq("id", r.ID).
				WhereEq("path", c.rel).WhereNotIn("status", []models.ReleaseStatus{models.Quarantined}).
				Update(ctx, db.Values{
					"kind": c.kind, "size": c.size, "modified_at": c.modified.UTC().Truncate(time.Second),
					"scan_fingerprint": c.fingerprint, "status": models.Pending, "error": nil,
					"content_hash": nil, "pages_hash": nil, "hashed_at": nil, "page_count": 0,
				})
			result.Changed += int(changed)
		}
		if err != nil {
			return result, fmt.Errorf("scan %s: %w", c.rel, err)
		}
	}

	if result.Missing, err = markMissing(ctx, unseen); err != nil {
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
	total, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}

	done := 0
	for releases, err := range query.ChunkByID(ctx, 256) {
		if err != nil {
			return done, err
		}
		for i := range releases {
			release := &releases[i]
			if err := progress(done, int(total), release.Path); err != nil {
				return done, err
			}
			if err := HashRelease(ctx, lib, release); err != nil {
				return done, err
			}
			done++
		}
	}

	return done, progress(done, done, "Hashing complete")
}

func HashRelease(ctx context.Context, lib *models.Library, release *models.Release) error {
	if release.Status == models.Quarantined {
		return nil
	}
	digest, err := media.Hash(ctx, Abs(lib, release), media.Kind(release.Kind), media.DefaultLimits)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	values := db.Values{
		"status":       models.Ready,
		"error":        nil,
		"content_hash": digest.ContentHash,
		"pages_hash":   digest.PagesHash,
		"page_count":   digest.PageCount,
		"hashed_at":    date.Now(ctx),
	}
	if err != nil {
		values = db.Values{"status": models.Broken, "error": err.Error()}
	}
	// A queued batch can outlive a quarantine or a rescan.
	q := model.Query[models.Release]().WhereEq("id", release.ID).
		WhereEq("path", release.Path).WhereEq("status", release.Status)
	if release.ScanFingerprint != nil {
		q = q.WhereEq("scan_fingerprint", *release.ScanFingerprint)
	}
	_, err = q.Update(ctx, values)
	return err
}

func addRelease(ctx context.Context, lib *models.Library, c candidate) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		series, work, parsed, err := placeRelease(ctx, lib, c.rel)
		if err != nil {
			return err
		}

		modified := c.modified.UTC().Truncate(time.Second)
		return model.Create(ctx, &models.Release{
			LibraryID: lib.ID, SeriesID: series.ID, WorkID: work.ID,
			Path: c.rel, Kind: string(c.kind), Size: c.size, ModifiedAt: &modified,
			ScanFingerprint: &c.fingerprint, Language: optional(parsed.Language),
		})
	})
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

func markMissing(ctx context.Context, unseen map[string]*scanRow) (int, error) {
	var gone []int64
	for _, r := range unseen {
		if r.Status != models.Missing && r.Status != models.Quarantined {
			gone = append(gone, r.ID)
		}
	}
	count := 0
	for ids := range slices.Chunk(gone, 500) {
		n, err := model.Query[models.Release]().WhereIn("id", ids).
			WhereNotIn("status", []models.ReleaseStatus{models.Missing, models.Quarantined}).
			Update(ctx, db.Values{"status": models.Missing})
		if err != nil {
			return count, err
		}
		count += int(n)
	}
	return count, nil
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
