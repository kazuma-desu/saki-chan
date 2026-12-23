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
	m, err := openManifest(p, kind, limits)
	if err != nil {
		return nil, err
	}
	defer func() { _ = m.Close() }()
	return m.pages, nil
}

// OpenPage streams one page without extracting anything to disk; the reader is
// capped at the manifest size so a lying archive header cannot inflate it.
func OpenPage(p string, kind Kind, index int, limits Limits) (io.ReadCloser, Page, error) {
	m, err := openManifest(p, kind, limits)
	if err != nil {
		return nil, Page{}, err
	}
	if index < 0 || index >= len(m.pages) {
		_ = m.Close()
		return nil, Page{}, ErrPageNotFound
	}
	page := m.pages[index]
	rc, err := m.open(page)
	if err != nil {
		_ = m.Close()
		return nil, Page{}, err
	}
	return limitedReadCloser(rc, closers{rc, m}, page.Size), page, nil
}

func directoryPages(root *os.Root, limits Limits) ([]Page, error) {
	dir := root.Name()
	entries, err := fs.ReadDir(root.FS(), ".")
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

	return manifests.order(dir, pages), nil
}

// Keep the validated ZIP and its entries together for one operation. Reopening
// by path could select a different archive after a concurrent replacement.
type manifest struct {
	path    string
	pages   []Page
	archive *os.File
	root    *os.Root
	entries map[string]*zip.File
}

func (m *manifest) Close() error {
	if m.archive != nil {
		return m.archive.Close()
	}
	if m.root != nil {
		return m.root.Close()
	}
	return nil
}

func (m *manifest) open(page Page) (io.ReadCloser, error) {
	if m.archive == nil {
		name := filepath.Base(page.Name)
		if name != page.Name || name == "." || name == ".." || name == "" || filepath.IsAbs(name) {
			return nil, fs.ErrInvalid
		}
		info, err := m.root.Lstat(name)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fs.ErrInvalid
		}
		f, err := m.root.Open(name)
		if err != nil {
			return nil, err
		}
		opened, err := f.Stat()
		if err != nil || !os.SameFile(info, opened) {
			_ = f.Close()
			return nil, fs.ErrInvalid
		}
		return f, nil
	}
	return m.entries[page.Name].Open()
}

func openManifest(p string, kind Kind, limits Limits) (*manifest, error) {
	m := &manifest{path: p}
	if kind != KindArchive {
		root, err := os.OpenRoot(p)
		if err != nil {
			return nil, err
		}
		m.root = root
		m.pages, err = directoryPages(root, limits)
		if err != nil {
			_ = m.Close()
			return nil, err
		}
		return m, nil
	}
	f, err := openRegular(p)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsafeArchive, err)
	}
	m.archive = f
	if err := m.readArchive(limits); err != nil {
		_ = f.Close()
		return nil, err
	}
	return m, nil
}

func (m *manifest) readArchive(limits Limits) error {
	info, err := m.archive.Stat()
	if err != nil {
		return err
	}
	z, err := zip.NewReader(m.archive, info.Size())
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnsafeArchive, err)
	}

	if len(z.File) > limits.MaxEntries {
		return fmt.Errorf("%w: %d entries exceeds limit %d", ErrUnsafeArchive, len(z.File), limits.MaxEntries)
	}

	m.entries = make(map[string]*zip.File, len(z.File))
	var pages []Page
	var total uint64
	for _, f := range z.File {
		if err := checkEntry(f, limits); err != nil {
			return err
		}
		if _, exists := m.entries[f.Name]; exists {
			return fmt.Errorf("%w: duplicate entry %q", ErrUnsafeArchive, f.Name)
		}
		m.entries[f.Name] = f
		if f.FileInfo().IsDir() || !IsImage(f.Name) || strings.HasPrefix(path.Base(f.Name), ".") || strings.HasPrefix(f.Name, "__MACOSX/") {
			continue
		}
		total += f.UncompressedSize64
		if total > uint64(limits.MaxTotalSize) { // #nosec G115 -- limits are validated non-negative at construction
			return fmt.Errorf("%w: total size exceeds %d bytes", ErrUnsafeArchive, limits.MaxTotalSize)
		}
		pages = append(pages, Page{Name: f.Name, Size: int64(f.UncompressedSize64)}) // #nosec G115 -- entry size already checked against MaxEntrySize
	}

	m.pages = manifests.order(m.path, pages)
	return nil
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
	case f.UncompressedSize64 > uint64(limits.MaxEntrySize): // #nosec G115 -- limits are validated non-negative at construction
		return fmt.Errorf("%w: entry %q exceeds %d bytes", ErrUnsafeArchive, f.Name, limits.MaxEntrySize)
	case f.CompressedSize64 > 0 && f.UncompressedSize64/f.CompressedSize64 > uint64(limits.MaxRatio): // #nosec G115 -- limits are validated non-negative at construction
		return fmt.Errorf("%w: entry %q has a suspicious compression ratio", ErrUnsafeArchive, f.Name)
	}

	return nil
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

	return os.Open(p) // #nosec G304 -- caller-supplied library path, already Lstat-checked as a regular file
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
