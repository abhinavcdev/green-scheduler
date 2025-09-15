package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abhinavcdev/green-scheduler/pkg/config"
	"github.com/abhinavcdev/green-scheduler/pkg/energy"
	"github.com/abhinavcdev/green-scheduler/pkg/metrics"
	"github.com/abhinavcdev/green-scheduler/pkg/scheduler"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/klog/v2"
)

func main() {
	var kubeconfig string
	var configPath string

	flag.StringVar(&kubeconfig, "kubeconfig", "", "Path to kubeconfig file")
	flag.StringVar(&configPath, "config", "/etc/green-scheduler/config.yaml", "Path to config file")
	flag.Parse()

	// Initialize configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		klog.Fatalf("Failed to load config: %v", err)
	}

	// Create Kubernetes client
	k8sConfig, err := getK8sConfig(kubeconfig)
	if err != nil {
		klog.Fatalf("Failed to get K8s config: %v", err)
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		klog.Fatalf("Failed to create K8s client: %v", err)
	}

	// Initialize energy provider
	energyProvider, err := createEnergyProvider(cfg)
	if err != nil {
		klog.Fatalf("Failed to create energy provider: %v", err)
	}

	// Initialize metrics collector
	metricsCollector := metrics.NewCollector()

	// Create scheduler controller
	schedulerController := scheduler.NewController(
		clientset,
		energyProvider,
		metricsCollector,
		cfg,
	)

	// Start metrics server
	go metricsCollector.Start(fmt.Sprintf(":%d", cfg.Metrics.Port))

	// Start scheduler
	ctx, cancel := context.WithCancel(context.Background())
	go schedulerController.Run(ctx)

	// Handle shutdown gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	klog.Info("Shutting down scheduler...")
	cancel()
	time.Sleep(5 * time.Second)
}

func getK8sConfig(kubeconfig string) (*rest.Config, error) {
	if kubeconfig != "" {
		return clientcmd.BuildConfigFromFlags("", kubeconfig)
	}
	return rest.InClusterConfig()
}

func createEnergyProvider(cfg *config.Config) (energy.Provider, error) {
	var provider energy.Provider
	var err error

	// Check if we should use the mock provider for testing
	if cfg.Energy.Provider == "mock" {
		klog.Info("Using mock energy provider for testing")
		return energy.NewMockProvider(), nil
	}

	// Check if we have credentials for the real providers
	switch cfg.Energy.Provider {
	case "watttime":
		if cfg.Energy.Username == "" || cfg.Energy.Password == "" {
			klog.Warning("WattTime credentials not provided, falling back to mock provider")
			return energy.NewMockProvider(), nil
		}
		provider, err = energy.NewWattTimeClient(cfg.Energy.Username, cfg.Energy.Password, cfg.Energy.DefaultRegion)
	case "electricitymaps":
		if cfg.Energy.APIKey == "" {
			klog.Warning("ElectricityMaps API key not provided, falling back to mock provider")
			return energy.NewMockProvider(), nil
		}
		provider, err = energy.NewElectricityMapsClient(cfg.Energy.APIKey, cfg.Energy.DefaultRegion)
	default:
		klog.Warning("Unknown energy provider, falling back to mock provider")
		return energy.NewMockProvider(), nil
	}

	if err != nil {
		klog.Warningf("Error creating energy provider: %v, falling back to mock provider", err)
		return energy.NewMockProvider(), nil
	}

	// Wrap with cache
	return energy.NewCachedProvider(provider, cfg.GetCacheTTL()), nil
}
