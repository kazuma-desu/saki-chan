package media

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

type Kind string

const (
	KindDirectory Kind = "directory"
	KindArchive   Kind = "archive"
)

type Page struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
}

type Limits struct {
	MaxEntries   int
	MaxEntrySize int64
	MaxTotalSize int64
	MaxRatio     int64
}

var DefaultLimits = Limits{
	MaxEntries:   5000,
	MaxEntrySize: 64 << 20,
	MaxTotalSize: 4 << 30,
	MaxRatio:     100,
}

var ErrUnsafeArchive = errors.New("unsafe archive")

var ErrPageNotFound = errors.New("page not found")

var imageExts = []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".avif"}

var archiveExts = []string{".zip", ".cbz", ".rar", ".cbr", ".7z", ".cb7", ".tar", ".cbt", ".gz", ".tgz", ".bz2", ".xz", ".zst"}

func IsImage(name string) bool {
	return slices.Contains(imageExts, strings.ToLower(filepath.Ext(name)))
}

// Only ZIP containers are readable; other archive types are still recognised so nested ones can be refused...
func IsArchive(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".zip" || ext == ".cbz"
}

func isAnyArchive(name string) bool {
	return slices.Contains(archiveExts, strings.ToLower(filepath.Ext(name)))
}

func ContentType(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".avif":
		return "image/avif"
	default:
		return "application/octet-stream"
	}
}

func Pages(p string, kind Kind, limits Limits) ([]Page, error) {
	if kind == KindArchive {
		return archivePages(p, limits)
	}

	return directoryPages(p, limits)
}

// OpenPage streams one page without extracting anything to disk; the reader is
// capped at the manifest size so a lying archive header cannot inflate it.
func OpenPage(p string, kind Kind, index int, limits Limits) (io.ReadCloser, Page, error) {
	pages, err := Pages(p, kind, limits)
	if err != nil {
		return nil, Page{}, err
	}
	if index < 0 || index >= len(pages) {
		return nil, Page{}, ErrPageNotFound
	}
	page := pages[index]

	if kind == KindDirectory {
		f, err := openRegular(filepath.Join(p, page.Name))
		if err != nil {
			return nil, Page{}, err
		}
		return limitedReadCloser(f, f, page.Size), page, nil
	}

	z, err := openZip(p)
	if err != nil {
		return nil, Page{}, err
	}
	for _, f := range z.File {
		if f.Name != page.Name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			z.Close()
			return nil, Page{}, err
		}
		return limitedReadCloser(rc, closers{rc, z}, page.Size), page, nil
	}
	z.Close()

	return nil, Page{}, ErrPageNotFound
}

func directoryPages(dir string, limits Limits) ([]Page, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var pages []Page
	var total int64
	for _, e := range entries {
		if !e.Type().IsRegular() || !IsImage(e.Name()) || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		if info.Size() > limits.MaxEntrySize {
			return nil, fmt.Errorf("%s: page %q exceeds %d bytes", dir, e.Name(), limits.MaxEntrySize)
		}
		total += info.Size()
		pages = append(pages, Page{Name: e.Name(), Size: info.Size()})
	}
	if len(pages) > limits.MaxEntries || total > limits.MaxTotalSize {
		return nil, fmt.Errorf("%s: too many or too large pages", dir)
	}

	return ordered(pages), nil
}

func archivePages(p string, limits Limits) ([]Page, error) {
	z, err := openZip(p)
	if err != nil {
		return nil, err
	}
	defer z.Close()

	if len(z.File) > limits.MaxEntries {
		return nil, fmt.Errorf("%w: %d entries exceeds limit %d", ErrUnsafeArchive, len(z.File), limits.MaxEntries)
	}

	var pages []Page
	var total uint64
	for _, f := range z.File {
		if err := checkEntry(f, limits); err != nil {
			return nil, err
		}
		if f.FileInfo().IsDir() || !IsImage(f.Name) || strings.HasPrefix(path.Base(f.Name), ".") || strings.HasPrefix(f.Name, "__MACOSX/") {
			continue
		}
		total += f.UncompressedSize64
		if total > uint64(limits.MaxTotalSize) {
			return nil, fmt.Errorf("%w: total size exceeds %d bytes", ErrUnsafeArchive, limits.MaxTotalSize)
		}
		pages = append(pages, Page{Name: f.Name, Size: int64(f.UncompressedSize64)})
	}

	return ordered(pages), nil
}

func checkEntry(f *zip.File, limits Limits) error {
	name := strings.TrimSuffix(f.Name, "/")
	switch {
	case name == "" || strings.Contains(f.Name, "\\") || !fs.ValidPath(name):
		return fmt.Errorf("%w: entry %q escapes the archive", ErrUnsafeArchive, f.Name)
	case f.Mode()&fs.ModeSymlink != 0:
		return fmt.Errorf("%w: entry %q is a symlink", ErrUnsafeArchive, f.Name)
	case f.Flags&0x1 != 0:
		return fmt.Errorf("%w: entry %q is encrypted", ErrUnsafeArchive, f.Name)
	case !f.FileInfo().IsDir() && isAnyArchive(f.Name):
		return fmt.Errorf("%w: entry %q is a nested archive", ErrUnsafeArchive, f.Name)
	case f.UncompressedSize64 > uint64(limits.MaxEntrySize):
		return fmt.Errorf("%w: entry %q exceeds %d bytes", ErrUnsafeArchive, f.Name, limits.MaxEntrySize)
	case f.CompressedSize64 > 0 && f.UncompressedSize64/f.CompressedSize64 > uint64(limits.MaxRatio):
		return fmt.Errorf("%w: entry %q has a suspicious compression ratio", ErrUnsafeArchive, f.Name)
	}

	return nil
}

func openZip(p string) (*zip.ReadCloser, error) {
	z, err := zip.OpenReader(p)
	if err != nil {
		if z != nil {
			z.Close()
		}
		return nil, fmt.Errorf("%w: %v", ErrUnsafeArchive, err)
	}

	return z, nil
}

func ordered(pages []Page) []Page {
	slices.SortFunc(pages, func(a, b Page) int {
		switch {
		case NaturalLess(a.Name, b.Name):
			return -1
		case NaturalLess(b.Name, a.Name):
			return 1
		}
		return 0
	})
	for i := range pages {
		pages[i].Index = i
	}

	return pages
}

func openRegular(p string) (*os.File, error) {
	info, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", p)
	}

	return os.Open(p)
}

type closers []io.Closer

func (c closers) Close() error {
	var errs []error
	for _, cl := range c {
		errs = append(errs, cl.Close())
	}

	return errors.Join(errs...)
}

type limitedRC struct {
	io.Reader
	io.Closer
}

func limitedReadCloser(r io.Reader, c io.Closer, size int64) io.ReadCloser {
	return limitedRC{Reader: io.LimitReader(r, size), Closer: c}
}
