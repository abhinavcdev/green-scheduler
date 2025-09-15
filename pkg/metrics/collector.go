package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"k8s.io/klog/v2"
)

// Collector manages metrics for the Green Scheduler
type Collector struct {
	// Scheduling metrics
	schedulingDecisions *prometheus.CounterVec
	schedulingLatency   *prometheus.HistogramVec
	carbonIntensity     *prometheus.GaugeVec
	carbonSavings       *prometheus.CounterVec
	
	// System metrics
	schedulerHealth     prometheus.Gauge
	apiCalls           *prometheus.CounterVec
	cacheHits          *prometheus.CounterVec
}

// NewCollector creates a new metrics collector
func NewCollector() *Collector {
	return &Collector{
		schedulingDecisions: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "green_scheduler_decisions_total",
				Help: "Total number of scheduling decisions made",
			},
			[]string{"policy", "region", "decision", "reason"},
		),
		
		schedulingLatency: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name: "green_scheduler_latency_seconds",
				Help: "Time taken to make scheduling decisions",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"policy", "region"},
		),
		
		carbonIntensity: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "green_scheduler_carbon_intensity",
				Help: "Current carbon intensity by region (gCO2eq/kWh)",
			},
			[]string{"region", "source"},
		),
		
		carbonSavings: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "green_scheduler_carbon_savings_total",
				Help: "Estimated carbon savings from delayed scheduling (gCO2eq)",
			},
			[]string{"region", "policy"},
		),
		
		schedulerHealth: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "green_scheduler_health",
				Help: "Health status of the scheduler (1 = healthy, 0 = unhealthy)",
			},
		),
		
		apiCalls: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "green_scheduler_api_calls_total",
				Help: "Total number of energy API calls",
			},
			[]string{"provider", "status"},
		),
		
		cacheHits: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "green_scheduler_cache_total",
				Help: "Cache hit/miss statistics",
			},
			[]string{"type", "result"},
		),
	}
}

// Start starts the metrics server
func (c *Collector) Start(addr string) {
	c.schedulerHealth.Set(1)
	
	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/health", c.healthCheck)
	http.HandleFunc("/ready", c.readinessCheck)
	
	klog.Infof("Starting metrics server on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		klog.Fatalf("Failed to start metrics server: %v", err)
	}
}

// RecordSchedulingDecision records a scheduling decision
func (c *Collector) RecordSchedulingDecision(policy, region string, shouldSchedule bool, reason string) {
	decision := "defer"
	if shouldSchedule {
		decision = "schedule"
	}
	
	c.schedulingDecisions.WithLabelValues(policy, region, decision, reason).Inc()
}

// RecordSchedulingLatency records the latency of a scheduling decision
func (c *Collector) RecordSchedulingLatency(policy, region string, duration time.Duration) {
	c.schedulingLatency.WithLabelValues(policy, region).Observe(duration.Seconds())
}

// RecordCarbonIntensity records the carbon intensity for a region
func (c *Collector) RecordCarbonIntensity(region, source string, intensity float64) {
	c.carbonIntensity.WithLabelValues(region, source).Set(intensity)
}

// RecordCarbonSavings records the carbon savings from delayed scheduling
func (c *Collector) RecordCarbonSavings(region, policy string, savings float64) {
	c.carbonSavings.WithLabelValues(region, policy).Add(savings)
}

// RecordAPICall records an API call to an energy provider
func (c *Collector) RecordAPICall(provider, status string) {
	c.apiCalls.WithLabelValues(provider, status).Inc()
}

// RecordCacheResult records a cache hit or miss
func (c *Collector) RecordCacheResult(cacheType, result string) {
	c.cacheHits.WithLabelValues(cacheType, result).Inc()
}

// SetHealth sets the health status of the scheduler
func (c *Collector) SetHealth(healthy bool) {
	if healthy {
		c.schedulerHealth.Set(1)
	} else {
		c.schedulerHealth.Set(0)
	}
}

// healthCheck handles health check requests
func (c *Collector) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// readinessCheck handles readiness check requests
func (c *Collector) readinessCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ready"))
}
