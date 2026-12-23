package metadata

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/model"

	"app/library"
	"app/media"
	"app/models"
)

type ComicInfo struct{}

func (ComicInfo) Name() string           { return "comicinfo" }
func (ComicInfo) Label() string          { return "ComicInfo.xml" }
func (ComicInfo) NeedsKey() bool         { return false }
func (ComicInfo) NSFW() bool             { return false }
func (ComicInfo) EnrichmentOnly() bool   { return false }
func (ComicInfo) ConfigurableRole() bool { return false }

func (ComicInfo) Details(ctx context.Context, _ string, id string) (Details, error) {
	part, _, ok := strings.Cut(id, ":")
	seriesID, err := strconv.ParseInt(part, 10, 64)
	if err != nil || !ok || seriesID <= 0 {
		return Details{}, ErrLookup
	}
	d, err := LocalDetails(ctx, seriesID)
	if err != nil {
		return Details{}, err
	}
	if d.ExternalID != id {
		return Details{}, ErrLookup
	}
	return d, nil
}

func LocalDetails(ctx context.Context, seriesID int64) (Details, error) {
	releases, err := model.Query[models.Release]().WhereEq("series_id", seriesID).
		WhereEq("status", models.Ready).With("library").OrderByDesc("preferred").OrderBy("id").Get(ctx)
	if err != nil {
		return Details{}, err
	}
	seen := map[string]bool{}
	for _, release := range releases {
		if err := ctx.Err(); err != nil {
			return Details{}, err
		}
		if !fs.ValidPath(release.Path) || !filepath.IsLocal(filepath.FromSlash(release.Path)) {
			continue
		}
		dir := library.Abs(release.Library, &release)
		if release.Kind != string(media.KindDirectory) {
			dir = filepath.Dir(dir)
		}
		if seen[dir] {
			continue
		}
		seen[dir] = true
		rel, err := filepath.Rel(release.Library.Path, dir)
		if err != nil {
			return Details{}, err
		}
		d, err := readSidecar(release.Library.Path, rel)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return Details{}, ErrLookup
		}
		d.ExternalID = strconv.FormatInt(seriesID, 10) + ":" + d.ExternalID
		return d, nil
	}
	return Details{}, ErrLookup
}

const maxSidecar = 256 << 10

func readSidecar(rootPath, dir string) (Details, error) {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return Details{}, err
	}
	defer func() { _ = root.Close() }()
	name := filepath.Join(dir, "ComicInfo.xml")
	info, err := root.Lstat(name)
	if err != nil {
		return Details{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxSidecar {
		return Details{}, ErrLookup
	}
	f, err := root.Open(name)
	if err != nil {
		return Details{}, err
	}
	defer func() { _ = f.Close() }()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return Details{}, ErrLookup
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSidecar+1))
	if err != nil || len(data) > maxSidecar {
		return Details{}, ErrLookup
	}
	return parseSidecar(data)
}

type comicRecord struct {
	XMLName   xml.Name `xml:"ComicInfo"`
	Series    string
	Title     string
	Summary   string
	Year      int
	Genre     string
	Tags      string
	Writer    string
	Penciller string
}

func parseSidecar(data []byte) (Details, error) {
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	var record comicRecord
	depth, roots := 0, 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Details{}, ErrLookup
		}
		switch t := token.(type) {
		case xml.Directive:
			return Details{}, ErrLookup
		case xml.StartElement:
			if depth == 0 {
				roots++
			}
			depth++
			if depth > 32 || roots > 1 {
				return Details{}, ErrLookup
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(t)) != 0 {
				return Details{}, ErrLookup
			}
		}
	}
	if err := xml.Unmarshal(data, &record); err != nil {
		return Details{}, ErrLookup
	}
	title := strings.TrimSpace(record.Series)
	if title == "" {
		title = strings.TrimSpace(record.Title)
	}
	if title == "" || utf8.RuneCountInString(title) > 255 || utf8.RuneCountInString(record.Summary) > 10000 ||
		(record.Year != 0 && (record.Year < 1900 || record.Year > 2100)) {
		return Details{}, ErrLookup
	}
	d := Details{Candidate: Candidate{
		Title: title, Year: record.Year, Description: strings.TrimSpace(record.Summary),
		ExternalID: fmt.Sprintf("%x", sha256.Sum256(data)),
	}}
	for _, field := range []struct{ text, role string }{
		{record.Genre, ""}, {record.Tags, ""}, {record.Writer, "author"}, {record.Penciller, "artist"},
	} {
		for name := range strings.SplitSeq(field.text, ",") {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if utf8.RuneCountInString(name) > 255 || len(d.Tags)+len(d.Creators) >= 100 {
				return Details{}, ErrLookup
			}
			if field.role == "" {
				d.Tags = append(d.Tags, name)
			} else {
				d.Creators = append(d.Creators, Person{Name: name, Role: field.role})
			}
		}
	}
	return d, nil
}
