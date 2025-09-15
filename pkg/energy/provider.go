package energy

import (
	"context"
	"sync"
	"time"
)

// CarbonIntensity represents the carbon intensity data
type CarbonIntensity struct {
	Value     float64   `json:"value"`      // gCO2eq/kWh
	Timestamp time.Time `json:"timestamp"`
	Region    string    `json:"region"`
	Source    string    `json:"source"`
}

// Provider defines the interface for energy data providers
type Provider interface {
	// GetCarbonIntensity returns current carbon intensity for a region
	GetCarbonIntensity(ctx context.Context, region string) (*CarbonIntensity, error)
	
	// IsOptimalTime checks if current time is optimal based on threshold
	IsOptimalTime(ctx context.Context, region string, threshold float64) (bool, error)
	
	// GetRegions returns supported regions
	GetRegions(ctx context.Context) ([]string, error)
}

// CacheEntry represents an entry in the cache
type CacheEntry struct {
	Value      interface{}
	Expiration time.Time
}

// Cache provides a simple in-memory cache
type Cache struct {
	entries map[string]CacheEntry
	mutex   sync.RWMutex
}

// NewCache creates a new cache
func NewCache() *Cache {
	return &Cache{
		entries: make(map[string]CacheEntry),
	}
}

// Get retrieves a value from the cache
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	entry, exists := c.entries[key]
	if !exists {
		return nil, false
	}
	
	if time.Now().After(entry.Expiration) {
		return nil, false
	}
	
	return entry.Value, true
}

// Set adds a value to the cache with an expiration time
func (c *Cache) Set(key string, value interface{}, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	c.entries[key] = CacheEntry{
		Value:      value,
		Expiration: time.Now().Add(ttl),
	}
}

// Delete removes a value from the cache
func (c *Cache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	delete(c.entries, key)
}

// CachedProvider wraps a Provider with caching capabilities
type CachedProvider struct {
	provider Provider
	cache    *Cache
	ttl      time.Duration
}

// NewCachedProvider creates a new cached provider
func NewCachedProvider(provider Provider, ttl time.Duration) *CachedProvider {
	return &CachedProvider{
		provider: provider,
		cache:    NewCache(),
		ttl:      ttl,
	}
}

// GetCarbonIntensity returns carbon intensity with caching
func (cp *CachedProvider) GetCarbonIntensity(ctx context.Context, region string) (*CarbonIntensity, error) {
	cacheKey := "carbon_intensity_" + region
	
	if cached, exists := cp.cache.Get(cacheKey); exists {
		if intensity, ok := cached.(*CarbonIntensity); ok {
			return intensity, nil
		}
	}

	intensity, err := cp.provider.GetCarbonIntensity(ctx, region)
	if err != nil {
		return nil, err
	}

	cp.cache.Set(cacheKey, intensity, cp.ttl)
	return intensity, nil
}

// IsOptimalTime checks if current time is optimal based on threshold
func (cp *CachedProvider) IsOptimalTime(ctx context.Context, region string, threshold float64) (bool, error) {
	intensity, err := cp.GetCarbonIntensity(ctx, region)
	if err != nil {
		return false, err
	}

	return intensity.Value <= threshold, nil
}

// GetRegions returns supported regions
func (cp *CachedProvider) GetRegions(ctx context.Context) ([]string, error) {
	cacheKey := "regions"
	
	if cached, exists := cp.cache.Get(cacheKey); exists {
		if regions, ok := cached.([]string); ok {
			return regions, nil
		}
	}
	
	regions, err := cp.provider.GetRegions(ctx)
	if err != nil {
		return nil, err
	}
	
	cp.cache.Set(cacheKey, regions, cp.ttl)
	return regions, nil
}
