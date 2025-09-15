package energy

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCachedProvider_GetCarbonIntensity(t *testing.T) {
	// Create a mock provider
	mockProvider := &mockProvider{
		carbonIntensity: &CarbonIntensity{
			Value:     350.0,
			Timestamp: time.Now(),
			Region:    "US-ERCOT",
			Source:    "test",
		},
	}

	// Create a cached provider with a 1-hour TTL
	cachedProvider := NewCachedProvider(mockProvider, 1*time.Hour)

	// First call should hit the underlying provider
	intensity, err := cachedProvider.GetCarbonIntensity(context.Background(), "US-ERCOT")
	assert.NoError(t, err)
	assert.Equal(t, 350.0, intensity.Value)
	assert.Equal(t, 1, mockProvider.getCarbonIntensityCalls)

	// Second call should use the cached value
	intensity, err = cachedProvider.GetCarbonIntensity(context.Background(), "US-ERCOT")
	assert.NoError(t, err)
	assert.Equal(t, 350.0, intensity.Value)
	assert.Equal(t, 1, mockProvider.getCarbonIntensityCalls) // Still 1 call

	// Call with a different region should hit the provider again
	intensity, err = cachedProvider.GetCarbonIntensity(context.Background(), "US-CAISO")
	assert.NoError(t, err)
	assert.Equal(t, 350.0, intensity.Value)
	assert.Equal(t, 2, mockProvider.getCarbonIntensityCalls) // Now 2 calls
}

func TestCachedProvider_IsOptimalTime(t *testing.T) {
	// Create a mock provider
	mockProvider := &mockProvider{
		carbonIntensity: &CarbonIntensity{
			Value:     350.0,
			Timestamp: time.Now(),
			Region:    "US-ERCOT",
			Source:    "test",
		},
	}

	// Create a cached provider with a 1-hour TTL
	cachedProvider := NewCachedProvider(mockProvider, 1*time.Hour)

	// Test with threshold higher than carbon intensity
	isOptimal, err := cachedProvider.IsOptimalTime(context.Background(), "US-ERCOT", 400.0)
	assert.NoError(t, err)
	assert.True(t, isOptimal)
	assert.Equal(t, 1, mockProvider.getCarbonIntensityCalls)

	// Test with threshold lower than carbon intensity
	isOptimal, err = cachedProvider.IsOptimalTime(context.Background(), "US-ERCOT", 300.0)
	assert.NoError(t, err)
	assert.False(t, isOptimal)
	assert.Equal(t, 1, mockProvider.getCarbonIntensityCalls) // Still 1 call due to caching
}

func TestCache(t *testing.T) {
	cache := NewCache()

	// Test setting and getting a value
	cache.Set("test", "value", 1*time.Hour)
	value, exists := cache.Get("test")
	assert.True(t, exists)
	assert.Equal(t, "value", value)

	// Test getting a non-existent value
	value, exists = cache.Get("nonexistent")
	assert.False(t, exists)
	assert.Nil(t, value)

	// Test expiration
	cache.Set("expires", "soon", 1*time.Millisecond)
	time.Sleep(2 * time.Millisecond)
	value, exists = cache.Get("expires")
	assert.False(t, exists)
	assert.Nil(t, value)

	// Test deleting a value
	cache.Set("delete-me", "value", 1*time.Hour)
	cache.Delete("delete-me")
	value, exists = cache.Get("delete-me")
	assert.False(t, exists)
	assert.Nil(t, value)
}

// mockProvider is a simple mock implementation of the Provider interface for testing
type mockProvider struct {
	carbonIntensity         *CarbonIntensity
	regions                 []string
	getCarbonIntensityCalls int
	isOptimalTimeCalls      int
	getRegionsCalls         int
}

func (m *mockProvider) GetCarbonIntensity(ctx context.Context, region string) (*CarbonIntensity, error) {
	m.getCarbonIntensityCalls++
	return m.carbonIntensity, nil
}

func (m *mockProvider) IsOptimalTime(ctx context.Context, region string, threshold float64) (bool, error) {
	m.isOptimalTimeCalls++
	return m.carbonIntensity.Value <= threshold, nil
}

func (m *mockProvider) GetRegions(ctx context.Context) ([]string, error) {
	m.getRegionsCalls++
	return m.regions, nil
}
