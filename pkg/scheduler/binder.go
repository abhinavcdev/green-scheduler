package scheduler

import (
	"context"
	"fmt"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
)

// Binder handles binding pods to nodes
type Binder struct {
	clientset kubernetes.Interface
}

// NewBinder creates a new pod binder
func NewBinder(clientset kubernetes.Interface) *Binder {
	return &Binder{
		clientset: clientset,
	}
}

// Bind binds a pod to a node
func (b *Binder) Bind(ctx context.Context, pod *v1.Pod, nodeName string) error {
	klog.V(4).Infof("Attempting to bind pod %s/%s to node %s", 
		pod.Namespace, pod.Name, nodeName)

	binding := &v1.Binding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      pod.Name,
			Namespace: pod.Namespace,
		},
		Target: v1.ObjectReference{
			APIVersion: "v1",
			Kind:       "Node",
			Name:       nodeName,
		},
	}

	err := b.clientset.CoreV1().Pods(pod.Namespace).Bind(ctx, binding, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to bind pod %s/%s to node %s: %w", 
			pod.Namespace, pod.Name, nodeName, err)
	}

	klog.Infof("Successfully bound pod %s/%s to node %s", 
		pod.Namespace, pod.Name, nodeName)

	// Create a binding event
	_, err = b.createBindingEvent(ctx, pod, nodeName)
	if err != nil {
		klog.Warningf("Failed to create binding event: %v", err)
		// Don't fail the binding if event creation fails
	}

	return nil
}

// createBindingEvent creates an event for a pod binding
func (b *Binder) createBindingEvent(ctx context.Context, pod *v1.Pod, nodeName string) (*v1.Event, error) {
	timestamp := metav1.Now()
	event := &v1.Event{
		ObjectMeta: metav1.ObjectMeta{
			GenerateName: pod.Name + "-",
			Namespace:    pod.Namespace,
		},
		InvolvedObject: v1.ObjectReference{
			Kind:      "Pod",
			Name:      pod.Name,
			Namespace: pod.Namespace,
			UID:       pod.UID,
		},
		Reason:              "Scheduled",
		Message:             fmt.Sprintf("Successfully assigned %s/%s to %s by green-scheduler", pod.Namespace, pod.Name, nodeName),
		Type:                "Normal",
		Source:              v1.EventSource{Component: "green-scheduler"},
		FirstTimestamp:      timestamp,
		LastTimestamp:       timestamp,
		Count:               1,
		ReportingController: "green-scheduler",
		ReportingInstance:   "green-scheduler-controller",
	}

	return b.clientset.CoreV1().Events(pod.Namespace).Create(ctx, event, metav1.CreateOptions{})
}
