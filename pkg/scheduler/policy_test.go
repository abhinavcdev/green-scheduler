package scheduler

import (
	"context"
	"testing"
	"time"

	"github.com/abhinavcdev/green-scheduler/pkg/config"
	"github.com/abhinavcdev/green-scheduler/pkg/energy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// MockEnergyProvider implements the energy.Provider interface for testing
type MockEnergyProvider struct {
	mock.Mock
}

func (m *MockEnergyProvider) GetCarbonIntensity(ctx context.Context, region string) (*energy.CarbonIntensity, error) {
	args := m.Called(ctx, region)
	return args.Get(0).(*energy.CarbonIntensity), args.Error(1)
}

func (m *MockEnergyProvider) IsOptimalTime(ctx context.Context, region string, threshold float64) (bool, error) {
	args := m.Called(ctx, region, threshold)
	return args.Bool(0), args.Error(1)
}

func (m *MockEnergyProvider) GetRegions(ctx context.Context) ([]string, error) {
	args := m.Called(ctx)
	return args.Get(0).([]string), args.Error(1)
}

func TestPolicyEngine_ShouldSchedule_Immediate(t *testing.T) {
	// Create a mock energy provider
	mockProvider := new(MockEnergyProvider)
	
	// Create a policy engine with default config
	cfg := &config.Config{
		Energy: config.EnergyConfig{
			DefaultThreshold: 400,
		},
	}
	
	engine := NewPolicyEngine(cfg)
	engine.SetEnergyProvider(mockProvider)

	// Test immediate policy
	pod := &v1.Pod{}
	shouldSchedule, reason := engine.ShouldSchedule(context.Background(), "immediate", "US-ERCOT", pod)
	
	assert.True(t, shouldSchedule, "Immediate policy should always schedule")
	assert.Equal(t, "immediate scheduling requested", reason)
	
	// Verify that the energy provider was not called for immediate policy
	mockProvider.AssertNotCalled(t, "GetCarbonIntensity")
}

func TestPolicyEngine_ShouldSchedule_PreferLowCarbon(t *testing.T) {
	// Create a mock energy provider
	mockProvider := new(MockEnergyProvider)
	
	// Create a policy engine with default config
	cfg := &config.Config{
		Energy: config.EnergyConfig{
			DefaultThreshold: 400,
		},
	}
	
	engine := NewPolicyEngine(cfg)
	engine.SetEnergyProvider(mockProvider)

	// Test cases
	testCases := []struct {
		name            string
		carbonIntensity float64
		podCreationTime time.Time
		maxDelay        time.Duration
		expectedResult  bool
		expectedReason  string
	}{
		{
			name:            "low carbon intensity should schedule",
			carbonIntensity: 300,
			podCreationTime: time.Now(),
			maxDelay:        6 * time.Hour,
			expectedResult:  true,
			expectedReason:  "carbon intensity 300.00 <= threshold 400.00",
		},
		{
			name:            "high carbon intensity should defer",
			carbonIntensity: 500,
			podCreationTime: time.Now(),
			maxDelay:        6 * time.Hour,
			expectedResult:  false,
			expectedReason:  "carbon intensity 500.00 > threshold 400.00, deferring",
		},
		{
			name:            "high carbon but max delay exceeded should schedule",
			carbonIntensity: 500,
			podCreationTime: time.Now().Add(-7 * time.Hour),
			maxDelay:        6 * time.Hour,
			expectedResult:  true,
			expectedReason:  "exceeded max delay of 6h0m0s",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Set up the mock to return the test carbon intensity
			mockProvider.On("GetCarbonIntensity", mock.Anything, "US-ERCOT").
				Return(&energy.CarbonIntensity{Value: tc.carbonIntensity}, nil).Once()

			// Create a pod with the test creation time
			pod := &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					CreationTimestamp: metav1.Time{Time: tc.podCreationTime},
					Annotations: map[string]string{
						AnnotationMaxDelay: tc.maxDelay.String(),
					},
				},
			}

			// Call the policy engine
			result, reason := engine.ShouldSchedule(context.Background(), 
				"prefer-low-carbon", "US-ERCOT", pod)

			// Verify the result
			assert.Equal(t, tc.expectedResult, result)
			assert.Contains(t, reason, tc.expectedReason)
			
			// Verify that the mock was called as expected
			mockProvider.AssertExpectations(t)
		})
	}
}

func TestPolicyEngine_ShouldSchedule_CarbonOnly(t *testing.T) {
	// Create a mock energy provider
	mockProvider := new(MockEnergyProvider)
	
	// Create a policy engine with default config
	cfg := &config.Config{
		Energy: config.EnergyConfig{
			DefaultThreshold: 400,
		},
	}
	
	engine := NewPolicyEngine(cfg)
	engine.SetEnergyProvider(mockProvider)

	// Test cases
	testCases := []struct {
		name            string
		carbonIntensity float64
		expectedResult  bool
		expectedReason  string
	}{
		{
			name:            "low carbon intensity should schedule",
			carbonIntensity: 300,
			expectedResult:  true,
			expectedReason:  "carbon intensity 300.00 <= threshold 400.00",
		},
		{
			name:            "high carbon intensity should defer",
			carbonIntensity: 500,
			expectedResult:  false,
			expectedReason:  "carbon intensity 500.00 > threshold 400.00",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Set up the mock to return the test carbon intensity
			mockProvider.On("GetCarbonIntensity", mock.Anything, "US-ERCOT").
				Return(&energy.CarbonIntensity{Value: tc.carbonIntensity}, nil).Once()

			// Create a pod
			pod := &v1.Pod{}

			// Call the policy engine
			result, reason := engine.ShouldSchedule(context.Background(), 
				"carbon-only", "US-ERCOT", pod)

			// Verify the result
			assert.Equal(t, tc.expectedResult, result)
			assert.Contains(t, reason, tc.expectedReason)
			
			// Verify that the mock was called as expected
			mockProvider.AssertExpectations(t)
		})
	}
}

func TestPolicyEngine_EstimateCarbonSavings(t *testing.T) {
	// Create a policy engine with default config
	cfg := &config.Config{}
	engine := NewPolicyEngine(cfg)

	// Test cases
	testCases := []struct {
		name               string
		originalIntensity  float64
		scheduledIntensity float64
		estimatedEnergyKWh float64
		expectedSavings    float64
	}{
		{
			name:               "positive savings",
			originalIntensity:  600,
			scheduledIntensity: 300,
			estimatedEnergyKWh: 10,
			expectedSavings:    3000, // (600-300)*10 = 3000 gCO2eq
		},
		{
			name:               "no savings",
			originalIntensity:  300,
			scheduledIntensity: 300,
			estimatedEnergyKWh: 10,
			expectedSavings:    0,
		},
		{
			name:               "negative savings (should return 0)",
			originalIntensity:  300,
			scheduledIntensity: 400,
			estimatedEnergyKWh: 10,
			expectedSavings:    0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			savings := engine.EstimateCarbonSavings(
				tc.originalIntensity,
				tc.scheduledIntensity,
				tc.estimatedEnergyKWh,
			)
			assert.Equal(t, tc.expectedSavings, savings)
		})
	}
}
