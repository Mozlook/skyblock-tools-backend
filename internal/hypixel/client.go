package hypixel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type ClientOptions struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
}

type APIError struct {
	StatusCode         int
	Message            string
	Body               string
	RateLimitLimit     string
	RateLimitRemaining string
	RateLimitReset     string
}

func (e *APIError) Error() string {
	if e.StatusCode == 0 {
		return e.Message
	}
	return fmt.Sprintf("hypixel api error: status=%d message=%s", e.StatusCode, e.Message)
}

func NewClient(opts ClientOptions) *Client {
	baseURL := strings.TrimRight(opts.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.hypixel.net"
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 8 * time.Second
	}

	return &Client{
		baseURL: baseURL,
		apiKey:  opts.APIKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetSkyBlockElection(ctx context.Context) (*ElectionResponse, error) {
	var out ElectionResponse
	if err := c.getJSON(ctx, "/v2/resources/skyblock/election", &out); err != nil {
		return nil, err
	}

	if !out.Success {
		message := out.Cause
		if message == "" {
			message = "hypixel returned success=false"
		}
		return nil, &APIError{Message: message}
	}

	return &out, nil
}

func (c *Client) getJSON(ctx context.Context, path string, target any) error {
	url := c.baseURL + path

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("API-Key", c.apiKey)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return &APIError{
			StatusCode:         res.StatusCode,
			Message:            res.Status,
			Body:               string(bodyBytes),
			RateLimitLimit:     res.Header.Get("RateLimit-Limit"),
			RateLimitRemaining: res.Header.Get("RateLimit-Remaining"),
			RateLimitReset:     res.Header.Get("RateLimit-Reset"),
		}
	}

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}
