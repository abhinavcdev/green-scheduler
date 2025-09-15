package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func TestPodRequestsResources(t *testing.T) {
	tests := []struct {
		name          string
		pod           *v1.Pod
		expectedCPU   int64
		expectedMemory int64
	}{
		{
			name: "pod with single container",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("500m"),
									v1.ResourceMemory: resource.MustParse("1Gi"),
								},
							},
						},
					},
				},
			},
			expectedCPU:   500,
			expectedMemory: 1073741824, // 1Gi in bytes
		},
		{
			name: "pod with multiple containers",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("500m"),
									v1.ResourceMemory: resource.MustParse("1Gi"),
								},
							},
						},
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("250m"),
									v1.ResourceMemory: resource.MustParse("512Mi"),
								},
							},
						},
					},
				},
			},
			expectedCPU:   750,                              // 500m + 250m
			expectedMemory: 1073741824 + 536870912, // 1Gi + 512Mi in bytes
		},
		{
			name: "pod with no resource requests",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{},
						},
					},
				},
			},
			expectedCPU:   0,
			expectedMemory: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cpu, memory := PodRequestsResources(tt.pod)
			assert.Equal(t, tt.expectedCPU, cpu)
			assert.Equal(t, tt.expectedMemory, memory)
		})
	}
}

func TestNodeHasEnoughResources(t *testing.T) {
	tests := []struct {
		name     string
		node     *v1.Node
		pod      *v1.Pod
		expected bool
	}{
		{
			name: "node has enough resources",
			node: &v1.Node{
				Status: v1.NodeStatus{
					Allocatable: v1.ResourceList{
						v1.ResourceCPU:    resource.MustParse("2"),
						v1.ResourceMemory: resource.MustParse("4Gi"),
					},
				},
			},
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("1"),
									v1.ResourceMemory: resource.MustParse("2Gi"),
								},
							},
						},
					},
				},
			},
			expected: true,
		},
		{
			name: "node does not have enough CPU",
			node: &v1.Node{
				Status: v1.NodeStatus{
					Allocatable: v1.ResourceList{
						v1.ResourceCPU:    resource.MustParse("500m"),
						v1.ResourceMemory: resource.MustParse("4Gi"),
					},
				},
			},
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("1"),
									v1.ResourceMemory: resource.MustParse("2Gi"),
								},
							},
						},
					},
				},
			},
			expected: false,
		},
		{
			name: "node does not have enough memory",
			node: &v1.Node{
				Status: v1.NodeStatus{
					Allocatable: v1.ResourceList{
						v1.ResourceCPU:    resource.MustParse("2"),
						v1.ResourceMemory: resource.MustParse("1Gi"),
					},
				},
			},
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("1"),
									v1.ResourceMemory: resource.MustParse("2Gi"),
								},
							},
						},
					},
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NodeHasEnoughResources(tt.node, tt.pod)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEstimateEnergyConsumption(t *testing.T) {
	tests := []struct {
		name           string
		pod            *v1.Pod
		durationHours  float64
		expectedEnergy float64
	}{
		{
			name: "basic energy estimation",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("2"),
									v1.ResourceMemory: resource.MustParse("4Gi"),
								},
							},
						},
					},
				},
			},
			durationHours:  1.0,
			expectedEnergy: 0.24, // (2 cores * 100W + 4GB * 10W) * 1h / 1000 = 0.24 kWh
		},
		{
			name: "multiple containers",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("1"),
									v1.ResourceMemory: resource.MustParse("2Gi"),
								},
							},
						},
						{
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("500m"),
									v1.ResourceMemory: resource.MustParse("1Gi"),
								},
							},
						},
					},
				},
			},
			durationHours:  2.0,
			expectedEnergy: 0.36, // (1.5 cores * 100W + 3GB * 10W) * 2h / 1000 = 0.36 kWh
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			energy := EstimateEnergyConsumption(tt.pod, tt.durationHours)
			assert.InDelta(t, tt.expectedEnergy, energy, 0.001)
		})
	}
}

func TestFormatResourceList(t *testing.T) {
	tests := []struct {
		name     string
		resources v1.ResourceList
		expected string
	}{
		{
			name: "basic resources",
			resources: v1.ResourceList{
				v1.ResourceCPU:    resource.MustParse("500m"),
				v1.ResourceMemory: resource.MustParse("1Gi"),
			},
			expected: "CPU: 500m, Memory: 1024Mi",
		},
		{
			name: "fractional CPU",
			resources: v1.ResourceList{
				v1.ResourceCPU:    resource.MustParse("1.5"),
				v1.ResourceMemory: resource.MustParse("512Mi"),
			},
			expected: "CPU: 1500m, Memory: 512Mi",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatResourceList(tt.resources)
			assert.Equal(t, tt.expected, result)
		})
	}
}
