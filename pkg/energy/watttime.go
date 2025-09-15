package energy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"k8s.io/klog/v2"
)

const (
	WattTimeBaseURL = "https://api2.watttime.org"
	WattTimeVersion = "v2"
)

// WattTimeClient implements the Provider interface for WattTime API
type WattTimeClient struct {
	httpClient    *http.Client
	username      string
	password      string
	defaultRegion string
	token         string
	tokenExpiry   time.Time
}

type wattTimeAuthResponse struct {
	Token string `json:"token"`
}

type wattTimeIndexResponse struct {
	BA      string    `json:"ba"`
	Percent int       `json:"percent"`
	MOER    float64   `json:"moer"`
	Point   time.Time `json:"point_time"`
}

// NewWattTimeClient creates a new WattTime API client
func NewWattTimeClient(username, password, defaultRegion string) (*WattTimeClient, error) {
	client := &WattTimeClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		username:      username,
		password:      password,
		defaultRegion: defaultRegion,
	}

	// Authenticate on creation
	if err := client.authenticate(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to authenticate with WattTime: %w", err)
	}

	return client, nil
}

// authenticate gets a token from the WattTime API
func (w *WattTimeClient) authenticate(ctx context.Context) error {
	authData := map[string]string{
		"username": w.username,
		"password": w.password,
	}

	jsonData, err := json.Marshal(authData)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/%s/login", WattTimeBaseURL, WattTimeVersion),
		bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("authentication failed: status %d", resp.StatusCode)
	}

	var authResp wattTimeAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return err
	}

	w.token = authResp.Token
	w.tokenExpiry = time.Now().Add(24 * time.Hour) // Tokens typically expire in 24h

	klog.V(4).Infof("Successfully authenticated with WattTime API")
	return nil
}

// GetCarbonIntensity gets the current carbon intensity for a region
func (w *WattTimeClient) GetCarbonIntensity(ctx context.Context, region string) (*CarbonIntensity, error) {
	if region == "" {
		region = w.defaultRegion
	}

	// Check if token needs refresh
	if time.Now().After(w.tokenExpiry.Add(-5 * time.Minute)) {
		if err := w.authenticate(ctx); err != nil {
			return nil, fmt.Errorf("failed to refresh token: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/%s/index", WattTimeBaseURL, WattTimeVersion), nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("ba", region)
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Authorization", "Bearer "+w.token)

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed: status %d", resp.StatusCode)
	}

	var indexResp wattTimeIndexResponse
	if err := json.NewDecoder(resp.Body).Decode(&indexResp); err != nil {
		return nil, err
	}

	return &CarbonIntensity{
		Value:     indexResp.MOER,
		Timestamp: indexResp.Point,
		Region:    region,
		Source:    "watttime",
	}, nil
}

// IsOptimalTime checks if the current time is optimal for scheduling
func (w *WattTimeClient) IsOptimalTime(ctx context.Context, region string, threshold float64) (bool, error) {
	intensity, err := w.GetCarbonIntensity(ctx, region)
	if err != nil {
		return false, err
	}

	return intensity.Value <= threshold, nil
}

// GetRegions returns the list of supported regions
func (w *WattTimeClient) GetRegions(ctx context.Context) ([]string, error) {
	// Check if token needs refresh
	if time.Now().After(w.tokenExpiry.Add(-5 * time.Minute)) {
		if err := w.authenticate(ctx); err != nil {
			return nil, fmt.Errorf("failed to refresh token: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/%s/ba-from-loc", WattTimeBaseURL, WattTimeVersion), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+w.token)

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed: status %d", resp.StatusCode)
	}

	// In a real implementation, we would parse the full response
	// For now, we return a simplified list of common regions
	return []string{"US-ERCOT", "US-CAISO", "US-PJM", "US-NYISO", "US-MISO"}, nil
}
