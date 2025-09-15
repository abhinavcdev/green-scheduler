package energy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"k8s.io/klog/v2"
)

const (
	ElectricityMapsBaseURL = "https://api.electricitymap.org"
	ElectricityMapsVersion = "v3"
)

// ElectricityMapsClient implements the Provider interface for ElectricityMaps API
type ElectricityMapsClient struct {
	httpClient    *http.Client
	apiKey        string
	defaultRegion string
}

type electricityMapsResponse struct {
	CarbonIntensity float64   `json:"carbonIntensity"`
	Datetime        time.Time `json:"datetime"`
	ZoneID          string    `json:"zoneId"`
}

// NewElectricityMapsClient creates a new ElectricityMaps API client
func NewElectricityMapsClient(apiKey, defaultRegion string) (*ElectricityMapsClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API key is required for ElectricityMaps")
	}

	client := &ElectricityMapsClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		apiKey:        apiKey,
		defaultRegion: defaultRegion,
	}

	return client, nil
}

// GetCarbonIntensity gets the current carbon intensity for a region
func (e *ElectricityMapsClient) GetCarbonIntensity(ctx context.Context, region string) (*CarbonIntensity, error) {
	if region == "" {
		region = e.defaultRegion
	}

	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/%s/carbon-intensity/latest", ElectricityMapsBaseURL, ElectricityMapsVersion), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("zone", region)
	req.URL.RawQuery = q.Encode()

	req.Header.Set("auth-token", e.apiKey)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed: status %d", resp.StatusCode)
	}

	var emResp electricityMapsResponse
	if err := json.NewDecoder(resp.Body).Decode(&emResp); err != nil {
		return nil, err
	}

	return &CarbonIntensity{
		Value:     emResp.CarbonIntensity,
		Timestamp: emResp.Datetime,
		Region:    region,
		Source:    "electricitymaps",
	}, nil
}

// IsOptimalTime checks if the current time is optimal for scheduling
func (e *ElectricityMapsClient) IsOptimalTime(ctx context.Context, region string, threshold float64) (bool, error) {
	intensity, err := e.GetCarbonIntensity(ctx, region)
	if err != nil {
		return false, err
	}

	return intensity.Value <= threshold, nil
}

// GetRegions returns the list of supported regions
func (e *ElectricityMapsClient) GetRegions(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/%s/zones", ElectricityMapsBaseURL, ElectricityMapsVersion), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("auth-token", e.apiKey)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed: status %d", resp.StatusCode)
	}

	// In a real implementation, we would parse the full response
	// For now, we return a simplified list of common regions
	klog.V(4).Info("Retrieved regions from ElectricityMaps API")
	return []string{
		"DE", "FR", "GB", "IT", "ES", "NL", "BE", "DK", "SE", "NO",
		"US-ERCOT", "US-CAISO", "US-PJM", "US-NYISO", "US-MISO",
	}, nil
}
