package scheduler

import (
	"testing"

	"github.com/stretchr/testify/assert"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

// We've simplified our tests to focus on the core functionality
// without using complex mocks

func TestController_ShouldSchedule(t *testing.T) {
	controller := &Controller{}

	tests := []struct {
		name       string
		pod        *v1.Pod
		expected   bool
	}{
		{
			name: "should schedule green-scheduler pod",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					SchedulerName: "green-scheduler",
				},
				Status: v1.PodStatus{
					Phase: v1.PodPending,
				},
			},
			expected: true,
		},
		{
			name: "should not schedule default scheduler pod",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					SchedulerName: "default-scheduler",
				},
			},
			expected: false,
		},
		{
			name: "should not schedule already bound pod",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					SchedulerName: "green-scheduler",
					NodeName:      "node-1",
				},
			},
			expected: false,
		},
		{
			name: "should not schedule succeeded pod",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					SchedulerName: "green-scheduler",
				},
				Status: v1.PodStatus{
					Phase: v1.PodSucceeded,
				},
			},
			expected: false,
		},
		{
			name: "should not schedule failed pod",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					SchedulerName: "green-scheduler",
				},
				Status: v1.PodStatus{
					Phase: v1.PodFailed,
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := controller.shouldSchedule(tt.pod)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestController_ShouldSchedulePodSimple(t *testing.T) {
	// Create a simple controller for testing the shouldSchedule method
	controller := &Controller{}

	// Test cases for shouldSchedule
	tests := []struct {
		name     string
		pod      *v1.Pod
		expected bool
	}{
		{
			name: "green scheduler pod should be scheduled",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					SchedulerName: "green-scheduler",
				},
				Status: v1.PodStatus{
					Phase: v1.PodPending,
				},
			},
			expected: true,
		},
		{
			name: "default scheduler pod should not be scheduled",
			pod: &v1.Pod{
				Spec: v1.PodSpec{
					SchedulerName: "default-scheduler",
				},
			},
			expected: false,
		},
	}

	// Run the tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := controller.shouldSchedule(tt.pod)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestController_NodeCanSchedulePod(t *testing.T) {
	controller := &Controller{}
	
	// Create a ready and schedulable node
	readyNode := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: "ready-node",
		},
		Spec: v1.NodeSpec{
			Unschedulable: false,
		},
		Status: v1.NodeStatus{
			Conditions: []v1.NodeCondition{
				{
					Type:   v1.NodeReady,
					Status: v1.ConditionTrue,
				},
			},
			Allocatable: v1.ResourceList{
				v1.ResourceCPU:    *resource.NewQuantity(1000, resource.DecimalSI),
				v1.ResourceMemory: *resource.NewQuantity(1024*1024*1024, resource.BinarySI),
			},
		},
	}
	
	// Create an unschedulable node
	unschedulableNode := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: "unschedulable-node",
		},
		Spec: v1.NodeSpec{
			Unschedulable: true,
		},
		Status: v1.NodeStatus{
			Conditions: []v1.NodeCondition{
				{
					Type:   v1.NodeReady,
					Status: v1.ConditionTrue,
				},
			},
		},
	}
	
	// Create a not-ready node
	notReadyNode := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: "not-ready-node",
		},
		Spec: v1.NodeSpec{
			Unschedulable: false,
		},
		Status: v1.NodeStatus{
			Conditions: []v1.NodeCondition{
				{
					Type:   v1.NodeReady,
					Status: v1.ConditionFalse,
				},
			},
		},
	}
	
	// Create a pod with resource requirements
	pod := &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-pod",
		},
		Spec: v1.PodSpec{
			Containers: []v1.Container{
				{
					Name:  "test-container",
					Image: "test-image",
					Resources: v1.ResourceRequirements{
						Requests: v1.ResourceList{
							v1.ResourceCPU:    *resource.NewMilliQuantity(500, resource.DecimalSI),
							v1.ResourceMemory: *resource.NewQuantity(512*1024*1024, resource.BinarySI),
						},
					},
				},
			},
		},
	}
	
	// Test cases
	tests := []struct {
		name     string
		node     *v1.Node
		pod      *v1.Pod
		expected bool
	}{
		{
			name:     "ready node can schedule pod",
			node:     readyNode,
			pod:      pod,
			expected: true,
		},
		{
			name:     "unschedulable node cannot schedule pod",
			node:     unschedulableNode,
			pod:      pod,
			expected: false,
		},
		{
			name:     "not-ready node cannot schedule pod",
			node:     notReadyNode,
			pod:      pod,
			expected: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := controller.nodeCanSchedulePod(tt.node, tt.pod)
			assert.Equal(t, tt.expected, result)
		})
	}
}
