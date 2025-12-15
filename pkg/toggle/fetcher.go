package toggle

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Fetcher defines how to retrieve the feature configuration
type Fetcher interface {
	Fetch() (map[string]interface{}, error)
}

// HTTPFetcher fetches features from a URL
type HTTPFetcher struct {
	URL    string
	Client *http.Client
}

func NewHTTPFetcher(url string) *HTTPFetcher {
	return &HTTPFetcher{
		URL: url,
		Client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (f *HTTPFetcher) Fetch() (map[string]interface{}, error) {
	resp, err := f.Client.Get(f.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch features: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	var features map[string]interface{}
	if err := json.Unmarshal(body, &features); err != nil {
		return nil, fmt.Errorf("failed to parse json: %w", err)
	}

	return features, nil
}
