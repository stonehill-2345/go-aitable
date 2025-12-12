package cache

import (
	"context"
	"sync"
	"time"
)

// MemoryCache 内存缓存实现
type MemoryCache struct {
	cache map[string]*cacheItem
	mu    sync.RWMutex
}

// cacheItem 缓存项
type cacheItem struct {
	value      string
	expiration time.Time
}

// NewMemoryCache 创建内存缓存实例
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		cache: make(map[string]*cacheItem),
	}
}

// Get 获取缓存值
func (c *MemoryCache) Get(ctx context.Context, key string) (string, error) {
	c.mu.RLock()
	item, ok := c.cache[key]
	c.mu.RUnlock()

	if !ok {
		return "", nil
	}

	// 过期判断
	if time.Now().After(item.expiration) {
		// 过期后再加写锁，双检
		c.mu.Lock()
		if item2, ok2 := c.cache[key]; ok2 && time.Now().After(item2.expiration) {
			delete(c.cache, key)
		}
		c.mu.Unlock()
		return "", nil
	}

	return item.value, nil
}

// Set 设置缓存值
func (c *MemoryCache) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[key] = &cacheItem{
		value:      value,
		expiration: time.Now().Add(expiration),
	}

	return nil
}

// Delete 删除缓存值
func (c *MemoryCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.cache, key)
	return nil
}
