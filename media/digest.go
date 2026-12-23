package media

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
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
	m, err := openManifest(p, kind, limits)
	if err != nil {
		return Digest{}, err
	}
	defer func() { _ = m.Close() }()

	pagesSum := sha256.New()
	var size int64
	for _, page := range m.pages {
		if err := ctx.Err(); err != nil {
			return Digest{}, err
		}
		rc, err := m.open(page)
		if err != nil {
			return Digest{}, err
		}
		h := sha256.New()
		n, err := io.Copy(h, io.LimitReader(rc, page.Size))
		_ = rc.Close()
		if err != nil {
			return Digest{}, err
		}
		size += n
		pagesSum.Write(h.Sum(nil))
	}

	d := Digest{PagesHash: hex.EncodeToString(pagesSum.Sum(nil)), Size: size, PageCount: len(m.pages)}
	if m.archive == nil {
		d.ContentHash = d.PagesHash
		return d, nil
	}

	d.ContentHash, d.Size, err = fileHash(ctx, m.archive)

	return d, err
}

func fileHash(ctx context.Context, f io.Reader) (string, int64, error) {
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
