package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/library"
	"app/models"
)

const FormatVersion = 1

type Document struct {
	Format     string    `json:"format"`
	Version    int       `json:"version"`
	ExportedAt time.Time `json:"exported_at"`
	Settings   Settings  `json:"settings"`
	Libraries  []Library `json:"libraries"`
	Series     []Series  `json:"series"`
	Releases   []Release `json:"releases"`
	Profiles   []Profile `json:"profiles"`
}

type Settings struct {
	NamingTemplate      string  `json:"naming_template"`
	DefaultScanInterval int     `json:"default_scan_interval"`
	AutoLink            bool    `json:"auto_link"`
	AutoLinkThreshold   float64 `json:"auto_link_threshold"`
}

type Library struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	ScanEnabled  bool   `json:"scan_enabled"`
	ScanInterval int    `json:"scan_interval"`
}

type Credit struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

type Work struct {
	Key    string          `json:"key"`
	Kind   models.WorkKind `json:"kind"`
	Number *float64        `json:"number"`
	Title  string          `json:"title"`
}

type Series struct {
	Key         string            `json:"key"`
	Title       string            `json:"title"`
	Description *string           `json:"description"`
	Year        *int              `json:"year"`
	Status      *string           `json:"status"`
	Language    *string           `json:"language"`
	MatchState  models.MatchState `json:"match_state"`
	Provider    *string           `json:"provider"`
	ProviderID  *string           `json:"provider_id"`
	ProviderURL *string           `json:"provider_url"`
	Tags        []string          `json:"tags"`
	Circles     []string          `json:"circles"`
	Credits     []Credit          `json:"credits"`
	Works       []Work            `json:"works"`
}

type Release struct {
	QuarantineName string  `json:"quarantine_name,omitempty"`
	Library        string  `json:"library"`
	Path           string  `json:"path"`
	SeriesKey      string  `json:"series"`
	WorkKey        string  `json:"work"`
	Kind           string  `json:"kind"`
	Size           int64   `json:"size"`
	ContentHash    *string `json:"content_hash"`
	PagesHash      *string `json:"pages_hash"`
	PageCount      int     `json:"page_count"`
	Language       *string `json:"language"`
	Preferred      bool    `json:"preferred"`
}

type ReleaseRef struct {
	Library string `json:"library"`
	Path    string `json:"path"`
}

type Progress struct {
	ReleaseRef
	Page      int  `json:"page"`
	Completed bool `json:"completed"`
}

type Bookmark struct {
	ReleaseRef
	Page int     `json:"page"`
	Note *string `json:"note"`
}

type Collection struct {
	Name   string   `json:"name"`
	Series []string `json:"series"`
}

type Profile struct {
	Name        string       `json:"name"`
	Color       string       `json:"color"`
	Favorites   []string     `json:"favorites"`
	Progress    []Progress   `json:"progress"`
	Bookmarks   []Bookmark   `json:"bookmarks"`
	Collections []Collection `json:"collections"`
}

type ImportResult struct {
	Libraries        int      `json:"libraries"`
	Series           int      `json:"series"`
	Releases         int      `json:"releases"`
	Profiles         int      `json:"profiles"`
	Created          int      `json:"created"`
	Updated          int      `json:"updated"`
	Unchanged        int      `json:"unchanged"`
	Skipped          int      `json:"skipped"`
	Unresolved       int      `json:"unresolved"`
	Preserved        int      `json:"preserved_quarantine"`
	Recovered        int      `json:"recovered_quarantine"`
	SettingsRestored bool     `json:"settings_restored"`
	Details          []string `json:"details,omitempty"`
}

func (r ImportResult) Summary() string {
	settings := "kept local settings"
	if r.SettingsRestored {
		settings = "restored backup settings"
	}
	msg := fmt.Sprintf("Catalog: %d created, %d updated, %d unchanged; %d skipped, %d unresolved references. Quarantine: %d preserved, %d recovered; %s.", r.Created, r.Updated, r.Unchanged, r.Skipped, r.Unresolved, r.Preserved, r.Recovered, settings)
	if len(r.Details) != 0 {
		msg += " " + strings.Join(r.Details, "; ")
	}
	return msg
}

func (r *ImportResult) skip(reason string, unresolved bool) {
	r.Skipped++
	if unresolved {
		r.Unresolved++
	}
	if len(r.Details) < 5 {
		r.Details = append(r.Details, reason)
	}
}

type ImportOptions struct{ RestoreSettings bool }

func Import(ctx context.Context, r io.Reader) (ImportResult, error) {
	return ImportWithOptions(ctx, r, ImportOptions{})
}

func ImportWithOptions(ctx context.Context, r io.Reader, opts ImportOptions) (ImportResult, error) {
	var doc Document
	if err := json.NewDecoder(io.LimitReader(r, 256<<20)).Decode(&doc); err != nil {
		return ImportResult{}, fmt.Errorf("read catalog: %w", err)
	}
	if doc.Format != "saki-catalog" || doc.Version != FormatVersion {
		return ImportResult{}, fmt.Errorf("unsupported catalog format %q v%d", doc.Format, doc.Version)
	}

	var result ImportResult
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if opts.RestoreSettings {
			s := doc.Settings
			if strings.TrimSpace(s.NamingTemplate) == "" || utf8.RuneCountInString(s.NamingTemplate) > 255 || s.DefaultScanInterval < 0 || s.DefaultScanInterval > 10080 || s.AutoLinkThreshold < 0.8 || s.AutoLinkThreshold > 1 {
				return fmt.Errorf("invalid exported catalog settings")
			}
			local, err := models.Settings(ctx)
			if err != nil {
				return err
			}
			if err := update(ctx, &result, &local, db.Values{"naming_template": s.NamingTemplate, "default_scan_interval": s.DefaultScanInterval, "auto_link": s.AutoLink, "auto_link_threshold": s.AutoLinkThreshold}); err != nil {
				return err
			}
			result.SettingsRestored = true
		}
		libraries := map[string]models.Library{}
		for _, l := range doc.Libraries {
			if !filepath.IsAbs(l.Path) || filepath.Clean(l.Path) != l.Path || quarantineComponent(l.Path) {
				result.skip("invalid library: "+l.Path, false)
				continue
			}
			lib, err := merge[models.Library](ctx, &result, db.Values{"path": l.Path},
				db.Values{"name": l.Name, "scan_enabled": l.ScanEnabled, "scan_interval": l.ScanInterval})
			if err != nil {
				return err
			}
			libraries[l.Path] = lib
			result.Libraries++
		}

		series := map[string]models.Series{}
		works := map[string]models.Work{}
		for _, s := range doc.Series {
			row, err := importSeries(ctx, &result, s, works)
			if err != nil {
				return err
			}
			series[s.Key] = row
			result.Series++
		}

		releases := map[ReleaseRef]models.Release{}
		for _, rel := range doc.Releases {
			lib, ok := libraries[rel.Library]
			s, sok := series[rel.SeriesKey]
			w, wok := works[rel.SeriesKey+"\x00"+rel.WorkKey]
			if !ok || !sok || !wok {
				result.skip("release has unknown library, series or work: "+rel.Path, true)
				continue
			}
			row, err := importRelease(ctx, &result, lib, rel, s.ID, w.ID)
			if err != nil {
				return err
			}
			if row.ID == 0 {
				continue
			}
			releases[ReleaseRef{rel.Library, rel.Path}] = row
			result.Releases++
		}

		for _, p := range doc.Profiles {
			if err := importProfile(ctx, &result, p, series, releases); err != nil {
				return err
			}
			result.Profiles++
		}
		return nil
	})

	if err != nil {
		return ImportResult{}, err
	}
	return result, nil
}

func merge[T any](ctx context.Context, result *ImportResult, key, values db.Values) (T, error) {
	row, created, err := model.FirstOrCreate[T](ctx, key, values)
	if err == nil {
		if created {
			result.Created++
		} else {
			err = update(ctx, result, &row, values)
		}
	}
	return row, err
}

func update[T any](ctx context.Context, result *ImportResult, row *T, values db.Values) error {
	before := *row
	if err := model.Update(ctx, row, values); err != nil {
		return err
	}
	if reflect.DeepEqual(before, *row) {
		result.Unchanged++
	} else {
		result.Updated++
	}
	return nil
}

func importSeries(ctx context.Context, result *ImportResult, s Series, works map[string]models.Work) (models.Series, error) {
	row, err := merge[models.Series](ctx, result, db.Values{"key": s.Key}, db.Values{
		"title": s.Title, "sort_title": library.SortTitle(s.Title), "description": s.Description, "year": s.Year,
		"status": s.Status, "language": s.Language, "match_state": s.MatchState,
		"provider": s.Provider, "provider_id": s.ProviderID, "provider_url": s.ProviderURL,
	})
	if err != nil {
		return row, err
	}

	for _, name := range s.Tags {
		tag, err := merge[models.Tag](ctx, result, db.Values{"name": name}, nil)
		if err != nil {
			return row, err
		}
		if err := attach(ctx, result, "insert into series_tag (series_id, tag_id) values (?, ?) on conflict do nothing", row.ID, tag.ID); err != nil {
			return row, err
		}
	}
	for _, name := range s.Circles {
		circle, err := merge[models.Circle](ctx, result, db.Values{"name": name}, nil)
		if err != nil {
			return row, err
		}
		if err := attach(ctx, result, "insert into circle_series (circle_id, series_id) values (?, ?) on conflict do nothing", circle.ID, row.ID); err != nil {
			return row, err
		}
	}
	for _, c := range s.Credits {
		creator, err := merge[models.Creator](ctx, result, db.Values{"name": c.Name}, nil)
		if err != nil {
			return row, err
		}
		if err := attach(ctx, result, "insert into creator_series (creator_id, series_id, role) values (?, ?, ?) on conflict do nothing", creator.ID, row.ID, c.Role); err != nil {
			return row, err
		}
	}
	for _, w := range s.Works {
		work, err := merge[models.Work](ctx, result, db.Values{"series_id": row.ID, "key": w.Key},
			db.Values{"kind": w.Kind, "number": w.Number, "title": w.Title})
		if err != nil {
			return row, err
		}
		works[s.Key+"\x00"+w.Key] = work
	}

	return row, nil
}

func importProfile(ctx context.Context, result *ImportResult, p Profile, series map[string]models.Series, releases map[ReleaseRef]models.Release) error {
	row, err := merge[models.Profile](ctx, result, db.Values{"name": p.Name}, db.Values{"color": p.Color})
	if err != nil {
		return err
	}

	for _, key := range p.Favorites {
		if s, ok := series[key]; ok {
			if _, err := merge[models.Favorite](ctx, result, db.Values{"profile_id": row.ID, "series_id": s.ID}, nil); err != nil {
				return err
			}
		} else {
			result.skip("favorite references unknown series: "+key, true)
		}
	}
	for _, pr := range p.Progress {
		rel, ok := releases[pr.ReleaseRef]
		if !ok {
			result.skip("progress references unknown release: "+pr.Path, true)
			continue
		}
		if _, err := merge[models.ReadingProgress](ctx, result, db.Values{"profile_id": row.ID, "release_id": rel.ID},
			db.Values{"series_id": rel.SeriesID, "page": pr.Page, "page_count": rel.PageCount, "completed": pr.Completed}); err != nil {
			return err
		}
	}
	for _, b := range p.Bookmarks {
		if rel, ok := releases[b.ReleaseRef]; ok {
			if _, err := merge[models.Bookmark](ctx, result, db.Values{"profile_id": row.ID, "release_id": rel.ID, "page": b.Page}, db.Values{"note": b.Note}); err != nil {
				return err
			}
		} else {
			result.skip("bookmark references unknown release: "+b.Path, true)
		}
	}
	for _, c := range p.Collections {
		col, err := merge[models.Collection](ctx, result, db.Values{"profile_id": row.ID, "name": c.Name}, nil)
		if err != nil {
			return err
		}
		for _, key := range c.Series {
			if s, ok := series[key]; ok {
				if err := attach(ctx, result, "insert into collection_series (collection_id, series_id) values (?, ?) on conflict do nothing", col.ID, s.ID); err != nil {
					return err
				}
			} else {
				result.skip("collection references unknown series: "+key, true)
			}
		}
	}

	return nil
}

func attach(ctx context.Context, result *ImportResult, query string, args ...any) error {
	rows, err := db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	count, err := rows.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		result.Unchanged++
	} else {
		result.Created += int(count)
	}
	return nil
}
