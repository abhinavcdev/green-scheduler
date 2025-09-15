package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v2"
	"k8s.io/klog/v2"
)

// Config represents the main configuration for the Green Scheduler
type Config struct {
	Energy   EnergyConfig            `yaml:"energy"`
	Regions  map[string]RegionConfig `yaml:"regions"`
	Metrics  MetricsConfig           `yaml:"metrics"`
	Logging  LoggingConfig           `yaml:"logging"`
}

// EnergyConfig contains configuration for energy data providers
type EnergyConfig struct {
	Provider         string  `yaml:"provider"`          // "watttime" or "electricitymaps"
	APIKey           string  `yaml:"apiKey"`
	Username         string  `yaml:"username"`          // For WattTime
	Password         string  `yaml:"password"`          // For WattTime
	DefaultRegion    string  `yaml:"defaultRegion"`
	DefaultThreshold float64 `yaml:"defaultThreshold"`  // gCO2eq/kWh
	CacheTTL         string  `yaml:"cacheTTL"`
}

// RegionConfig contains region-specific configuration
type RegionConfig struct {
	CarbonThreshold float64 `yaml:"carbonThreshold"`
	TimeZone        string  `yaml:"timeZone"`
}

// MetricsConfig contains configuration for metrics collection
type MetricsConfig struct {
	Enabled bool   `yaml:"enabled"`
	Port    int    `yaml:"port"`
	Path    string `yaml:"path"`
}

// LoggingConfig contains configuration for logging
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"` // "text" or "json"
}

// Load loads configuration from a file
func Load(path string) (*Config, error) {
	klog.Infof("Loading configuration from %s", path)
	
	data, err := os.ReadFile(path)
	if err != nil {
		// If file doesn't exist, try to load from environment variables
		if os.IsNotExist(err) {
			klog.Warningf("Config file %s not found, using default configuration", path)
			return loadDefaultConfig(), nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults for any missing values
	setDefaults(&config)

	klog.Infof("Configuration loaded successfully")
	return &config, nil
}

// loadDefaultConfig creates a default configuration
func loadDefaultConfig() *Config {
	config := &Config{
		Energy: EnergyConfig{
			Provider:         "watttime",
			DefaultRegion:    "US-ERCOT",
			DefaultThreshold: 400, // reasonable default gCO2eq/kWh
			CacheTTL:         "10m",
		},
		Regions: map[string]RegionConfig{
			"US-ERCOT": {
				CarbonThreshold: 400,
				TimeZone:        "America/Chicago",
			},
			"US-CAISO": {
				CarbonThreshold: 300,
				TimeZone:        "America/Los_Angeles",
			},
			"US-PJM": {
				CarbonThreshold: 450,
				TimeZone:        "America/New_York",
			},
		},
		Metrics: MetricsConfig{
			Enabled: true,
			Port:    8080,
			Path:    "/metrics",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}

	// Check for environment variables
	if provider := os.Getenv("GCS_ENERGY_PROVIDER"); provider != "" {
		config.Energy.Provider = provider
	}
	if apiKey := os.Getenv("GCS_API_KEY"); apiKey != "" {
		config.Energy.APIKey = apiKey
	}
	if username := os.Getenv("GCS_USERNAME"); username != "" {
		config.Energy.Username = username
	}
	if password := os.Getenv("GCS_PASSWORD"); password != "" {
		config.Energy.Password = password
	}
	if region := os.Getenv("GCS_DEFAULT_REGION"); region != "" {
		config.Energy.DefaultRegion = region
	}

	return config
}

// setDefaults sets default values for any missing configuration
func setDefaults(config *Config) {
	if config.Energy.DefaultThreshold == 0 {
		config.Energy.DefaultThreshold = 400 // reasonable default gCO2eq/kWh
	}

	if config.Energy.CacheTTL == "" {
		config.Energy.CacheTTL = "10m"
	}

	if config.Energy.DefaultRegion == "" {
		config.Energy.DefaultRegion = "US-ERCOT"
	}

	if config.Metrics.Port == 0 {
		config.Metrics.Port = 8080
	}

	if config.Metrics.Path == "" {
		config.Metrics.Path = "/metrics"
	}

	if config.Logging.Level == "" {
		config.Logging.Level = "info"
	}

	if config.Logging.Format == "" {
		config.Logging.Format = "text"
	}

	// Ensure we have at least one region configuration
	if config.Regions == nil {
		config.Regions = make(map[string]RegionConfig)
	}

	if _, exists := config.Regions[config.Energy.DefaultRegion]; !exists {
		config.Regions[config.Energy.DefaultRegion] = RegionConfig{
			CarbonThreshold: config.Energy.DefaultThreshold,
			TimeZone:        "UTC",
		}
	}
}

// GetCacheTTL returns the cache TTL as a duration
func (c *Config) GetCacheTTL() time.Duration {
	duration, err := time.ParseDuration(c.Energy.CacheTTL)
	if err != nil {
		klog.Warningf("Invalid cache TTL %s, using default of 10 minutes", c.Energy.CacheTTL)
		return 10 * time.Minute
	}
	return duration
}
