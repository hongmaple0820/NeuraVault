package utils

import (
	"sync"
	"time"
)

// Cache 简单的内存缓存
type Cache struct {
	data sync.Map
}

// CacheItem 缓存项
type CacheItem struct {
	Value     interface{}
	ExpiresAt time.Time
}

// NewCache 创建缓存
func NewCache() *Cache {
	c := &Cache{}
	
	// 启动清理协程
	go c.cleanupLoop()
	
	return c
}

// Set 设置缓存
func (c *Cache) Set(key string, value interface{}, duration time.Duration) {
	c.data.Store(key, &CacheItem{
		Value:     value,
		ExpiresAt: time.Now().Add(duration),
	})
}

// Get 获取缓存
func (c *Cache) Get(key string) (interface{}, bool) {
	item, ok := c.data.Load(key)
	if !ok {
		return nil, false
	}
	
	cacheItem, ok := item.(*CacheItem)
	if !ok {
		return nil, false
	}
	
	// 检查是否过期
	if time.Now().After(cacheItem.ExpiresAt) {
		c.data.Delete(key)
		return nil, false
	}
	
	return cacheItem.Value, true
}

// Delete 删除缓存
func (c *Cache) Delete(key string) {
	c.data.Delete(key)
}

// Clear 清空缓存
func (c *Cache) Clear() {
	c.data = sync.Map{}
}

// cleanupLoop 定期清理过期缓存
func (c *Cache) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		c.data.Range(func(key, value interface{}) bool {
			k, ok := key.(string)
			if !ok {
				return true
			}
			
			item, ok := value.(*CacheItem)
			if !ok {
				return true
			}
			
			if time.Now().After(item.ExpiresAt) {
				c.data.Delete(k)
			}
			
			return true
		})
	}
}
