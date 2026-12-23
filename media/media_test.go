package media

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNaturalLessOrdersNumbersByValue(t *testing.T) {
	names := []string{"p10.jpg", "P2.jpg", "p1.jpg", "p01.jpg", "cover.jpg", "p100.jpg"}
	slices.SortFunc(names, func(a, b string) int {
		if NaturalLess(a, b) {
			return -1
		}
		if NaturalLess(b, a) {
			return 1
		}
		return 0
	})

	want := []string{"cover.jpg", "p01.jpg", "p1.jpg", "P2.jpg", "p10.jpg", "p100.jpg"}
	if !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
}

func TestDirectoryPagesAreNaturallySortedAndSkipNonImages(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"10.png", "2.png", "1.png", "notes.txt", ".hidden.png"} {
		writeFile(t, filepath.Join(dir, name), []byte(name))
	}
	if err := os.Symlink(filepath.Join(dir, "1.png"), filepath.Join(dir, "3.png")); err != nil {
		t.Fatal(err)
	}

	pages, err := Pages(dir, KindDirectory, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}

	if got := pageNames(pages); !slices.Equal(got, []string{"1.png", "2.png", "10.png"}) {
		t.Fatalf("pages = %v", got)
	}
	if pages[2].Index != 2 {
		t.Fatalf("index = %d", pages[2].Index)
	}
}

func TestDirectoryManifestRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "outside.png"), []byte("outside"))
	dir := filepath.Join(root, "pages")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	m, err := openManifest(dir, KindDirectory, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = m.Close() }()
	rc, err := m.open(Page{Name: "../outside.png"})
	if err == nil {
		_ = rc.Close()
		t.Fatal("opened a page outside the directory")
	}
	if !errors.Is(err, fs.ErrInvalid) {
		t.Fatal(err)
	}
}

func TestDirectoryManifestKeepsOriginalDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pages")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "1.png"), []byte("original"))
	m, err := openManifest(dir, KindDirectory, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = m.Close() }()
	if err := os.Rename(dir, dir+"-old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "1.png"), []byte("replacement"))
	rc, err := m.open(m.pages[0])
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	got, err := io.ReadAll(rc)
	if err != nil || string(got) != "original" {
		t.Fatalf("read %q, err = %v", got, err)
	}
}

func TestArchivePagesAreDeterministic(t *testing.T) {
	p := writeZip(t, []zipEntry{
		{name: "ch1/page10.jpg", body: []byte("ten")},
		{name: "ch1/page2.jpg", body: []byte("two")},
		{name: "ComicInfo.xml", body: []byte("<x/>")},
		{name: "__MACOSX/ch1/._page2.jpg", body: []byte("junk")},
	})

	first, err := Pages(p, KindArchive, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Pages(p, KindArchive, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}

	if got := pageNames(first); !slices.Equal(got, []string{"ch1/page2.jpg", "ch1/page10.jpg"}) {
		t.Fatalf("pages = %v", got)
	}
	if !slices.Equal(first, second) {
		t.Fatal("manifest is not deterministic")
	}
}

func TestUnsafeArchivesAreRejected(t *testing.T) {
	small := Limits{MaxEntries: 3, MaxEntrySize: 16, MaxTotalSize: 1 << 20, MaxRatio: 1000}

	cases := map[string]struct {
		entries []zipEntry
		limits  Limits
	}{
		"duplicate txt":  {entries: []zipEntry{{name: "notes.txt"}, {name: "notes.txt"}}},
		"traversal":      {entries: []zipEntry{{name: "../escape.jpg", body: []byte("x")}}},
		"absolute path":  {entries: []zipEntry{{name: "/etc/passwd.jpg", body: []byte("x")}}},
		"backslash":      {entries: []zipEntry{{name: "..\\escape.jpg", body: []byte("x")}}},
		"symlink":        {entries: []zipEntry{{name: "link.jpg", body: []byte("/etc/passwd"), mode: fs.ModeSymlink | 0o777}}},
		"nested archive": {entries: []zipEntry{{name: "inner.cbz", body: []byte("PK")}}},
		"nested rar":     {entries: []zipEntry{{name: "deep/inner.rar", body: []byte("Rar!")}}},
		"encrypted":      {entries: []zipEntry{{name: "1.jpg", body: []byte("x"), flags: 0x1}}},
		"oversized":      {entries: []zipEntry{{name: "1.jpg", body: bytes.Repeat([]byte("x"), 17)}}, limits: small},
		"too many":       {entries: []zipEntry{{name: "1.jpg"}, {name: "2.jpg"}, {name: "3.jpg"}, {name: "4.jpg"}}, limits: small},
		"bomb ratio":     {entries: []zipEntry{{name: "1.jpg", body: bytes.Repeat([]byte{0}, 1<<20), deflate: true}}},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			limits := tc.limits
			if limits == (Limits{}) {
				limits = DefaultLimits
			}
			p := writeZip(t, tc.entries)

			if _, err := Pages(p, KindArchive, limits); !errors.Is(err, ErrUnsafeArchive) {
				t.Fatalf("err = %v, want ErrUnsafeArchive", err)
			}
		})
	}
}

func TestOpenPageStreamsArchiveEntry(t *testing.T) {
	p := writeZip(t, []zipEntry{{name: "2.png", body: []byte("second")}, {name: "1.png", body: []byte("first")}})

	rc, page, err := OpenPage(p, KindArchive, 1, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}

	if page.Name != "2.png" || string(body) != "second" {
		t.Fatalf("page %q body %q", page.Name, body)
	}
	if _, _, err := OpenPage(p, KindArchive, 2, DefaultLimits); !errors.Is(err, ErrPageNotFound) {
		t.Fatalf("out of range err = %v", err)
	}
}

func TestDigestGroupsSamePagesAcrossContainers(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "1.png"), []byte("one"))
	writeFile(t, filepath.Join(dir, "2.png"), []byte("two"))
	archive := writeZip(t, []zipEntry{{name: "a/1.png", body: []byte("one")}, {name: "a/2.png", body: []byte("two")}})
	other := writeZip(t, []zipEntry{{name: "1.png", body: []byte("one")}, {name: "2.png", body: []byte("changed")}})

	ctx := context.Background()
	d1, err := Hash(ctx, dir, KindDirectory, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := Hash(ctx, archive, KindArchive, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	d3, err := Hash(ctx, other, KindArchive, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}

	if d1.PagesHash != d2.PagesHash {
		t.Fatal("same pages in a folder and a CBZ should share a pages hash")
	}
	if d1.ContentHash == d2.ContentHash {
		t.Fatal("different containers should not share a content hash")
	}
	if d2.PagesHash == d3.PagesHash {
		t.Fatal("different pages should not share a pages hash")
	}
	if d2.PageCount != 2 || d1.Size != 6 {
		t.Fatalf("count %d size %d", d2.PageCount, d1.Size)
	}
}

func TestHashStopsWhenCancelled(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "1.png"), []byte("one"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := Hash(ctx, dir, KindDirectory, DefaultLimits); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

type zipEntry struct {
	name    string
	body    []byte
	mode    fs.FileMode
	flags   uint16
	deflate bool
}

func writeZip(t *testing.T, entries []zipEntry) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "test.cbz")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Store, Flags: e.flags}
		if e.deflate {
			h.Method = zip.Deflate
		}
		if e.mode != 0 {
			h.SetMode(e.mode)
		}
		ew, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ew.Write(e.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	return p
}

func writeFile(t *testing.T, p string, body []byte) {
	t.Helper()
	if err := os.WriteFile(p, body, 0o644); err != nil {
		t.Fatal(err)
	}
}

func pageNames(pages []Page) []string {
	var names []string
	for _, p := range pages {
		names = append(names, p.Name)
	}
	return names
}
