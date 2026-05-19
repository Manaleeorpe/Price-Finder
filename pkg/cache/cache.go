package cache

import (
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

type CacheEntry struct {
	Data      []byte
	CreatedAt time.Time
}

type CacheStats struct {
	Hits    int64   `json:"hits"`
	Misses  int64   `json:"misses"`
	Size    int     `json:"size"`
	MaxSize int     `json:"max_size"`
	HitRate float64 `json:"hit_rate"`
	TTL     string  `json:"ttl"`
}

type ScraperCache struct {
	mu      sync.RWMutex
	entries map[string]CacheEntry //hashmap
	maxSize int
	ttl     time.Duration
	hits    int64
	misses  int64
}

func NewCache(maxSize int, ttl time.Duration) *ScraperCache {
	return &ScraperCache{
		entries: make(map[string]CacheEntry),
		maxSize: maxSize,
		ttl:     ttl,
	}
}

func NewCacheFromEnv() *ScraperCache {
	ttl := 60 * time.Minute
	if v := os.Getenv("CACHE_TTL_MINUTES"); v != "" {
		if mins, err := strconv.Atoi(v); err == nil && mins > 0 {
			ttl = time.Duration(mins) * time.Minute
		}
	}
	maxSize := 1000
	if v := os.Getenv("CACHE_MAX_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxSize = n
		}
	}
	return NewCache(maxSize, ttl)
}

func (c *ScraperCache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	entry, ok := c.entries[key]
	expired := ok && time.Since(entry.CreatedAt) > c.ttl
	c.mu.RUnlock()

	if !ok || expired {
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	atomic.AddInt64(&c.hits, 1)
	return entry.Data, true
}

func (c *ScraperCache) Set(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.entries[key]; !exists && len(c.entries) >= c.maxSize {
		c.evictOldest()
	}

	c.entries[key] = CacheEntry{
		Data:      data,
		CreatedAt: time.Now(),
	}
}

// evictOldest scans for the entry with the oldest CreatedAt and deletes it.
// Must be called under write lock.
func (c *ScraperCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time

	for k, v := range c.entries {
		if oldestKey == "" || v.CreatedAt.Before(oldestTime) {
			oldestKey = k
			oldestTime = v.CreatedAt
		}
	}

	if oldestKey != "" {
		delete(c.entries, oldestKey)
	}
}

func (c *ScraperCache) HitRate() float64 {
	hits := atomic.LoadInt64(&c.hits)
	misses := atomic.LoadInt64(&c.misses)
	total := hits + misses
	if total == 0 {
		return 0
	}
	return float64(hits) / float64(total)
}

func (c *ScraperCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

func (c *ScraperCache) Stats() CacheStats {
	hits := atomic.LoadInt64(&c.hits)
	misses := atomic.LoadInt64(&c.misses)
	total := hits + misses
	hitRate := 0.0
	if total > 0 {
		hitRate = float64(hits) / float64(total)
	}
	return CacheStats{
		Hits:    hits,
		Misses:  misses,
		Size:    c.Size(),
		MaxSize: c.maxSize,
		HitRate: hitRate,
		TTL:     c.ttl.String(),
	}
}
