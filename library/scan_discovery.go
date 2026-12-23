package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"app/media"
)

type candidate struct {
	rel         string
	kind        media.Kind
	size        int64
	modified    time.Time
	fingerprint string
}

func discover(ctx context.Context, root string) ([]candidate, error) {
	var found []candidate
	var visit func(string) error
	visit = func(rel string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, err := os.ReadDir(filepath.Join(root, rel))
		if err != nil {
			return err
		}

		var pages []fs.FileInfo
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			switch {
			case e.IsDir():
				if err := visit(filepath.Join(rel, e.Name())); err != nil {
					return err
				}
			case e.Type().IsRegular() && media.IsArchive(e.Name()):
				info, err := e.Info()
				if err != nil {
					return err
				}
				found = append(found, candidate{
					rel: filepath.ToSlash(filepath.Join(rel, e.Name())), kind: media.KindArchive,
					size: info.Size(), modified: info.ModTime(),
					fingerprint: fmt.Sprintf("%d:%d", info.Size(), info.ModTime().UnixNano()),
				})
			case rel != "" && e.Type().IsRegular() && media.IsImage(e.Name()):
				info, err := e.Info()
				if err != nil {
					return err
				}
				pages = append(pages, info)
			}
		}
		if len(pages) != 0 {
			found = append(found, imageDirectory(filepath.ToSlash(rel), pages))
		}
		return nil
	}

	err := visit("")
	return found, err
}

func imageDirectory(rel string, pages []fs.FileInfo) candidate {
	sort.Slice(pages, func(i, j int) bool {
		return media.NaturalLess(pages[i].Name(), pages[j].Name())
	})
	c := candidate{rel: rel, kind: media.KindDirectory}
	h := sha256.New()
	for _, page := range pages {
		_, _ = fmt.Fprintf(h, "%s\x00%d:%d\n", page.Name(), page.Size(), page.ModTime().UnixNano())
		c.size += page.Size()
		if page.ModTime().After(c.modified) {
			c.modified = page.ModTime()
		}
	}
	c.fingerprint = hex.EncodeToString(h.Sum(nil))
	return c
}
