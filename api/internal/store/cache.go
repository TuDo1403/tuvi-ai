package store

import (
	"container/list"
	"sync"

	"tuvi/internal/core/chart"
)

// NatalCache is a bounded LRU cache for deterministic NatalChart rebuilds.
type NatalCache struct {
	mu       sync.Mutex
	capacity int
	items    map[string]*list.Element
	order    *list.List
}

type natalCacheEntry struct {
	key   string
	chart *chart.NatalChart
}

// NewNatalCache creates a cache that stores at most capacity charts. Capacity
// zero disables storage while preserving a usable no-op cache.
func NewNatalCache(capacity int) *NatalCache {
	if capacity < 0 {
		capacity = 0
	}
	return &NatalCache{
		capacity: capacity,
		items:    map[string]*list.Element{},
		order:    list.New(),
	}
}

// Get returns a cached chart and marks it as recently used.
func (c *NatalCache) Get(key string) (*chart.NatalChart, bool) {
	if c == nil || key == "" {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(elem)
	return elem.Value.(natalCacheEntry).chart, true
}

// Put stores a chart and returns whether it was retained by the cache.
func (c *NatalCache) Put(key string, nc *chart.NatalChart) bool {
	if c == nil || c.capacity == 0 || key == "" || nc == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.items[key]; ok {
		elem.Value = natalCacheEntry{key: key, chart: nc}
		c.order.MoveToFront(elem)
		return true
	}

	elem := c.order.PushFront(natalCacheEntry{key: key, chart: nc})
	c.items[key] = elem
	for len(c.items) > c.capacity {
		c.evictOldestLocked()
	}
	return true
}

func (c *NatalCache) evictOldestLocked() {
	elem := c.order.Back()
	if elem == nil {
		return
	}
	entry := elem.Value.(natalCacheEntry)
	delete(c.items, entry.key)
	c.order.Remove(elem)
}
