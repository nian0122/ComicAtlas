// Package ttlmap 提供带过期时间、容量上限与并发保护的通用内存缓存。
package ttlmap

import (
	"sync"
	"time"
)

// Cache 是并发安全的键值短时缓存；零值不可直接使用，应由 New 创建。
type Cache[K comparable, V any] struct {
	mu         sync.Mutex
	entries    map[K]entry[V]
	ttl        time.Duration
	maxEntries int
	now        func() time.Time
}

type entry[V any] struct {
	value   V
	expires time.Time
}

// New 创建缓存；now 为空时使用系统时间。
func New[K comparable, V any](ttl time.Duration, maxEntries int, now func() time.Time) *Cache[K, V] {
	if now == nil {
		now = time.Now
	}
	if maxEntries < 1 {
		maxEntries = 1
	}
	return &Cache[K, V]{
		entries: make(map[K]entry[V]), ttl: ttl, maxEntries: maxEntries, now: now,
	}
}

// Get 返回未过期的缓存值。
func (cache *Cache[K, V]) Get(key K) (V, bool) {
	var zero V
	cache.mu.Lock()
	defer cache.mu.Unlock()
	stored, exists := cache.entries[key]
	if !exists {
		return zero, false
	}
	if !cache.now().Before(stored.expires) {
		delete(cache.entries, key)
		return zero, false
	}
	return stored.value, true
}

// Set 写入或覆盖缓存值。
func (cache *Cache[K, V]) Set(key K, value V) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	now := cache.now()
	if _, exists := cache.entries[key]; !exists {
		if len(cache.entries) >= cache.maxEntries {
			cache.purgeExpiredLocked(now)
		}
		if len(cache.entries) >= cache.maxEntries {
			cache.evictEarliestLocked()
		}
	}
	cache.entries[key] = entry[V]{value: value, expires: now.Add(cache.ttl)}
}

// Delete 删除指定键。
func (cache *Cache[K, V]) Delete(key K) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	delete(cache.entries, key)
}

func (cache *Cache[K, V]) purgeExpiredLocked(now time.Time) {
	for key, stored := range cache.entries {
		if !now.Before(stored.expires) {
			delete(cache.entries, key)
		}
	}
}

func (cache *Cache[K, V]) evictEarliestLocked() {
	var earliestKey K
	var earliest time.Time
	found := false
	for key, stored := range cache.entries {
		if !found || stored.expires.Before(earliest) {
			earliestKey, earliest, found = key, stored.expires, true
		}
	}
	if found {
		delete(cache.entries, earliestKey)
	}
}
