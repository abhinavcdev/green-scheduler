package energy

import (
	"context"
	"sync"
	"time"

	"k8s.io/klog/v2"
)

// MockProvider is a simple mock implementation of the Provider interface for testing
type MockProvider struct {
	CarbonIntensityValue float64
	OptimalTimeThreshold float64
	SupportedRegions     []string
	mutex               sync.RWMutex
}

// NewMockProvider creates a new mock provider with default values
func NewMockProvider() *MockProvider {
	// Start with a low carbon intensity to allow carbon-only jobs to run
	klog.Info("Mock provider initialized with low carbon intensity (300)")

	return &MockProvider{
		CarbonIntensityValue: 300.0, // Low carbon intensity (below threshold)
		OptimalTimeThreshold: 400.0,
		SupportedRegions: []string{
			"US-ERCOT", "US-CAISO", "US-PJM", "US-NYISO", "US-MISO",
		},
	}
}

// GetCarbonIntensity returns a mock carbon intensity value
func (m *MockProvider) GetCarbonIntensity(ctx context.Context, region string) (*CarbonIntensity, error) {
	m.mutex.RLock()
	value := m.CarbonIntensityValue
	m.mutex.RUnlock()

	return &CarbonIntensity{
		Value:     value,
		Timestamp: time.Now(),
		Region:    region,
		Source:    "mock",
	}, nil
}

// SetCarbonIntensity allows changing the mock carbon intensity value
// This is useful for testing different scenarios
func (m *MockProvider) SetCarbonIntensity(value float64) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	klog.Infof("Carbon intensity value updated from %f to %f", m.CarbonIntensityValue, value)
	m.CarbonIntensityValue = value
}

// IsOptimalTime checks if the mock carbon intensity is below the threshold
func (m *MockProvider) IsOptimalTime(ctx context.Context, region string, threshold float64) (bool, error) {
	m.mutex.RLock()
	value := m.CarbonIntensityValue
	m.mutex.RUnlock()
	return value <= threshold, nil
}

// GetRegions returns the list of supported regions
func (m *MockProvider) GetRegions(ctx context.Context) ([]string, error) {
	return m.SupportedRegions, nil
}
