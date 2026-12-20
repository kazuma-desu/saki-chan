package library

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	MovePlanned  = "planned"
	MoveMoved    = "moved"
	MoveReverted = "reverted"
	MoveSkipped  = "skipped"
	MoveFailed   = "failed"
)

var (
	token      = regexp.MustCompile(`\{(series|volume|chapter|number|title|year|language|kind)\}`)
	unsafeChar = regexp.MustCompile(`[<>:"\\|?*\x00-\x1f]`)
)

var separators = strings.NewReplacer("/", "", "\\", "")

func RenderPath(template string, series *models.Series, work *models.Work, release *models.Release) string {
	rendered := token.ReplaceAllStringFunc(template, func(t string) string {
		return separators.Replace(tokenValue(t, series, work, release))
	})

	var segments []string
	for _, s := range strings.Split(rendered, "/") {
		s = strings.Trim(spaces.ReplaceAllString(unsafeChar.ReplaceAllString(s, ""), " "), " .")
		if s != "" && s != ".." {
			segments = append(segments, s)
		}
	}
	if len(segments) == 0 {
		segments = []string{strings.Trim(unsafeChar.ReplaceAllString(separators.Replace(series.Title), ""), " .")}
	}
	if work.Kind == models.OneShot && work.Number == nil && !strings.Contains(template, "{title}") {
		segments[len(segments)-1] += " - " + separators.Replace(work.Title)
	}

	result := strings.Join(segments, "/")
	if release.Kind == "archive" {
		result += strings.ToLower(path.Ext(release.Path))
	}

	return result
}

func tokenValue(t string, series *models.Series, work *models.Work, release *models.Release) string {
	switch t {
	case "{series}":
		return series.Title
	case "{title}":
		return work.Title
	case "{kind}":
		return string(work.Kind)
	case "{year}":
		if series.Year != nil {
			return fmt.Sprint(*series.Year)
		}
	case "{language}":
		if release.Language != nil {
			return *release.Language
		}
	case "{number}":
		if work.Number != nil {
			return fmt.Sprint(*work.Number)
		}
	case "{volume}":
		if work.Kind == models.Volume && work.Number != nil {
			return fmt.Sprintf("v%02g", *work.Number)
		}
	case "{chapter}":
		if work.Kind == models.Chapter && work.Number != nil {
			return fmt.Sprintf("c%03g", *work.Number)
		}
	}

	return ""
}

func Plan(ctx context.Context, lib *models.Library, template string) (models.OrganizeBatch, error) {
	batch := models.OrganizeBatch{LibraryID: lib.ID, Template: template}
	releases, err := model.Query[models.Release]().
		WhereEq("library_id", lib.ID).
		WhereIn("status", []models.ReleaseStatus{models.Ready, models.Pending, models.Broken}).
		With("series", "work").
		OrderBy("path").
		Get(ctx)
	if err != nil {
		return batch, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &batch); err != nil {
			return err
		}

		claimed := map[string]bool{}
		for _, r := range releases {
			to := RenderPath(template, r.Series, r.Work, &r)
			if to == r.Path {
				continue
			}

			move := models.OrganizeMove{OrganizeBatchID: batch.ID, ReleaseID: &r.ID, FromPath: r.Path, ToPath: to, Status: MovePlanned}
			if _, err := AffectedFiles(lib, &r); err != nil {
				reason := err.Error()
				move.Status, move.Error = MoveSkipped, &reason
			} else if reason := conflict(lib, to, claimed); reason != "" {
				move.Status, move.Error = MoveSkipped, &reason
			} else {
				claimed[to] = true
			}

			if err := model.Create(ctx, &move); err != nil {
				return err
			}
		}
		return nil
	})

	return batch, err
}

// Each move is journaled before the next starts and move() treats "source gone,
// target present" as done, so a crashed apply or revert resumes where it stopped...
func Apply(ctx context.Context, batch *models.OrganizeBatch, progress Progress) error {
	return walkMoves(ctx, batch, MovePlanned, MoveMoved, models.BatchApplied, false, progress)
}

func Revert(ctx context.Context, batch *models.OrganizeBatch, progress Progress) error {
	return walkMoves(ctx, batch, MoveMoved, MoveReverted, models.BatchReverted, true, progress)
}

func walkMoves(ctx context.Context, batch *models.OrganizeBatch, from, to string, final models.BatchStatus, reverse bool, progress Progress) error {
	lib, err := model.Find[models.Library](ctx, batch.LibraryID)
	if err != nil {
		return err
	}

	query := model.Query[models.OrganizeMove]().WhereEq("organize_batch_id", batch.ID).WhereEq("status", from)
	if reverse {
		query = query.OrderByDesc("id")
	} else {
		query = query.OrderBy("id")
	}
	moves, err := query.Get(ctx)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, batch, db.Values{"status": models.BatchApplying}); err != nil {
		return err
	}

	failed := false
	for i := range moves {
		m := &moves[i]
		if err := progress(i, len(moves), m.ToPath); err != nil {
			return err
		}

		src, dst := m.FromPath, m.ToPath
		if reverse {
			src, dst = dst, src
		}
		if err := relocate(ctx, &lib, m, src, dst); err != nil {
			failed = true
			msg := err.Error()
			if err := model.Update(ctx, m, db.Values{"status": MoveFailed, "error": msg}); err != nil {
				return err
			}
			continue
		}
		if err := model.Update(ctx, m, db.Values{"status": to, "error": nil}); err != nil {
			return err
		}
		removeEmptyParents(lib.Path, filepath.Join(lib.Path, filepath.FromSlash(src)))
	}

	values := db.Values{"status": final}
	if failed {
		values["status"] = models.BatchFailed
	}
	if final == models.BatchApplied {
		values["applied_at"] = date.Now(ctx)
	} else {
		values["reverted_at"] = date.Now(ctx)
	}
	if err := model.Update(ctx, batch, values); err != nil {
		return err
	}

	return progress(len(moves), len(moves), "Organize complete")
}

func relocate(ctx context.Context, lib *models.Library, m *models.OrganizeMove, src, dst string) error {
	if !filepath.IsLocal(filepath.FromSlash(src)) || !filepath.IsLocal(filepath.FromSlash(dst)) {
		return fmt.Errorf("move from %s to %s escapes the library", src, dst)
	}
	if m.ReleaseID == nil {
		return fmt.Errorf("release for %s no longer exists", src)
	}
	r, err := model.Find[models.Release](ctx, *m.ReleaseID)
	if err != nil {
		return err
	}
	if r.LibraryID != lib.ID || (r.Path != src && r.Path != dst) || r.Status == models.Quarantined {
		return fmt.Errorf("release for %s has changed location", src)
	}
	if r.Path == dst {
		_, err := AffectedFiles(lib, &r)
		return err
	}
	if err := move(lib, &r, Abs(lib, &r), filepath.Join(lib.Path, filepath.FromSlash(dst))); err != nil {
		return err
	}
	return model.Update(ctx, &r, db.Values{"path": dst})
}

func conflict(lib *models.Library, to string, claimed map[string]bool) string {
	switch {
	case !filepath.IsLocal(filepath.FromSlash(to)):
		return "target escapes the library"
	case claimed[to]:
		return "another release maps to the same target"
	}
	if _, err := os.Lstat(filepath.Join(lib.Path, filepath.FromSlash(to))); err == nil {
		return "target already exists"
	}

	return ""
}

func removeEmptyParents(root, p string) {
	for dir := filepath.Dir(p); dir != filepath.Clean(root) && strings.HasPrefix(dir, root); dir = filepath.Dir(dir) {
		if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
			return
		}
		if os.Remove(dir) != nil {
			return
		}
	}
}
