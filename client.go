package impulsemail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
	sdkUserAgent   = "impulsemail-go/0.2.0"
)

var domainRE = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+(?:[a-z]{2,63}|xn--[a-z0-9-]{2,59})$`)

func safePathSegment(val, label string) (string, error) {
	clean := strings.TrimSpace(val)
	if clean == "" || len(clean) > 254 || strings.Contains(clean, "..") || strings.ContainsAny(clean, "/\\") {
		return "", fmt.Errorf("invalid %s", label)
	}
	for i := 0; i < len(clean); i++ {
		if clean[i] < 0x20 || clean[i] == 0x7f {
			return "", fmt.Errorf("invalid %s", label)
		}
	}
	return url.PathEscape(clean), nil
}

func safeDomain(domain string) (string, error) {
	clean := strings.ToLower(strings.TrimRight(strings.TrimSpace(domain), "."))
	if clean == "" || len(clean) > 253 || strings.Contains(clean, "..") || strings.ContainsAny(clean, "/\\") || !domainRE.MatchString(clean) {
		return "", errors.New("invalid domain name")
	}
	return url.PathEscape(clean), nil
}

func safeIntID(id int64, label string) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("invalid %s", label)
	}
	return strconv.FormatInt(id, 10), nil
}

// HealthResponse is returned by GET /healthz.
type HealthResponse struct {
	OK      bool   `json:"ok,omitempty"`
	Status  string `json:"status,omitempty"`
	Version string `json:"version,omitempty"`
}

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

// WithAllowInsecureHTTP explicitly permits non-HTTPS base URLs on non-loopback hosts.
func WithAllowInsecureHTTP(allow bool) Option {
	return func(c *Client) {
		c.allowInsecureHTTP = allow
	}
}

// Client is the top-level client for the ImpulseMail HTTP API and webhooks.
type Client struct {
	// apiKey is stored behind a closure rather than a plain string field so
	// reflection-based formatting (e.g. fmt.Sprintf("%+v", outerStruct) when
	// Client is held in an unexported field) can never reveal the key.
	apiKey            func() string
	baseURL           string
	allowInsecureHTTP bool
	httpClient        *http.Client
	defaultHeaders    map[string]string

	Emails       *EmailsService
	Templates    *TemplatesService
	Domains      *DomainsService
	Webhooks     *WebhooksService
	Events       *EventsService
	Suppressions *SuppressionsService
	DMARC        *DMARCService
	Settings     *SettingsService
	Reports      *ReportsService
	Testing      *TestingService
	Credentials  *CredentialsService
	Inbound      *InboundService
	Team         *TeamService
}

// String redacts apiKey when formatted with %s or %v (for both Client values and *Client pointers).
func (c Client) String() string {
	return fmt.Sprintf("impulsemail.Client{baseURL:%q, apiKey:\"[REDACTED]\"}", c.baseURL)
}

// GoString redacts apiKey when formatted with %#v (for both Client values and *Client pointers).
func (c Client) GoString() string {
	return fmt.Sprintf("impulsemail.Client{baseURL:%q, apiKey:\"[REDACTED]\"}", c.baseURL)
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

	secretKey := key
	c := &Client{
		apiKey:  func() string { return secretKey },
		baseURL: normalizeBaseURL(rawURL),
		httpClient: &http.Client{
			Timeout: defaultTimeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return errors.New("impulsemail client refuses HTTP redirects to prevent credential leakage")
			},
		},
		defaultHeaders: map[string]string{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	if err := validateBaseURL(c.baseURL, c.allowInsecureHTTP); err != nil {
		return nil, err
	}

	c.Emails = &EmailsService{client: c}
	c.Templates = &TemplatesService{client: c}
	c.Domains = &DomainsService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.Events = &EventsService{client: c}
	c.Suppressions = &SuppressionsService{client: c}
	c.DMARC = &DMARCService{client: c}
	c.Settings = &SettingsService{client: c}
	c.Reports = &ReportsService{client: c}
	c.Testing = &TestingService{client: c}
	c.Credentials = &CredentialsService{client: c}
	c.Inbound = &InboundService{client: c}
	c.Team = &TeamService{client: c}
	return c, nil
}

// NewClientFromEnv constructs a Client using IMPULSEMAIL_API_KEY and IMPULSEMAIL_BASE_URL.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	return NewClient("", "", opts...)
}

// Health checks gateway health via GET /healthz.
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var out HealthResponse
	if err := c.doRequest(ctx, http.MethodGet, "/healthz", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func normalizeBaseURL(raw string) string {
	clean := strings.TrimRight(strings.TrimSpace(raw), "/")
	if strings.HasSuffix(clean, "/v1") {
		clean = strings.TrimRight(strings.TrimSuffix(clean, "/v1"), "/")
	}
	return clean
}

func validateBaseURL(clean string, allowInsecureHTTP bool) error {
	u, err := url.Parse(clean)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("invalid baseURL %q", clean)
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	isLoopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if scheme != "https" {
		if !(scheme == "http" && (isLoopback || allowInsecureHTTP)) {
			return errors.New("baseURL must use https:// (pass WithAllowInsecureHTTP(true) only for local development)")
		}
	}
	return nil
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
	apiKey := ""
	if c.apiKey != nil {
		apiKey = c.apiKey()
	}
	if apiKey == "" {
		return errors.New("api key is missing on client")
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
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
