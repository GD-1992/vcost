package utils

import (
	"sync"
	"time"
)

// CacheItem 缓存项

type CacheItem struct {
	Value      interface{}
	ExpireTime time.Time
}

// Cache 简单的内存缓存实现
type Cache struct {
	items map[string]*CacheItem
	mutex sync.RWMutex
}

// NewCache 创建新的缓存实例
func NewCache() *Cache {
	cache := &Cache{
		items: make(map[string]*CacheItem),
	}

	// 启动定期清理过期缓存的 goroutine
	go cache.cleanupExpired()

	return cache
}

// Set 设置缓存
// key: 缓存键
// value: 缓存值
// expiration: 过期时间
func (c *Cache) Set(key string, value interface{}, expiration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.items[key] = &CacheItem{
		Value:      value,
		ExpireTime: time.Now().Add(expiration),
	}
}

// Get 获取缓存
// key: 缓存键
// return: 缓存值, 是否存在
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return nil, false
	}

	// 检查是否过期
	if time.Now().After(item.ExpireTime) {
		return nil, false
	}

	return item.Value, true
}

// Delete 删除缓存
// key: 缓存键
func (c *Cache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.items, key)
}

// Clear 清空所有缓存
func (c *Cache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.items = make(map[string]*CacheItem)
}

// cleanupExpired 定期清理过期缓存
func (c *Cache) cleanupExpired() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		<-ticker.C

		c.mutex.Lock()
		now := time.Now()

		for key, item := range c.items {
			if now.After(item.ExpireTime) {
				delete(c.items, key)
			}
		}

		c.mutex.Unlock()
	}
}

// 全局缓存实例
var GlobalCache = NewCache()
