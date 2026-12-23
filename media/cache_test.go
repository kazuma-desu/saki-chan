package media

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"
)

func TestManifestCacheEvictsOldest(t *testing.T) {
	var cache manifestCache
	for i := 0; i <= len(cache.entries); i++ {
		cache.order(strconv.Itoa(i), []Page{{Name: "10.jpg"}, {Name: "2.jpg"}})
	}
	if cache.lookup("0").sorted != nil || !slices.Equal(pageNames(cache.lookup("1").sorted), []string{"2.jpg", "10.jpg"}) {
		t.Fatal("expected only the oldest manifest to be evicted")
	}
}

func TestDirectoryManifestTracksInPlaceGrowth(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "2.png")
	writeFile(t, p, []byte("a"))
	writeFile(t, filepath.Join(dir, "10.png"), []byte("b"))
	if _, err := Pages(dir, KindDirectory, DefaultLimits); err != nil {
		t.Fatal(err)
	}
	writeFile(t, p, []byte("longer"))
	d, err := Hash(t.Context(), dir, KindDirectory, DefaultLimits)
	if err != nil || d.Size != 7 {
		t.Fatalf("digest = %+v, err = %v", d, err)
	}
}

func TestReaderTracksArchiveReplacement(t *testing.T) {
	p := writeZip(t, []zipEntry{{name: "1.png"}, {name: "2.png"}})
	if _, err := Pages(p, KindArchive, DefaultLimits); err != nil {
		t.Fatal(err)
	}
	replacement := writeZip(t, []zipEntry{{name: "3.png"}, {name: "2.png"}})
	if err := os.Rename(replacement, p); err != nil {
		t.Fatal(err)
	}
	rc, page, err := OpenPage(p, KindArchive, 0, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	if page.Name != "2.png" {
		t.Fatalf("first page = %q, want 2.png", page.Name)
	}
}

func TestConcurrentManifestsIsolateCallersAndLimits(t *testing.T) {
	p := writeZip(t, []zipEntry{{name: "10.png"}, {name: "2.png"}, {name: "notes.txt"}})
	strict := DefaultLimits
	strict.MaxEntries = 2
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			pages, err := Pages(p, KindArchive, DefaultLimits)
			if err != nil || !slices.Equal(pageNames(pages), []string{"2.png", "10.png"}) {
				t.Errorf("pages = %v, err = %v", pages, err)
				return
			}
			pages[0].Name = "mutated"
			if _, err := Pages(p, KindArchive, strict); !errors.Is(err, ErrUnsafeArchive) {
				t.Errorf("strict limits: %v, want unsafe archive", err)
			}
		})
	}
	wg.Wait()
}

func TestDuplicateEntriesRejectedAfterSameSizeRewrite(t *testing.T) {
	entries := []zipEntry{{name: "1.png", body: []byte("first")}, {name: "2.png", body: []byte("second")}}
	p := writeZip(t, entries)
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Pages(p, KindArchive, DefaultLimits); err != nil {
		t.Fatal(err)
	}
	entries[1].name = "1.png"
	data, err := os.ReadFile(writeZip(t, entries))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, p, data)
	if err := os.Chtimes(p, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}

	if _, err := Pages(p, KindArchive, DefaultLimits); !errors.Is(err, ErrUnsafeArchive) {
		t.Errorf("Pages: %v, want unsafe archive", err)
	}
	rc, _, err := OpenPage(p, KindArchive, 0, DefaultLimits)
	if rc != nil {
		_ = rc.Close()
	}
	if !errors.Is(err, ErrUnsafeArchive) {
		t.Errorf("OpenPage: %v, want unsafe archive", err)
	}
	if _, err := Hash(t.Context(), p, KindArchive, DefaultLimits); !errors.Is(err, ErrUnsafeArchive) {
		t.Errorf("Hash: %v, want unsafe archive", err)
	}
}
