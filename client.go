package impulsemail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
	sdkUserAgent   = "impulsemail-go/0.1.0"
)

// APIError represents a non-2xx response returned by the mail API.
type APIError struct {
	StatusCode int
	Code       string
	Detail     string
	Body       []byte
	Headers    http.Header
	RetryAfter int
}

func (e *APIError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s (HTTP %d)", e.Code, e.Detail, e.StatusCode)
	}
	return fmt.Sprintf("%s (HTTP %d)", e.Code, e.StatusCode)
}

// Option customizes a Client.
type Option func(*Client)

// WithTimeout configures the default HTTP client timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			c.httpClient.Timeout = d
		}
	}
}

// WithHTTPClient replaces the underlying *http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithHeaders adds default headers sent on every request.
func WithHeaders(headers map[string]string) Option {
	return func(c *Client) {
		for k, v := range headers {
			c.defaultHeaders[k] = v
		}
	}
}

// Client is the top-level client for the ImpulseMail HTTP API and webhooks.
type Client struct {
	apiKey         string
	baseURL        string
	httpClient     *http.Client
	defaultHeaders map[string]string

	Emails    *EmailsService
	Templates *TemplatesService
	Domains   *DomainsService
	Webhooks  *WebhooksService
}

// NewClient constructs a Client with explicit apiKey and baseURL (falling back to
// IMPULSEMAIL_API_KEY and IMPULSEMAIL_BASE_URL when empty).
func NewClient(apiKey, baseURL string, opts ...Option) (*Client, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		key = strings.TrimSpace(os.Getenv("IMPULSEMAIL_API_KEY"))
	}
	rawURL := strings.TrimSpace(baseURL)
	if rawURL == "" {
		rawURL = strings.TrimSpace(os.Getenv("IMPULSEMAIL_BASE_URL"))
	}
	if rawURL == "" {
		rawURL = "https://api.impulsemail.io"
	}
	if key == "" {
		return nil, errors.New("api key is required (pass apiKey or set IMPULSEMAIL_API_KEY)")
	}

	c := &Client{
		apiKey:         key,
		baseURL:        normalizeBaseURL(rawURL),
		httpClient:     &http.Client{Timeout: defaultTimeout},
		defaultHeaders: map[string]string{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	c.Emails = &EmailsService{client: c}
	c.Templates = &TemplatesService{client: c}
	c.Domains = &DomainsService{client: c}
	c.Webhooks = &WebhooksService{}
	return c, nil
}

// NewClientFromEnv constructs a Client using IMPULSEMAIL_API_KEY and IMPULSEMAIL_BASE_URL.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	return NewClient("", "", opts...)
}

func normalizeBaseURL(raw string) string {
	clean := strings.TrimRight(strings.TrimSpace(raw), "/")
	if strings.HasSuffix(clean, "/v1") {
		clean = strings.TrimRight(strings.TrimSuffix(clean, "/v1"), "/")
	}
	return clean
}

func (c *Client) doRequest(
	ctx context.Context,
	method string,
	path string,
	body any,
	extraHeaders map[string]string,
	out any,
) error {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", sdkUserAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.defaultHeaders {
		req.Header.Set(k, v)
	}
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			Code:       fmt.Sprintf("http_%d", resp.StatusCode),
			Body:       respBytes,
			Headers:    resp.Header.Clone(),
		}
		if ra := strings.TrimSpace(resp.Header.Get("Retry-After")); ra != "" {
			if n, convErr := strconv.Atoi(ra); convErr == nil {
				apiErr.RetryAfter = n
			}
		}
		var errPayload struct {
			Error  string `json:"error"`
			Detail string `json:"detail"`
		}
		if json.Unmarshal(respBytes, &errPayload) == nil {
			if errPayload.Error != "" {
				apiErr.Code = errPayload.Error
			}
			apiErr.Detail = errPayload.Detail
		} else {
			apiErr.Detail = strings.TrimSpace(string(respBytes))
		}
		return apiErr
	}

	if out != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
