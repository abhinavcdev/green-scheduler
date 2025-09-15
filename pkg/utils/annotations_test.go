package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestGetAnnotation(t *testing.T) {
	tests := []struct {
		name         string
		pod          *v1.Pod
		key          string
		defaultValue string
		expected     string
	}{
		{
			name: "annotation exists",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"test-key": "test-value",
					},
				},
			},
			key:          "test-key",
			defaultValue: "default",
			expected:     "test-value",
		},
		{
			name: "annotation does not exist",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{},
				},
			},
			key:          "test-key",
			defaultValue: "default",
			expected:     "default",
		},
		{
			name: "annotations is nil",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{},
			},
			key:          "test-key",
			defaultValue: "default",
			expected:     "default",
		},
		{
			name: "annotation value is empty",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"test-key": "",
					},
				},
			},
			key:          "test-key",
			defaultValue: "default",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetAnnotation(tt.pod, tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetAnnotationDuration(t *testing.T) {
	tests := []struct {
		name           string
		pod            *v1.Pod
		key            string
		defaultDuration time.Duration
		expected       time.Duration
	}{
		{
			name: "valid duration",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"test-key": "1h30m",
					},
				},
			},
			key:            "test-key",
			defaultDuration: 1 * time.Hour,
			expected:       90 * time.Minute,
		},
		{
			name: "invalid duration",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"test-key": "invalid",
					},
				},
			},
			key:            "test-key",
			defaultDuration: 1 * time.Hour,
			expected:       1 * time.Hour,
		},
		{
			name: "annotation does not exist",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{},
				},
			},
			key:            "test-key",
			defaultDuration: 1 * time.Hour,
			expected:       1 * time.Hour,
		},
		{
			name: "annotations is nil",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{},
			},
			key:            "test-key",
			defaultDuration: 1 * time.Hour,
			expected:       1 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetAnnotationDuration(tt.pod, tt.key, tt.defaultDuration)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetAnnotationBool(t *testing.T) {
	tests := []struct {
		name         string
		pod          *v1.Pod
		key          string
		defaultValue bool
		expected     bool
	}{
		{
			name: "true value",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"test-key": "true",
					},
				},
			},
			key:          "test-key",
			defaultValue: false,
			expected:     true,
		},
		{
			name: "false value",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"test-key": "false",
					},
				},
			},
			key:          "test-key",
			defaultValue: true,
			expected:     false,
		},
		{
			name: "invalid value",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"test-key": "invalid",
					},
				},
			},
			key:          "test-key",
			defaultValue: true,
			expected:     true,
		},
		{
			name: "annotation does not exist",
			pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{},
				},
			},
			key:          "test-key",
			defaultValue: true,
			expected:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetAnnotationBool(tt.pod, tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}
