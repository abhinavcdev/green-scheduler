package config

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gopkg.in/yaml.v2"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
)

// ConfigMapWatcher watches for changes to a ConfigMap and updates the configuration
type ConfigMapWatcher struct {
	clientset   kubernetes.Interface
	namespace   string
	configMapName string
	configPath  string
	config      *Config
	mutex       sync.RWMutex
	stopCh      chan struct{}
}

// NewConfigMapWatcher creates a new ConfigMapWatcher
func NewConfigMapWatcher(
	clientset kubernetes.Interface,
	namespace string,
	configMapName string,
	configPath string,
	initialConfig *Config,
) *ConfigMapWatcher {
	return &ConfigMapWatcher{
		clientset:   clientset,
		namespace:   namespace,
		configMapName: configMapName,
		configPath:  configPath,
		config:      initialConfig,
		stopCh:      make(chan struct{}),
	}
}

// GetConfig returns the current configuration
func (w *ConfigMapWatcher) GetConfig() *Config {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.config
}

// Start starts watching for ConfigMap changes
func (w *ConfigMapWatcher) Start(ctx context.Context) error {
	klog.Infof("Starting ConfigMap watcher for %s/%s", w.namespace, w.configMapName)

	// Create a field selector for the specific ConfigMap
	selector := fields.OneTermEqualSelector("metadata.name", w.configMapName).String()

	// Create a watcher for the ConfigMap
	watcher, err := w.clientset.CoreV1().ConfigMaps(w.namespace).Watch(ctx, metav1.ListOptions{
		FieldSelector: selector,
	})
	if err != nil {
		return fmt.Errorf("failed to create ConfigMap watcher: %w", err)
	}

	// Start watching for events
	go w.watchConfigMap(ctx, watcher)

	return nil
}

// Stop stops the watcher
func (w *ConfigMapWatcher) Stop() {
	close(w.stopCh)
}

// watchConfigMap watches for ConfigMap events and updates the configuration
func (w *ConfigMapWatcher) watchConfigMap(ctx context.Context, watcher watch.Interface) {
	defer watcher.Stop()

	for {
		select {
		case <-ctx.Done():
			klog.Info("ConfigMap watcher context cancelled")
			return
		case <-w.stopCh:
			klog.Info("ConfigMap watcher stopped")
			return
		case event, ok := <-watcher.ResultChan():
			if !ok {
				klog.Warning("ConfigMap watcher channel closed, restarting")
				// Restart the watcher after a short delay
				time.Sleep(5 * time.Second)
				newWatcher, err := w.clientset.CoreV1().ConfigMaps(w.namespace).Watch(ctx, metav1.ListOptions{
					FieldSelector: fields.OneTermEqualSelector("metadata.name", w.configMapName).String(),
				})
				if err != nil {
					klog.Errorf("Failed to restart ConfigMap watcher: %v", err)
					return
				}
				watcher = newWatcher
				continue
			}

			switch event.Type {
			case watch.Added, watch.Modified:
				configMap, ok := event.Object.(*v1.ConfigMap)
				if !ok {
					klog.Warningf("Received unexpected object type: %T", event.Object)
					continue
				}
				w.handleConfigMapUpdate(configMap)
			case watch.Deleted:
				klog.Warningf("ConfigMap %s/%s was deleted", w.namespace, w.configMapName)
			case watch.Error:
				klog.Errorf("Error watching ConfigMap: %v", event.Object)
			}
		}
	}
}

// handleConfigMapUpdate processes a ConfigMap update
func (w *ConfigMapWatcher) handleConfigMapUpdate(configMap *v1.ConfigMap) {
	klog.Infof("ConfigMap %s/%s updated", w.namespace, w.configMapName)

	// Look for the config.yaml key
	configYaml, exists := configMap.Data["config.yaml"]
	if !exists {
		klog.Warningf("ConfigMap %s/%s does not contain config.yaml", w.namespace, w.configMapName)
		return
	}

	// Parse the YAML
	var newConfig Config
	if err := yaml.Unmarshal([]byte(configYaml), &newConfig); err != nil {
		klog.Errorf("Failed to parse config.yaml: %v", err)
		return
	}

	// Set defaults for any missing values
	setDefaults(&newConfig)

	// Update the configuration
	w.mutex.Lock()
	w.config = &newConfig
	w.mutex.Unlock()

	klog.Info("Configuration updated successfully")
}
