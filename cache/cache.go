package cache

import (
	"sync"
	"time"
)

type Cache struct {
	items map[string]Item
	mu    sync.RWMutex
}

type Item struct {
	Value      string
	Expiration int64
}

func New() *Cache {
	c := &Cache{
		items: make(map[string]Item),
	}
	go c.startEvictor()
	return c
}

func (c *Cache) Set(key string, value string, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var exp int64
	if duration > 0 {
		exp = time.Now().Add(duration).UnixNano()
	}

	c.items[key] = Item{
		Value:      value,
		Expiration: exp,
	}
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return "", false
	}

	if item.Expiration > 0 && time.Now().UnixNano() > item.Expiration {
		return "", false
	}

	return item.Value, true
}

func (c *Cache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.items[key]; exists {
		delete(c.items, key)
		return true
	}
	return false
}

func (c *Cache) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	keys := make([]string, 0, len(c.items))
	now := time.Now().UnixNano()
	for k, item := range c.items {
		if item.Expiration == 0 || now <= item.Expiration {
			keys = append(keys, k)
		}
	}
	return keys
}

func (c *Cache) startEvictor() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		c.mu.Lock()
		now := time.Now().UnixNano()
		for k, item := range c.items {
			if item.Expiration > 0 && now > item.Expiration {
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}
