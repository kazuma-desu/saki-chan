package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const exportBatch = 128

func Export(ctx context.Context, w io.Writer) error {
	settings, err := models.Settings(ctx)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, `{"format":"saki-catalog","version":%d,"exported_at":`, FormatVersion); err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	if err := enc.Encode(date.Now(ctx)); err != nil {
		return err
	}
	if _, err := io.WriteString(w, `,"settings":`); err != nil {
		return err
	}
	if err := enc.Encode(Settings{settings.NamingTemplate, settings.DefaultScanInterval, settings.AutoLink, settings.AutoLinkThreshold}); err != nil {
		return err
	}
	for _, section := range exportSections {
		if _, err := fmt.Fprintf(w, `,"%s":[`, section.name); err != nil {
			return err
		}
		var last int64
		for {
			rows, err := db.Select[struct {
				ID   int64
				Item string
			}](ctx, section.query, last, exportBatch)
			if err != nil {
				return err
			}
			for _, row := range rows {
				if last != 0 {
					if _, err := io.WriteString(w, ",\n"); err != nil {
						return err
					}
				}
				if _, err := io.WriteString(w, row.Item); err != nil {
					return err
				}
				last = row.ID
			}
			if len(rows) < exportBatch {
				break
			}
		}
		if _, err := io.WriteString(w, "]"); err != nil {
			return err
		}
	}
	_, err = io.WriteString(w, "}\n")
	return err
}

var exportSections = []struct{ name, query string }{
	{"libraries", `select id, json_build_object('name', name, 'path', path, 'scan_enabled', scan_enabled,
		'scan_interval', scan_interval)::text item from libraries where id > ? order by id limit ?`},
	{"series", `select s.id, json_build_object('key', s.key, 'title', s.title, 'description', s.description,
		'year', s.year, 'status', s.status, 'language', s.language, 'match_state', s.match_state,
		'provider', s.provider, 'provider_id', s.provider_id, 'provider_url', s.provider_url,
		'tags', array(select t.name from tags t join series_tag st on t.id=st.tag_id where st.series_id=s.id order by t.name),
		'circles', array(select c.name from circles c join circle_series cs on c.id=cs.circle_id where cs.series_id=s.id order by c.name),
		'credits', array(select json_build_object('name', c.name, 'role', cs.role) from creators c join creator_series cs
			on c.id=cs.creator_id where cs.series_id=s.id order by c.name),
		'works', array(select json_build_object('key', w.key, 'kind', w.kind, 'number', w.number, 'title', w.title)
			from works w where w.series_id=s.id order by w.id))::text item from series s where s.id > ? order by s.id limit ?`},
	{"releases", `select r.id, json_build_object('library', l.path, 'path', r.path, 'series', s.key, 'work', w.key,
		'kind', r.kind, 'size', r.size, 'content_hash', r.content_hash, 'pages_hash', r.pages_hash,
		'page_count', r.page_count, 'language', r.language, 'preferred', r.preferred,
		'quarantine_name', case when r.status='quarantined' then regexp_replace(r.quarantine_path, '^.*/', '') end)::text item
		from releases r join libraries l on l.id=r.library_id join series s on s.id=r.series_id join works w on w.id=r.work_id
		where r.id > ? order by r.id limit ?`},
	{"profiles", `select p.id, json_build_object('name', p.name, 'color', p.color,
		'favorites', array(select s.key from favorites f join series s on s.id=f.series_id where f.profile_id=p.id order by f.id),
		'progress', array(select json_build_object('library', l.path, 'path', r.path, 'page', pr.page, 'completed', pr.completed)
			from reading_progress pr join releases r on r.id=pr.release_id join libraries l on l.id=r.library_id
			where pr.profile_id=p.id order by pr.id),
		'bookmarks', array(select json_build_object('library', l.path, 'path', r.path, 'page', b.page, 'note', b.note)
			from bookmarks b join releases r on r.id=b.release_id join libraries l on l.id=r.library_id
			where b.profile_id=p.id order by b.id),
		'collections', array(select json_build_object('name', c.name, 'series', array(select s.key from collection_series cs
			join series s on s.id=cs.series_id where cs.collection_id=c.id order by s.key))
			from collections c where c.profile_id=p.id order by c.id))::text item from profiles p where p.id > ? order by p.id limit ?`},
}
