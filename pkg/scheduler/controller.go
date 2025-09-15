package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/abhinavcdev/green-scheduler/pkg/config"
	"github.com/abhinavcdev/green-scheduler/pkg/energy"
	"github.com/abhinavcdev/green-scheduler/pkg/metrics"
	"github.com/abhinavcdev/green-scheduler/pkg/utils"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
)

const (
	SchedulerName = "green-scheduler"
	AnnotationPolicy = "green-scheduler.io/policy"
	AnnotationMaxDelay = "green-scheduler.io/max-delay"
	AnnotationRegion = "green-scheduler.io/region"
)

// Controller is the main scheduler controller
type Controller struct {
	clientset      kubernetes.Interface
	energyProvider energy.Provider
	metrics        *metrics.Collector
	config         *config.Config
	binder         *Binder
	policyEngine   *PolicyEngine
}

// NewController creates a new scheduler controller
func NewController(
	clientset kubernetes.Interface,
	energyProvider energy.Provider,
	metrics *metrics.Collector,
	cfg *config.Config,
) *Controller {
	policyEngine := NewPolicyEngine(cfg)
	policyEngine.SetEnergyProvider(energyProvider)
	
	return &Controller{
		clientset:      clientset,
		energyProvider: energyProvider,
		metrics:        metrics,
		config:         cfg,
		binder:         NewBinder(clientset),
		policyEngine:   policyEngine,
	}
}

// Run starts the scheduler controller
func (c *Controller) Run(ctx context.Context) {
	klog.Info("Starting Green Scheduler controller")

	// Create watcher for unscheduled pods
	watchlist := fields.OneTermEqualSelector("spec.nodeName", "").String()
	watcher, err := c.clientset.CoreV1().Pods("").Watch(ctx, metav1.ListOptions{
		FieldSelector: watchlist,
	})
	if err != nil {
		klog.Fatalf("Failed to create pod watcher: %v", err)
	}
	defer watcher.Stop()

	// Start scheduling loop
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			klog.Info("Scheduler context cancelled, stopping")
			return
		
		case <-ticker.C:
			c.schedulePendingPods(ctx)
		
		case event := <-watcher.ResultChan():
			if event.Type == watch.Added {
				pod, ok := event.Object.(*v1.Pod)
				if ok && c.shouldSchedule(pod) {
					c.schedulePod(ctx, pod)
				}
			}
		}
	}
}

// shouldSchedule checks if a pod should be scheduled by this scheduler
func (c *Controller) shouldSchedule(pod *v1.Pod) bool {
	// Only handle pods assigned to our scheduler
	if pod.Spec.SchedulerName != SchedulerName {
		return false
	}

	// Skip if pod is already scheduled
	if pod.Spec.NodeName != "" {
		return false
	}

	// Skip if pod is in terminal state
	if pod.Status.Phase == v1.PodSucceeded || pod.Status.Phase == v1.PodFailed {
		return false
	}

	return true
}

// schedulePendingPods schedules all pending pods
func (c *Controller) schedulePendingPods(ctx context.Context) {
	pods, err := c.clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{
		FieldSelector: "spec.schedulerName=" + SchedulerName + ",spec.nodeName=",
	})
	if err != nil {
		klog.Errorf("Failed to list pending pods: %v", err)
		return
	}

	klog.V(4).Infof("Found %d pending pods to evaluate", len(pods.Items))
	
	for i := range pods.Items {
		c.schedulePod(ctx, &pods.Items[i])
	}
}

// schedulePod attempts to schedule a single pod
func (c *Controller) schedulePod(ctx context.Context, pod *v1.Pod) {
	klog.Infof("Evaluating pod %s/%s for scheduling", pod.Namespace, pod.Name)
	
	startTime := time.Now()

	// Parse annotations
	policy := utils.GetAnnotation(pod, AnnotationPolicy, "prefer-low-carbon")
	region := utils.GetAnnotation(pod, AnnotationRegion, c.config.Energy.DefaultRegion)

	// Check if we should schedule based on energy conditions
	shouldSchedule, reason := c.policyEngine.ShouldSchedule(ctx, policy, region, pod)
	
	// Record metrics
	c.metrics.RecordSchedulingDecision(policy, region, shouldSchedule, reason)
	c.metrics.RecordSchedulingLatency(policy, region, time.Since(startTime))

	if !shouldSchedule {
		klog.Infof("Deferring pod %s/%s: %s", pod.Namespace, pod.Name, reason)
		return
	}

	// Find suitable node
	node, err := c.findBestNode(ctx, pod)
	if err != nil {
		klog.Errorf("Failed to find node for pod %s/%s: %v", pod.Namespace, pod.Name, err)
		return
	}

	// Bind pod to node
	if err := c.binder.Bind(ctx, pod, node.Name); err != nil {
		klog.Errorf("Failed to bind pod %s/%s to node %s: %v", 
			pod.Namespace, pod.Name, node.Name, err)
		return
	}

	klog.Infof("Successfully scheduled pod %s/%s to node %s", 
		pod.Namespace, pod.Name, node.Name)
	
	// Record carbon intensity at scheduling time
	intensity, err := c.energyProvider.GetCarbonIntensity(ctx, region)
	if err == nil {
		c.metrics.RecordCarbonIntensity(region, intensity.Source, intensity.Value)
		
		// Estimate carbon savings
		// This is a simplified model - in a real implementation, we would
		// track the original carbon intensity when the pod was first submitted
		estimatedEnergy := utils.EstimateEnergyConsumption(pod, 1.0) // Assume 1 hour runtime
		savings := c.policyEngine.EstimateCarbonSavings(
			c.config.Energy.DefaultThreshold, // Use threshold as proxy for original intensity
			intensity.Value,
			estimatedEnergy,
		)
		if savings > 0 {
			c.metrics.RecordCarbonSavings(region, policy, savings)
		}
	}
}

// findBestNode finds the best node to schedule a pod on
func (c *Controller) findBestNode(ctx context.Context, pod *v1.Pod) (*v1.Node, error) {
	nodes, err := c.clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list nodes: %w", err)
	}

	// Simple node selection - find first node with sufficient resources
	for i := range nodes.Items {
		node := &nodes.Items[i]
		if c.nodeCanSchedulePod(node, pod) {
			return node, nil
		}
	}

	return nil, fmt.Errorf("no suitable node found")
}

// nodeCanSchedulePod checks if a node can schedule a pod
func (c *Controller) nodeCanSchedulePod(node *v1.Node, pod *v1.Pod) bool {
	// Check if node is ready and schedulable
	if node.Spec.Unschedulable {
		return false
	}

	for _, condition := range node.Status.Conditions {
		if condition.Type == v1.NodeReady && condition.Status != v1.ConditionTrue {
			return false
		}
	}

	// Check if node has enough resources
	if !utils.NodeHasEnoughResources(node, pod) {
		return false
	}

	// TODO: Add taints/tolerations checking
	// TODO: Add node affinity checking

	return true
}
