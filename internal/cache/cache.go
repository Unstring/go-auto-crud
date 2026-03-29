package cache

import (
	"sync"
	"time"
)

// Cache is a simple in-memory TTL cache
type Cache interface {
	Get(key string) (string, bool)
	Set(key, value string, ttl int)
	Delete(key string)
	Clear()
}

// NoCache is a no-op cache
type NoCache struct{}

func (n *NoCache) Get(key string) (string, bool)      { return "", false }
func (n *NoCache) Set(key, value string, ttl int)     {}
func (n *NoCache) Delete(key string)                  {}
func (n *NoCache) Clear()                             {}

// MemoryCache is a thread-safe in-memory cache with TTL
type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]*cacheItem
}

type cacheItem struct {
	value   string
	expires time.Time
}

func NewMemoryCache() *MemoryCache {
	c := &MemoryCache{items: make(map[string]*cacheItem)}
	go c.janitor()
	return c
}

func (c *MemoryCache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	item, ok := c.items[key]
	if !ok || time.Now().After(item.expires) {
		return "", false
	}
	return item.value, true
}

func (c *MemoryCache) Set(key, value string, ttl int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = &cacheItem{
		value:   value,
		expires: time.Now().Add(time.Duration(ttl) * time.Second),
	}
}

func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

func (c *MemoryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]*cacheItem)
}

func (c *MemoryCache) janitor() {
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for k, v := range c.items {
			if now.After(v.expires) {
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}

func New(cacheType string) Cache {
	switch cacheType {
	case "Memory", "TempFile":
		return NewMemoryCache()
	default:
		return &NoCache{}
	}
}
