package utils

import (
	"fmt"
	"time"

	v1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
)

// GetAnnotation gets an annotation value with a default fallback
func GetAnnotation(pod *v1.Pod, key string, defaultValue string) string {
	if pod.Annotations == nil {
		return defaultValue
	}

	if value, exists := pod.Annotations[key]; exists && value != "" {
		return value
	}

	return defaultValue
}

// GetAnnotationDuration gets a duration from an annotation with a default fallback
func GetAnnotationDuration(pod *v1.Pod, key string, defaultDuration time.Duration) time.Duration {
	if pod.Annotations == nil {
		return defaultDuration
	}

	if value, exists := pod.Annotations[key]; exists && value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil {
			klog.Warningf("Invalid duration in annotation %s: %v", key, err)
			return defaultDuration
		}
		return duration
	}

	return defaultDuration
}

// GetAnnotationBool gets a boolean from an annotation with a default fallback
func GetAnnotationBool(pod *v1.Pod, key string, defaultValue bool) bool {
	if pod.Annotations == nil {
		return defaultValue
	}

	if value, exists := pod.Annotations[key]; exists {
		if value == "true" {
			return true
		}
		if value == "false" {
			return false
		}
	}

	return defaultValue
}

// GetAnnotationFloat gets a float from an annotation with a default fallback
func GetAnnotationFloat(pod *v1.Pod, key string, defaultValue float64) float64 {
	if pod.Annotations == nil {
		return defaultValue
	}

	if value, exists := pod.Annotations[key]; exists && value != "" {
		var result float64
		if _, err := fmt.Sscanf(value, "%f", &result); err == nil {
			return result
		}
		klog.Warningf("Invalid float in annotation %s: %s", key, value)
	}

	return defaultValue
}
