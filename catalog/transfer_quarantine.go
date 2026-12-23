package catalog

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/library"
	"app/media"
	"app/models"
)

func quarantineComponent(path string) bool {
	for part := range strings.SplitSeq(filepath.ToSlash(path), "/") {
		if strings.EqualFold(part, ".saki-quarantine") {
			return true
		}
	}
	return false
}

func importRelease(ctx context.Context, result *ImportResult, lib models.Library, rel Release, seriesID, workID int64) (models.Release, error) {
	var empty models.Release
	if !fs.ValidPath(rel.Path) || rel.Path == "." || !filepath.IsLocal(filepath.FromSlash(rel.Path)) ||
		strings.ContainsAny(rel.Path, "\\:\x00") || quarantineComponent(rel.Path) {
		result.skip("invalid release path: "+rel.Path, false)
		return empty, nil
	}
	key := db.Values{"library_id": lib.ID, "path": rel.Path}
	existing, err := model.Query[models.Release]().WhereEq("library_id", lib.ID).WhereEq("path", rel.Path).LockForUpdate().First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return empty, err
	}
	if existing.Status == models.Quarantined || existing.QuarantinePath != nil {
		result.Preserved++
		result.Unchanged++
		return existing, nil
	}
	status := models.Pending
	source := filepath.Join(lib.Path, filepath.FromSlash(rel.Path))
	for path := source; ; path = filepath.Dir(path) {
		info, err := os.Lstat(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			status = models.Missing
		case err != nil || info.Mode()&os.ModeSymlink != 0:
			result.skip("inaccessible or linked release path: "+rel.Path, false)
			return empty, nil
		}
		if filepath.Dir(path) == path {
			break
		}
	}
	values := db.Values{"series_id": seriesID, "work_id": workID, "kind": rel.Kind, "size": rel.Size,
		"status": status, "content_hash": rel.ContentHash, "pages_hash": rel.PagesHash, "page_count": rel.PageCount,
		"preferred": rel.Preferred, "language": rel.Language}
	if rel.QuarantineName != "" && status != models.Missing {
		result.skip("quarantine not recovered: original present: "+rel.Path, false)
	} else if rel.QuarantineName != "" {
		candidate, digest, ok := verifiedQuarantine(ctx, lib, rel)
		if err := ctx.Err(); err != nil {
			return empty, err
		}
		if ok {
			// Two restores must not claim the same physical copy under different release keys.
			if _, err := model.Query[models.Library]().WhereEq("id", lib.ID).LockForUpdate().First(ctx); err != nil {
				return empty, err
			}
			claimed, err := model.Query[models.Release]().WhereEq("quarantine_path", candidate).Exists(ctx)
			if err != nil {
				return empty, err
			}
			ok = !claimed
		}
		if ok {
			values["status"], values["preferred"] = models.Quarantined, false
			values["quarantine_path"], values["quarantined_at"] = candidate, date.Now(ctx)
			values["content_hash"], values["pages_hash"] = digest.ContentHash, digest.PagesHash
			values["page_count"], values["size"] = digest.PageCount, digest.Size
			result.Recovered++
		} else {
			result.skip("quarantine not recovered: "+rel.Path, false)
		}
	}
	if existing.ID != 0 {
		err := update(ctx, result, &existing, values)
		return existing, err
	}
	row, created, err := model.FirstOrCreate[models.Release](ctx, key, values)
	if err != nil {
		return empty, err
	}
	if created {
		result.Created++
	} else {
		result.skip("release created concurrently; kept local row: "+rel.Path, false)
		if values["status"] == models.Quarantined {
			result.Recovered--
		}
	}
	return row, nil
}

func verifiedQuarantine(ctx context.Context, lib models.Library, rel Release) (string, media.Digest, bool) {
	var zero media.Digest
	if !library.ValidQuarantineName(rel.QuarantineName, rel.Path) || rel.ContentHash == nil {
		return "", zero, false
	}
	dir := lib.QuarantineDir()
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil || resolved != dir {
		return "", zero, false
	}
	file := filepath.Join(dir, rel.QuarantineName)
	info, err := os.Lstat(file)
	if err != nil {
		return "", zero, false
	}
	kind := media.Kind(rel.Kind)
	valid := (kind == media.KindArchive && info.Mode().IsRegular()) || (kind == media.KindDirectory && info.IsDir())
	if !valid {
		return "", zero, false
	}
	if kind == media.KindDirectory {
		// Restoring or purging would act on the whole directory, not just the hashed pages.
		entries, err := os.ReadDir(file)
		if err != nil || len(entries) == 0 {
			return "", zero, false
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() || strings.HasPrefix(entry.Name(), ".") || !media.IsImage(entry.Name()) {
				return "", zero, false
			}
		}
	}
	digest, err := media.Hash(ctx, file, kind, media.DefaultLimits)
	if err != nil || digest.ContentHash != *rel.ContentHash {
		return "", zero, false
	}
	return file, digest, true
}
