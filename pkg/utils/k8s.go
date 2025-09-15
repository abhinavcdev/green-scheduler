package utils

import (
	"fmt"

	v1 "k8s.io/api/core/v1"
)

// PodRequestsResources calculates the total resources requested by a pod
func PodRequestsResources(pod *v1.Pod) (cpu int64, memory int64) {
	for _, container := range pod.Spec.Containers {
		if container.Resources.Requests != nil {
			if cpuReq, ok := container.Resources.Requests[v1.ResourceCPU]; ok {
				cpu += cpuReq.MilliValue()
			}
			if memReq, ok := container.Resources.Requests[v1.ResourceMemory]; ok {
				memory += memReq.Value()
			}
		}
	}
	return cpu, memory
}

// NodeHasEnoughResources checks if a node has enough resources to run a pod
func NodeHasEnoughResources(node *v1.Node, pod *v1.Pod) bool {
	// Get the resources requested by the pod
	podCPU, podMemory := PodRequestsResources(pod)
	
	// Get the allocatable resources on the node
	nodeCPU := node.Status.Allocatable.Cpu().MilliValue()
	nodeMemory := node.Status.Allocatable.Memory().Value()
	
	// Check if the node has enough resources
	return nodeCPU >= podCPU && nodeMemory >= podMemory
}

// EstimateEnergyConsumption estimates the energy consumption of a pod in kWh
// This is a simplified model and should be replaced with a more accurate one
func EstimateEnergyConsumption(pod *v1.Pod, durationHours float64) float64 {
	// Get the CPU and memory requests
	cpuMillis, memoryBytes := PodRequestsResources(pod)
	
	// Convert to cores and GB
	cpuCores := float64(cpuMillis) / 1000.0
	memoryGB := float64(memoryBytes) / (1024 * 1024 * 1024)
	
	// Simplified energy model: 
	// Assume 100W per CPU core and 10W per GB of memory
	powerWatts := cpuCores*100.0 + memoryGB*10.0
	
	// Convert to kWh
	energyKWh := powerWatts * durationHours / 1000.0
	
	return energyKWh
}

// FormatResourceList formats a resource list for logging
func FormatResourceList(resources v1.ResourceList) string {
	cpu := resources.Cpu().MilliValue()
	memory := resources.Memory().Value() / (1024 * 1024) // MB
	
	return fmt.Sprintf("CPU: %dm, Memory: %dMi", cpu, memory)
}
