package controllers

import (
	"encoding/json"
	"sync"
	"time"
)

// Simple in-memory cache for frequently accessed data
type CacheItem struct {
	Data      interface{}
	ExpiresAt time.Time
}

type Cache struct {
	items map[string]CacheItem
	mutex sync.RWMutex
}

var (
	cache = &Cache{
		items: make(map[string]CacheItem),
	}
	cacheTTL = 5 * time.Minute // Default TTL
)

// Get retrieves an item from cache
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	item, exists := c.items[key]
	if !exists {
		return nil, false
	}
	
	if time.Now().After(item.ExpiresAt) {
		// Item expired, remove it
		delete(c.items, key)
		return nil, false
	}
	
	return item.Data, true
}

// Set stores an item in cache with TTL
func (c *Cache) Set(key string, data interface{}, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	c.items[key] = CacheItem{
		Data:      data,
		ExpiresAt: time.Now().Add(ttl),
	}
}

// Delete removes an item from cache
func (c *Cache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.items, key)
}

// Clear removes all items from cache
func (c *Cache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.items = make(map[string]CacheItem)
}

// Cleanup removes expired items (should be called periodically)
func (c *Cache) Cleanup() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	now := time.Now()
	for key, item := range c.items {
		if now.After(item.ExpiresAt) {
			delete(c.items, key)
		}
	}
}

// GetCachedJSON retrieves cached JSON data
func GetCachedJSON(key string) ([]byte, bool) {
	if data, exists := cache.Get(key); exists {
		if jsonData, ok := data.([]byte); ok {
			return jsonData, true
		}
	}
	return nil, false
}

// SetCachedJSON stores JSON data in cache
func SetCachedJSON(key string, data interface{}, ttl time.Duration) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	cache.Set(key, jsonData, ttl)
	return nil
}

// Start cache cleanup routine
func init() {
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		
		for range ticker.C {
			cache.Cleanup()
		}
	}()
}