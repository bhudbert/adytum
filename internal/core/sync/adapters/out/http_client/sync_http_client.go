package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"adytum/internal/core/sync/domain"
)

type HTTPClient struct {
	client *http.Client
	hubURL string
	apiKey string
	mu     sync.RWMutex
}

func NewHTTPClient(hubURL, apiKey string, timeout time.Duration) *HTTPClient {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &HTTPClient{
		client: &http.Client{Timeout: timeout},
		hubURL: strings.TrimRight(hubURL, "/"),
		apiKey: apiKey,
	}
}

func (c *HTTPClient) SetHubURL(url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hubURL = strings.TrimRight(url, "/")
}

func (c *HTTPClient) SetAPIKey(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.apiKey = key
}

func (c *HTTPClient) PostSync(ctx context.Context, payload *domain.SyncPayload) (*domain.SyncPayload, error) {
	c.mu.RLock()
	hubURL := c.hubURL
	apiKey := c.apiKey
	c.mu.RUnlock()

	if hubURL == "" {
		return nil, errors.New("URL du serveur Hub manquante")
	}

	endpoint := hubURL + "/api/v1/sync"

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal sync payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("create sync request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send sync request to %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read sync response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(bodyBytes, &errResp) == nil && errResp.Error != "" {
			return nil, fmt.Errorf("hub returned status %d: %s", resp.StatusCode, errResp.Error)
		}
		return nil, fmt.Errorf("hub returned unexpected status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var responsePayload domain.SyncPayload
	if err := json.Unmarshal(bodyBytes, &responsePayload); err != nil {
		return nil, fmt.Errorf("unmarshal sync response payload: %w", err)
	}

	return &responsePayload, nil
}
