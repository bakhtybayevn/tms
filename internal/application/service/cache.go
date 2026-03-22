package service

import (
	"sync"
	"time"

	"github.com/bakhtybayevn/tms/internal/domain/shipment"
)

type cacheEntry struct {
	shipment  *shipment.Shipment
	expiresAt time.Time
}

// ShipmentCache provides a thread-safe in-memory cache for shipments.
type ShipmentCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	ttl     time.Duration
}

// NewShipmentCache creates a new cache with the given TTL.
func NewShipmentCache(ttl time.Duration) *ShipmentCache {
	c := &ShipmentCache{
		entries: make(map[string]cacheEntry),
		ttl:     ttl,
	}
	go c.cleanup()
	return c
}

// Get retrieves a shipment from the cache. Returns nil if not found or expired.
func (c *ShipmentCache) Get(id string) *shipment.Shipment {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.entries[id]
	if !ok || time.Now().After(entry.expiresAt) {
		return nil
	}
	return entry.shipment
}

// Set stores a shipment in the cache.
func (c *ShipmentCache) Set(s *shipment.Shipment) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[s.ID] = cacheEntry{
		shipment:  s,
		expiresAt: time.Now().Add(c.ttl),
	}
}

// Invalidate removes a shipment from the cache.
func (c *ShipmentCache) Invalidate(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.entries, id)
}

func (c *ShipmentCache) cleanup() {
	ticker := time.NewTicker(c.ttl)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for id, entry := range c.entries {
			if now.After(entry.expiresAt) {
				delete(c.entries, id)
			}
		}
		c.mu.Unlock()
	}
}
