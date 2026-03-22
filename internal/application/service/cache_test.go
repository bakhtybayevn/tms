package service

import (
	"sync"
	"testing"
	"time"

	"github.com/bakhtybayevn/tms/internal/domain/shipment"
)

func TestShipmentCache_SetAndGet(t *testing.T) {
	cache := NewShipmentCache(1 * time.Second)

	s, _ := shipment.NewShipment("REF-1", "A", "B", "Driver", "+1", "DL", "U1", "truck", 100, 50)
	cache.Set(s)

	got := cache.Get(s.ID)
	if got == nil {
		t.Fatal("expected cached shipment, got nil")
	}
	if got.ID != s.ID {
		t.Errorf("expected ID %s, got %s", s.ID, got.ID)
	}
}

func TestShipmentCache_Expiry(t *testing.T) {
	cache := NewShipmentCache(50 * time.Millisecond)

	s, _ := shipment.NewShipment("REF-2", "A", "B", "Driver", "+1", "DL", "U1", "truck", 100, 50)
	cache.Set(s)

	time.Sleep(100 * time.Millisecond)

	if got := cache.Get(s.ID); got != nil {
		t.Error("expected nil after expiry, got cached value")
	}
}

func TestShipmentCache_Invalidate(t *testing.T) {
	cache := NewShipmentCache(5 * time.Second)

	s, _ := shipment.NewShipment("REF-3", "A", "B", "Driver", "+1", "DL", "U1", "truck", 100, 50)
	cache.Set(s)
	cache.Invalidate(s.ID)

	if got := cache.Get(s.ID); got != nil {
		t.Error("expected nil after invalidation")
	}
}

func TestShipmentCache_Miss(t *testing.T) {
	cache := NewShipmentCache(5 * time.Second)

	if got := cache.Get("nonexistent"); got != nil {
		t.Error("expected nil for cache miss")
	}
}

func TestShipmentCache_ConcurrentAccess(t *testing.T) {
	cache := NewShipmentCache(5 * time.Second)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, _ := shipment.NewShipment("REF", "A", "B", "D", "+1", "DL", "U1", "t", 100, 50)
			cache.Set(s)
			cache.Get(s.ID)
			cache.Invalidate(s.ID)
		}()
	}
	wg.Wait()
}
