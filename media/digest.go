package media

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"path/filepath"
)

// ContentHash identifies the exact release (file bytes for archives); PagesHash
// identifies the page images regardless of container, which is what groups a
// repacked CBZ with the folder it came from as a near-identical duplicate...
type Digest struct {
	ContentHash string
	PagesHash   string
	Size        int64
	PageCount   int
}

func Hash(ctx context.Context, p string, kind Kind, limits Limits) (Digest, error) {
	pages, err := Pages(p, kind, limits)
	if err != nil {
		return Digest{}, err
	}

	pagesSum := sha256.New()
	var size int64
	err = eachPage(p, kind, pages, func(r io.Reader) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		h := sha256.New()
		n, err := io.Copy(h, r)
		if err != nil {
			return err
		}
		size += n
		pagesSum.Write(h.Sum(nil))
		return nil
	})
	if err != nil {
		return Digest{}, err
	}

	d := Digest{PagesHash: hex.EncodeToString(pagesSum.Sum(nil)), Size: size, PageCount: len(pages)}
	if kind == KindDirectory {
		d.ContentHash = d.PagesHash
		return d, nil
	}

	d.ContentHash, d.Size, err = fileHash(ctx, p)

	return d, err
}

func eachPage(p string, kind Kind, pages []Page, fn func(io.Reader) error) error {
	if kind == KindDirectory {
		for _, page := range pages {
			f, err := openRegular(filepath.Join(p, page.Name))
			if err != nil {
				return err
			}
			err = fn(io.LimitReader(f, page.Size))
			f.Close()
			if err != nil {
				return err
			}
		}
		return nil
	}

	z, err := openZip(p)
	if err != nil {
		return err
	}
	defer z.Close()

	byName := make(map[string]*zip.File, len(z.File))
	for _, f := range z.File {
		byName[f.Name] = f
	}
	for _, page := range pages {
		rc, err := byName[page.Name].Open()
		if err != nil {
			return err
		}
		err = fn(io.LimitReader(rc, page.Size))
		rc.Close()
		if err != nil {
			return err
		}
	}

	return nil
}

func fileHash(ctx context.Context, p string) (string, int64, error) {
	f, err := openRegular(p)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.Copy(h, ctxReader{ctx, f})
	if err != nil {
		return "", 0, err
	}

	return hex.EncodeToString(h.Sum(nil)), n, nil
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}

	return c.r.Read(p)
}
