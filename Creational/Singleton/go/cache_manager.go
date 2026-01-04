package main

import (
	"fmt"
	"sync"
	"time"
)

// CacheItem represents a cache item with expiry
type CacheItem struct {
	Value  interface{}
	Expiry int64 // Unix timestamp in milliseconds
}

/**
 * Cache Manager (Singleton)
 * 
 * Real-world use case: Application-level caching
 * Ensures a single cache instance is shared across the application
 * Used in libraries like go-cache, bigcache, groupcache
 */
type CacheManager struct {
	cache      map[string]*CacheItem
	defaultTTL int64 // Default TTL in milliseconds
	mu         sync.RWMutex // For thread safety
}

var (
	cacheInstance *CacheManager
	cacheOnce     sync.Once // Ensures thread-safe initialization
)

// GetCacheInstance returns the singleton cache instance
func GetCacheInstance() *CacheManager {
	cacheOnce.Do(func() {
		cacheInstance = &CacheManager{
			cache:      make(map[string]*CacheItem),
			defaultTTL: 3600000, // 1 hour in milliseconds
		}
		fmt.Println("[CacheManager] Instance created")
		// Start cleanup goroutine
		go cacheInstance.startCleanupInterval()
	})
	return cacheInstance
}

// Set sets a value in cache
func (c *CacheManager) Set(key string, value interface{}, ttl ...int64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var expiry int64
	if len(ttl) > 0 && ttl[0] > 0 {
		expiry = time.Now().UnixMilli() + ttl[0]
	} else {
		expiry = time.Now().UnixMilli() + c.defaultTTL
	}

	c.cache[key] = &CacheItem{
		Value:  value,
		Expiry: expiry,
	}

	ttlValue := c.defaultTTL
	if len(ttl) > 0 && ttl[0] > 0 {
		ttlValue = ttl[0]
	}
	fmt.Printf("[CacheManager] Set key: %s (expires in %dms)\n", key, ttlValue)
}

// Get gets a value from cache
func (c *CacheManager) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	item, exists := c.cache[key]
	c.mu.RUnlock()

	if !exists {
		fmt.Printf("[CacheManager] Cache miss: %s\n", key)
		return nil, false
	}

	// Check if expired
	now := time.Now().UnixMilli()
	if now > item.Expiry {
		c.mu.Lock()
		delete(c.cache, key)
		c.mu.Unlock()
		fmt.Printf("[CacheManager] Cache expired: %s\n", key)
		return nil, false
	}

	fmt.Printf("[CacheManager] Cache hit: %s\n", key)
	return item.Value, true
}

// Has checks if key exists in cache
func (c *CacheManager) Has(key string) bool {
	c.mu.RLock()
	item, exists := c.cache[key]
	c.mu.RUnlock()

	if !exists {
		return false
	}

	// Check if expired
	now := time.Now().UnixMilli()
	if now > item.Expiry {
		c.mu.Lock()
		delete(c.cache, key)
		c.mu.Unlock()
		return false
	}

	return true
}

// Delete deletes a key from cache
func (c *CacheManager) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, exists := c.cache[key]
	if exists {
		delete(c.cache, key)
		fmt.Printf("[CacheManager] Deleted key: %s\n", key)
	}
	return exists
}

// Clear clears all cache
func (c *CacheManager) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string]*CacheItem)
	fmt.Println("[CacheManager] Cache cleared")
}

// Size returns the cache size
func (c *CacheManager) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.cache)
}

// Keys returns all cache keys
func (c *CacheManager) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	keys := make([]string, 0, len(c.cache))
	for k := range c.cache {
		keys = append(keys, k)
	}
	return keys
}

// SetDefaultTTL sets the default TTL
func (c *CacheManager) SetDefaultTTL(ttl int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.defaultTTL = ttl
	fmt.Printf("[CacheManager] Default TTL set to: %dms\n", ttl)
}

// startCleanupInterval starts a goroutine to clean up expired entries
func (c *CacheManager) startCleanupInterval() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now().UnixMilli()
		cleaned := 0
		for key, item := range c.cache {
			if now > item.Expiry {
				delete(c.cache, key)
				cleaned++
			}
		}
		c.mu.Unlock()

		if cleaned > 0 {
			fmt.Printf("[CacheManager] Cleaned up %d expired entries\n", cleaned)
		}
	}
}

