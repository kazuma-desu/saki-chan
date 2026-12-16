package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"go.laravel.com/date"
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
	Library     string  `json:"library"`
	Path        string  `json:"path"`
	SeriesKey   string  `json:"series"`
	WorkKey     string  `json:"work"`
	Kind        string  `json:"kind"`
	Size        int64   `json:"size"`
	ContentHash *string `json:"content_hash"`
	PagesHash   *string `json:"pages_hash"`
	PageCount   int     `json:"page_count"`
	Language    *string `json:"language"`
	Preferred   bool    `json:"preferred"`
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
	Libraries int `json:"libraries"`
	Series    int `json:"series"`
	Releases  int `json:"releases"`
	Profiles  int `json:"profiles"`
}

func Export(ctx context.Context, w io.Writer) error {
	doc, err := build(ctx)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(doc)
}

func build(ctx context.Context) (Document, error) {
	doc := Document{Format: "saki-catalog", Version: FormatVersion, ExportedAt: date.Now(ctx)}

	settings, err := models.Settings(ctx)
	if err != nil {
		return doc, err
	}
	doc.Settings = Settings{settings.NamingTemplate, settings.DefaultScanInterval, settings.AutoLink, settings.AutoLinkThreshold}

	libraries, err := model.Query[models.Library]().OrderBy("id").Get(ctx)
	if err != nil {
		return doc, err
	}
	libPath := map[int64]string{}
	for _, l := range libraries {
		libPath[l.ID] = l.Path
		doc.Libraries = append(doc.Libraries, Library{l.Name, l.Path, l.ScanEnabled, l.ScanInterval})
	}

	series, err := model.Query[models.Series]().With("works", "tags", "circles").OrderBy("id").Get(ctx)
	if err != nil {
		return doc, err
	}
	seriesKey := map[int64]string{}
	workKey := map[int64]string{}
	for _, s := range series {
		seriesKey[s.ID] = s.Key
		out := Series{
			Key: s.Key, Title: s.Title, Description: s.Description, Year: s.Year, Status: s.Status, Language: s.Language,
			MatchState: s.MatchState, Provider: s.Provider, ProviderID: s.ProviderID, ProviderURL: s.ProviderURL,
			Tags: []string{}, Circles: []string{}, Works: []Work{},
		}
		for _, t := range s.Tags {
			out.Tags = append(out.Tags, t.Name)
		}
		for _, c := range s.Circles {
			out.Circles = append(out.Circles, c.Name)
		}
		for _, w := range s.Works {
			workKey[w.ID] = w.Key
			out.Works = append(out.Works, Work{w.Key, w.Kind, w.Number, w.Title})
		}
		if out.Credits, err = db.Select[Credit](ctx, "select c.name, cs.role from creators c join creator_series cs on cs.creator_id = c.id where cs.series_id = ? order by c.name", s.ID); err != nil {
			return doc, err
		}
		doc.Series = append(doc.Series, out)
	}

	releases, err := model.Query[models.Release]().OrderBy("id").Get(ctx)
	if err != nil {
		return doc, err
	}
	refs := map[int64]ReleaseRef{}
	for _, r := range releases {
		refs[r.ID] = ReleaseRef{libPath[r.LibraryID], r.Path}
		doc.Releases = append(doc.Releases, Release{
			Library: libPath[r.LibraryID], Path: r.Path, SeriesKey: seriesKey[r.SeriesID], WorkKey: workKey[r.WorkID],
			Kind: r.Kind, Size: r.Size, ContentHash: r.ContentHash, PagesHash: r.PagesHash, PageCount: r.PageCount,
			Language: r.Language, Preferred: r.Preferred,
		})
	}

	profiles, err := model.Query[models.Profile]().OrderBy("id").Get(ctx)
	if err != nil {
		return doc, err
	}
	for _, p := range profiles {
		out, err := exportProfile(ctx, p, seriesKey, refs)
		if err != nil {
			return doc, err
		}
		doc.Profiles = append(doc.Profiles, out)
	}

	return doc, nil
}

func exportProfile(ctx context.Context, p models.Profile, seriesKey map[int64]string, refs map[int64]ReleaseRef) (Profile, error) {
	out := Profile{Name: p.Name, Color: p.Color, Favorites: []string{}, Progress: []Progress{}, Bookmarks: []Bookmark{}, Collections: []Collection{}}

	favorites, err := model.Query[models.Favorite]().WhereEq("profile_id", p.ID).Get(ctx)
	if err != nil {
		return out, err
	}
	for _, f := range favorites {
		out.Favorites = append(out.Favorites, seriesKey[f.SeriesID])
	}
	progress, err := model.Query[models.ReadingProgress]().WhereEq("profile_id", p.ID).Get(ctx)
	if err != nil {
		return out, err
	}
	for _, pr := range progress {
		out.Progress = append(out.Progress, Progress{refs[pr.ReleaseID], pr.Page, pr.Completed})
	}
	bookmarks, err := model.Query[models.Bookmark]().WhereEq("profile_id", p.ID).Get(ctx)
	if err != nil {
		return out, err
	}
	for _, b := range bookmarks {
		out.Bookmarks = append(out.Bookmarks, Bookmark{refs[b.ReleaseID], b.Page, b.Note})
	}
	collections, err := model.Query[models.Collection]().WhereEq("profile_id", p.ID).With("series").Get(ctx)
	if err != nil {
		return out, err
	}
	for _, c := range collections {
		col := Collection{Name: c.Name, Series: []string{}}
		for _, s := range c.Series {
			col.Series = append(col.Series, s.Key)
		}
		out.Collections = append(out.Collections, col)
	}

	return out, nil
}

// Import merges by natural keys (library path, series key, release path), so
// running the same file twice changes nothing; imported releases start as
// pending so the next hash pass re-verifies them against the disk...
func Import(ctx context.Context, r io.Reader) (ImportResult, error) {
	var doc Document
	if err := json.NewDecoder(io.LimitReader(r, 256<<20)).Decode(&doc); err != nil {
		return ImportResult{}, fmt.Errorf("read catalog: %w", err)
	}
	if doc.Format != "saki-catalog" || doc.Version != FormatVersion {
		return ImportResult{}, fmt.Errorf("unsupported catalog format %q v%d", doc.Format, doc.Version)
	}

	var result ImportResult
	err := db.Transaction(ctx, func(ctx context.Context) error {
		libraries := map[string]models.Library{}
		for _, l := range doc.Libraries {
			lib, _, err := model.UpdateOrCreate[models.Library](ctx, db.Values{"path": l.Path},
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
			row, err := importSeries(ctx, s, works)
			if err != nil {
				return err
			}
			series[s.Key] = row
			result.Series++
		}

		releases := map[ReleaseRef]int64{}
		for _, rel := range doc.Releases {
			lib, ok := libraries[rel.Library]
			s, sok := series[rel.SeriesKey]
			w, wok := works[rel.SeriesKey+"\x00"+rel.WorkKey]
			if !ok || !sok || !wok {
				continue
			}
			status := models.Pending
			if _, err := os.Lstat(filepath.Join(lib.Path, filepath.FromSlash(rel.Path))); err != nil {
				status = models.Missing
			}
			row, _, err := model.UpdateOrCreate[models.Release](ctx,
				db.Values{"library_id": lib.ID, "path": rel.Path},
				db.Values{
					"series_id": s.ID, "work_id": w.ID, "kind": rel.Kind, "size": rel.Size, "status": status,
					"content_hash": rel.ContentHash, "pages_hash": rel.PagesHash, "page_count": rel.PageCount,
					"language": rel.Language, "preferred": rel.Preferred,
				})
			if err != nil {
				return err
			}
			releases[ReleaseRef{rel.Library, rel.Path}] = row.ID
			result.Releases++
		}

		for _, p := range doc.Profiles {
			if err := importProfile(ctx, p, series, releases); err != nil {
				return err
			}
			result.Profiles++
		}
		return nil
	})

	return result, err
}

func importSeries(ctx context.Context, s Series, works map[string]models.Work) (models.Series, error) {
	row, _, err := model.UpdateOrCreate[models.Series](ctx, db.Values{"key": s.Key}, db.Values{
		"title": s.Title, "sort_title": library.SortTitle(s.Title), "description": s.Description, "year": s.Year,
		"status": s.Status, "language": s.Language, "match_state": s.MatchState,
		"provider": s.Provider, "provider_id": s.ProviderID, "provider_url": s.ProviderURL,
	})
	if err != nil {
		return row, err
	}

	for _, name := range s.Tags {
		tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return row, err
		}
		if _, err := db.Exec(ctx, "insert into series_tag (series_id, tag_id) values (?, ?) on conflict do nothing", row.ID, tag.ID); err != nil {
			return row, err
		}
	}
	for _, name := range s.Circles {
		circle, _, err := model.FirstOrCreate[models.Circle](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return row, err
		}
		if _, err := db.Exec(ctx, "insert into circle_series (circle_id, series_id) values (?, ?) on conflict do nothing", circle.ID, row.ID); err != nil {
			return row, err
		}
	}
	for _, c := range s.Credits {
		if err := library.AttachCreator(ctx, row.ID, c.Name, c.Role); err != nil {
			return row, err
		}
	}
	for _, w := range s.Works {
		work, _, err := model.UpdateOrCreate[models.Work](ctx, db.Values{"series_id": row.ID, "key": w.Key},
			db.Values{"kind": w.Kind, "number": w.Number, "title": w.Title})
		if err != nil {
			return row, err
		}
		works[s.Key+"\x00"+w.Key] = work
	}

	return row, nil
}

func importProfile(ctx context.Context, p Profile, series map[string]models.Series, releases map[ReleaseRef]int64) error {
	row, _, err := model.UpdateOrCreate[models.Profile](ctx, db.Values{"name": p.Name}, db.Values{"color": p.Color})
	if err != nil {
		return err
	}

	for _, key := range p.Favorites {
		if s, ok := series[key]; ok {
			if _, _, err := model.FirstOrCreate[models.Favorite](ctx, db.Values{"profile_id": row.ID, "series_id": s.ID}, nil); err != nil {
				return err
			}
		}
	}
	for _, pr := range p.Progress {
		id, ok := releases[pr.ReleaseRef]
		if !ok {
			continue
		}
		rel, err := model.Find[models.Release](ctx, id)
		if err != nil {
			return err
		}
		if _, _, err := model.UpdateOrCreate[models.ReadingProgress](ctx, db.Values{"profile_id": row.ID, "release_id": id},
			db.Values{"series_id": rel.SeriesID, "page": pr.Page, "page_count": rel.PageCount, "completed": pr.Completed}); err != nil {
			return err
		}
	}
	for _, b := range p.Bookmarks {
		if id, ok := releases[b.ReleaseRef]; ok {
			if _, _, err := model.UpdateOrCreate[models.Bookmark](ctx, db.Values{"profile_id": row.ID, "release_id": id, "page": b.Page}, db.Values{"note": b.Note}); err != nil {
				return err
			}
		}
	}
	for _, c := range p.Collections {
		col, _, err := model.FirstOrCreate[models.Collection](ctx, db.Values{"profile_id": row.ID, "name": c.Name}, nil)
		if err != nil {
			return err
		}
		for _, key := range c.Series {
			if s, ok := series[key]; ok {
				if _, err := db.Exec(ctx, "insert into collection_series (collection_id, series_id) values (?, ?) on conflict do nothing", col.ID, s.ID); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
