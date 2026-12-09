// Package templatecache retains only private immutable decoded templates.
package templatecache

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"image"
	"sync"
)

type entry struct {
	key   [32]byte
	image *image.NRGBA
	bytes int
}
type Cache struct {
	mu                         sync.Mutex
	maxBytes, maxEntries, used int
	entries                    map[[32]byte]*list.Element
	lru                        list.List
	hits, misses               uint64
	epoch                      uint64
}

var Default = New(16<<20, 128)

func New(size, count int) *Cache {
	return &Cache{maxBytes: size, maxEntries: count, entries: make(map[[32]byte]*list.Element)}
}
func (c *Cache) Get(data []byte, decode func([]byte) *image.NRGBA) *image.NRGBA {
	key := sha256.Sum256(data)
	c.mu.Lock()
	if e := c.entries[key]; e != nil {
		c.lru.MoveToFront(e)
		c.hits++
		im := e.Value.(entry).image
		c.mu.Unlock()
		return im
	}
	c.misses++
	epoch := c.epoch
	c.mu.Unlock()
	// Decode and key the same owned snapshot; callers may reuse their input slice.
	owned := bytes.Clone(data)
	key = sha256.Sum256(owned)
	im := decode(owned)
	if im == nil {
		return nil
	}
	size := cap(im.Pix)
	if size <= 0 || size > c.maxBytes || c.maxEntries <= 0 {
		return im
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.entries[key]; e != nil {
		if epoch != c.epoch {
			return im
		}
		c.lru.MoveToFront(e)
		return e.Value.(entry).image
	}
	if epoch != c.epoch {
		return im
	}
	for c.used+size > c.maxBytes || len(c.entries) >= c.maxEntries {
		e := c.lru.Back()
		if e == nil {
			break
		}
		v := e.Value.(entry)
		c.used -= v.bytes
		delete(c.entries, v.key)
		c.lru.Remove(e)
	}
	c.entries[key] = c.lru.PushFront(entry{key, im, size})
	c.used += size
	return im
}
func (c *Cache) Stats() (uint64, uint64, int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses, c.used, len(c.entries)
}
func (c *Cache) Clear() {
	c.mu.Lock()
	c.epoch++
	clear(c.entries)
	c.lru.Init()
	c.used = 0
	c.mu.Unlock()
}
