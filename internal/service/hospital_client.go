package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/agnos/hospital-middleware/internal/model"
)

// HospitalClient is an HTTP client for the external Hospital A API.
// In production, this calls GET https://hospital-a.api.co.th/patient/search/{id}
// For development/testing, the base URL can be overridden or the client can be mocked.
type HospitalClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHospitalClient creates a new HospitalClient with the given base URL.
func NewHospitalClient(baseURL string) *HospitalClient {
	return &HospitalClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SearchByID calls the external Hospital A API to fetch patient information
// by national_id or passport_id.
func (c *HospitalClient) SearchByID(id string) (*model.HospitalAPIResponse, error) {
	url := fmt.Sprintf("%s/patient/search/%s", c.baseURL, id)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call hospital API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hospital API returned status %d", resp.StatusCode)
	}

	var patient model.HospitalAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&patient); err != nil {
		return nil, fmt.Errorf("failed to decode hospital API response: %w", err)
	}

	return &patient, nil
}
