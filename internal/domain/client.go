package pricing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"github.com/google/uuid"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
}

type PriceResponse struct {
	ProductID uuid.UUID `json:"product_id"`
	Price     float64   `json:"price"`
	Currency  string    `json:"currency"`
	ValidFrom time.Time `json:"valid_from"`
	ValidTo   time.Time `json:"valid_to"`
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		timeout: 30 * time.Second,
	}
}

func (c *Client) GetPrice(ctx context.Context, tenantID, productID uuid.UUID) (float64, error) {
	url := fmt.Sprintf("%s/v1/pricing/product/%s", c.baseURL, productID)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, err
	}
	
	req.Header.Set("X-Tenant-ID", tenantID.String())
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("pricing service returned status %d", resp.StatusCode)
	}
	
	var priceResp PriceResponse
	if err := json.NewDecoder(resp.Body).Decode(&priceResp); err != nil {
		return 0, err
	}
	
	return priceResp.Price, nil
}