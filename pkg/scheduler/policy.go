package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/abhinavcdev/green-scheduler/pkg/config"
	"github.com/abhinavcdev/green-scheduler/pkg/energy"
	"github.com/abhinavcdev/green-scheduler/pkg/utils"

	v1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
)

// PolicyEngine is responsible for making scheduling decisions based on carbon intensity
type PolicyEngine struct {
	config         *config.Config
	energyProvider energy.Provider
}

// NewPolicyEngine creates a new policy engine
func NewPolicyEngine(cfg *config.Config) *PolicyEngine {
	return &PolicyEngine{
		config: cfg,
	}
}

// SetEnergyProvider sets the energy provider for the policy engine
func (pe *PolicyEngine) SetEnergyProvider(provider energy.Provider) {
	pe.energyProvider = provider
}

// ShouldSchedule determines whether a pod should be scheduled now based on its policy
func (pe *PolicyEngine) ShouldSchedule(ctx context.Context, policy, region string, pod *v1.Pod) (bool, string) {
	switch policy {
	case "immediate":
		return true, "immediate scheduling requested"
	
	case "prefer-low-carbon":
		return pe.evaluatePreferLowCarbon(ctx, region, pod)
	
	case "carbon-only":
		return pe.evaluateCarbonOnly(ctx, region, pod)
	
	default:
		klog.Warningf("Unknown policy %s, defaulting to prefer-low-carbon", policy)
		return pe.evaluatePreferLowCarbon(ctx, region, pod)
	}
}

// evaluatePreferLowCarbon implements the prefer-low-carbon policy
// This policy will schedule when carbon intensity is below threshold
// or when max delay has been exceeded
func (pe *PolicyEngine) evaluatePreferLowCarbon(ctx context.Context, region string, pod *v1.Pod) (bool, string) {
	// Get carbon intensity
	intensity, err := pe.energyProvider.GetCarbonIntensity(ctx, region)
	if err != nil {
		klog.Errorf("Failed to get carbon intensity: %v", err)
		// Fall back to immediate scheduling if API is unavailable
		return true, "carbon API unavailable, scheduling immediately"
	}

	threshold := pe.getThresholdForRegion(region)
	
	if intensity.Value <= threshold {
		return true, fmt.Sprintf("carbon intensity %.2f <= threshold %.2f", 
			intensity.Value, threshold)
	}

	// Check if we've exceeded max delay
	maxDelay := utils.GetAnnotationDuration(pod, AnnotationMaxDelay, 6*time.Hour)
	if pe.hasExceededMaxDelay(pod, maxDelay) {
		return true, fmt.Sprintf("exceeded max delay of %v", maxDelay)
	}

	return false, fmt.Sprintf("carbon intensity %.2f > threshold %.2f, deferring", 
		intensity.Value, threshold)
}

// evaluateCarbonOnly implements the carbon-only policy
// This policy will only schedule when carbon intensity is below threshold
// regardless of how long the pod has been waiting
func (pe *PolicyEngine) evaluateCarbonOnly(ctx context.Context, region string, pod *v1.Pod) (bool, string) {
	intensity, err := pe.energyProvider.GetCarbonIntensity(ctx, region)
	if err != nil {
		return false, fmt.Sprintf("carbon API error: %v", err)
	}

	threshold := pe.getThresholdForRegion(region)
	
	if intensity.Value <= threshold {
		return true, fmt.Sprintf("carbon intensity %.2f <= threshold %.2f", 
			intensity.Value, threshold)
	}

	return false, fmt.Sprintf("carbon intensity %.2f > threshold %.2f", 
		intensity.Value, threshold)
}

// getThresholdForRegion gets the carbon threshold for a region
func (pe *PolicyEngine) getThresholdForRegion(region string) float64 {
	if threshold, exists := pe.config.Regions[region]; exists {
		return threshold.CarbonThreshold
	}
	return pe.config.Energy.DefaultThreshold
}

// hasExceededMaxDelay checks if a pod has exceeded its maximum delay
func (pe *PolicyEngine) hasExceededMaxDelay(pod *v1.Pod, maxDelay time.Duration) bool {
	return time.Since(pod.CreationTimestamp.Time) > maxDelay
}

// EstimateCarbonSavings estimates the carbon savings from delaying a pod
func (pe *PolicyEngine) EstimateCarbonSavings(
	originalIntensity float64,
	scheduledIntensity float64,
	estimatedEnergyKWh float64,
) float64 {
	if originalIntensity <= scheduledIntensity {
		return 0
	}
	
	// Calculate the difference in carbon intensity (gCO2eq/kWh)
	intensityDiff := originalIntensity - scheduledIntensity
	
	// Calculate the carbon savings (gCO2eq)
	return intensityDiff * estimatedEnergyKWh
}
