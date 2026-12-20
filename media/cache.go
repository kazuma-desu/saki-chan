package media

import (
	"slices"
	"sync"
)

type cachedManifest struct {
	path   string
	input  []Page
	sorted []Page
}

type manifestCache struct {
	mu      sync.Mutex
	entries [32]cachedManifest
	next    int
}

var manifests manifestCache

// Always validate the current source and limits first. Directory mtimes miss
// in-place edits, and a replacement ZIP can retain both size and mtime.
func (c *manifestCache) order(path string, pages []Page) []Page {
	if len(pages) < 2 || len(pages) > 5000 {
		return ordered(pages)
	}
	// Long ZIP names must not turn a small cache into gigabytes of metadata.
	budget := 512 << 10
	for _, page := range pages {
		budget -= len(page.Name)
		if budget < 0 {
			return ordered(pages)
		}
	}

	entry := c.lookup(path)
	if slices.Equal(entry.input, pages) {
		return slices.Clone(entry.sorted)
	}

	input := slices.Clone(pages)
	sorted := ordered(pages)
	c.store(cachedManifest{path: path, input: input, sorted: slices.Clone(sorted)})
	return sorted
}

func (c *manifestCache) lookup(path string) cachedManifest {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, entry := range c.entries {
		if entry.path == path {
			return entry
		}
	}
	return cachedManifest{}
}

func (c *manifestCache) store(entry cachedManifest) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.entries {
		if c.entries[i].path == entry.path {
			c.entries[i] = entry
			return
		}
	}
	c.entries[c.next] = entry
	c.next = (c.next + 1) % len(c.entries)
}
