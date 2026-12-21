package impulsemail

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultWebhookToleranceSeconds is the default 5-minute replay window.
	DefaultWebhookToleranceSeconds = 300
	webhookSignaturePrefix         = "sha256="
)

// Webhook represents a configured HTTPS webhook endpoint.
type Webhook struct {
	ID                  int64    `json:"id"`
	URL                 string   `json:"url"`
	Events              []string `json:"events"`
	Status              string   `json:"status,omitempty"`
	Secret              string   `json:"secret,omitempty"`
	ConsecutiveFailures int64    `json:"consecutive_failures,omitempty"`
	LastSuccessAt       *string  `json:"last_success_at,omitempty"`
	LastFailureAt       *string  `json:"last_failure_at,omitempty"`
	LastFailureCode     *string  `json:"last_failure_code,omitempty"`
	CreatedAt           string   `json:"created_at,omitempty"`
	UpdatedAt           string   `json:"updated_at,omitempty"`
}

// WebhookListResponse is returned by GET /v1/webhooks.
type WebhookListResponse struct {
	Webhooks []Webhook `json:"webhooks"`
	Total    int       `json:"total,omitempty"`
}

// WebhookUpdateRequest holds fields for PATCH /v1/webhooks/{id}.
type WebhookUpdateRequest struct {
	URL    string   `json:"url,omitempty"`
	Events []string `json:"events,omitempty"`
}

// WebhookDeleteResponse is returned by DELETE /v1/webhooks/{id}.
type WebhookDeleteResponse struct {
	ID      int64 `json:"id"`
	Deleted bool  `json:"deleted"`
}

// WebhookTestResponse is returned by POST /v1/webhooks/{id}/test.
type WebhookTestResponse struct {
	ID         int64  `json:"id,omitempty"`
	Delivered  bool   `json:"delivered"`
	StatusCode *int   `json:"status_code,omitempty"`
	LatencyMS  int    `json:"latency_ms,omitempty"`
	Error      string `json:"error,omitempty"`
}

// WebhookDelivery represents a single recorded webhook delivery attempt.
type WebhookDelivery struct {
	ID              int64  `json:"id"`
	WebhookID       int64  `json:"webhook_id"`
	DeliveryUID     string `json:"delivery_uid,omitempty"`
	EventType       string `json:"event_type"`
	URL             string `json:"url,omitempty"`
	StatusCode      int    `json:"status_code"`
	OK              bool   `json:"ok"`
	LatencyMS       int    `json:"latency_ms,omitempty"`
	ResponseSnippet string `json:"response_snippet,omitempty"`
	ErrorText       string `json:"error_text,omitempty"`
	IsReplay        bool   `json:"is_replay,omitempty"`
	ReplayedFromID  *int64 `json:"replayed_from_id,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
}

// WebhookDeliveryListResponse is returned by GET /v1/webhooks/{id}/deliveries.
type WebhookDeliveryListResponse struct {
	Deliveries []WebhookDelivery `json:"deliveries"`
	Total      int               `json:"total,omitempty"`
}

// WebhookReplayResponse is returned by webhook delivery/event replay endpoints.
type WebhookReplayResponse struct {
	OK         bool             `json:"ok,omitempty"`
	Delivered  bool             `json:"delivered,omitempty"`
	StatusCode *int             `json:"status_code,omitempty"`
	DeliveryID int64            `json:"delivery_id,omitempty"`
	Delivery   *WebhookDelivery `json:"delivery,omitempty"`
}

// SignWebhook computes the X-Impulse-Signature header value (`sha256=<hex>`)
// matching the mail gateway's `webhook_signature()` function:
// HMAC-SHA256(secret, "<timestamp>." + rawBody).
func SignWebhook(rawBody []byte, timestamp int64, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	mac.Write([]byte{'.'})
	mac.Write(rawBody)
	return webhookSignaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhook verifies a webhook signature using constant-time comparison and
// a replay window of toleranceSeconds (pass DefaultWebhookToleranceSeconds for the 300-second default).
func VerifyWebhook(rawBody []byte, timestamp, signature, secret string, toleranceSeconds int) bool {
	return VerifyWebhookAt(rawBody, timestamp, signature, secret, toleranceSeconds, time.Now().Unix())
}

// VerifyWebhookAt verifies a webhook signature against an explicit current Unix timestamp (useful in tests).
func VerifyWebhookAt(rawBody []byte, timestamp, signature, secret string, toleranceSeconds int, nowUnix int64) bool {
	trimmedSig := strings.TrimSpace(signature)
	if secret == "" || !strings.HasPrefix(trimmedSig, webhookSignaturePrefix) {
		return false
	}
	tsStr := strings.TrimSpace(timestamp)
	if tsStr == "" {
		return false
	}
	for i := 0; i < len(tsStr); i++ {
		if tsStr[i] < '0' || tsStr[i] > '9' {
			return false
		}
	}
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil || ts <= 0 {
		return false
	}
	if toleranceSeconds <= 0 {
		return false
	}
	diff := nowUnix - ts
	if diff < 0 {
		diff = -diff
	}
	if diff > int64(toleranceSeconds) {
		return false
	}

	expected := SignWebhook(rawBody, ts, secret)
	return hmac.Equal([]byte(expected), []byte(trimmedSig))
}

// VerifyWebhookHeaders verifies X-Impulse-Timestamp and X-Impulse-Signature from an http.Header.
func VerifyWebhookHeaders(rawBody []byte, headers http.Header, secret string, toleranceSeconds int) bool {
	return VerifyWebhook(
		rawBody,
		headers.Get("X-Impulse-Timestamp"),
		headers.Get("X-Impulse-Signature"),
		secret,
		toleranceSeconds,
	)
}

// WebhooksService exposes webhook CRUD, delivery replay, and signature helpers on Client.Webhooks.
type WebhooksService struct {
	client *Client
}

func (w *WebhooksService) requireClient() (*Client, error) {
	if w.client == nil {
		return nil, errors.New("webhook API methods require a Client instance")
	}
	return w.client, nil
}

// List returns configured webhook endpoints via GET /v1/webhooks.
func (w *WebhooksService) List(ctx context.Context) (*WebhookListResponse, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	var out WebhookListResponse
	if err := c.doRequest(ctx, http.MethodGet, "/v1/webhooks", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create registers a webhook endpoint via POST /v1/webhooks.
func (w *WebhooksService) Create(ctx context.Context, hookURL string, events []string) (*Webhook, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"url": hookURL}
	if events != nil {
		payload["events"] = events
	}
	var out Webhook
	if err := c.doRequest(ctx, http.MethodPost, "/v1/webhooks", payload, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get fetches a webhook endpoint via GET /v1/webhooks/{id}.
func (w *WebhooksService) Get(ctx context.Context, id int64) (*Webhook, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	seg, err := safeIntID(id, "webhook id")
	if err != nil {
		return nil, err
	}
	var out Webhook
	if err := c.doRequest(ctx, http.MethodGet, "/v1/webhooks/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update modifies a webhook endpoint via PATCH /v1/webhooks/{id}.
func (w *WebhooksService) Update(ctx context.Context, id int64, req WebhookUpdateRequest) (*Webhook, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	seg, err := safeIntID(id, "webhook id")
	if err != nil {
		return nil, err
	}
	var out Webhook
	if err := c.doRequest(ctx, http.MethodPatch, "/v1/webhooks/"+seg, req, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a webhook endpoint via DELETE /v1/webhooks/{id}.
func (w *WebhooksService) Delete(ctx context.Context, id int64) (*WebhookDeleteResponse, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	seg, err := safeIntID(id, "webhook id")
	if err != nil {
		return nil, err
	}
	var out WebhookDeleteResponse
	if err := c.doRequest(ctx, http.MethodDelete, "/v1/webhooks/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Test sends a signed test event via POST /v1/webhooks/{id}/test.
func (w *WebhooksService) Test(ctx context.Context, id int64, eventType ...string) (*WebhookTestResponse, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	seg, err := safeIntID(id, "webhook id")
	if err != nil {
		return nil, err
	}
	payload := map[string]any{}
	if len(eventType) > 0 && eventType[0] != "" {
		payload["event_type"] = eventType[0]
	}
	var out WebhookTestResponse
	if err := c.doRequest(ctx, http.MethodPost, "/v1/webhooks/"+seg+"/test", payload, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListDeliveries lists recent delivery attempts via GET /v1/webhooks/{id}/deliveries.
func (w *WebhooksService) ListDeliveries(ctx context.Context, id int64, limit ...int) (*WebhookDeliveryListResponse, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	seg, err := safeIntID(id, "webhook id")
	if err != nil {
		return nil, err
	}
	path := "/v1/webhooks/" + seg + "/deliveries"
	if len(limit) > 0 && limit[0] > 0 {
		path += fmt.Sprintf("?limit=%d", limit[0])
	}
	var out WebhookDeliveryListResponse
	if err := c.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReplayDelivery replays a recorded delivery via POST /v1/webhooks/deliveries/{deliveryId}/replay.
func (w *WebhooksService) ReplayDelivery(ctx context.Context, deliveryID int64) (*WebhookReplayResponse, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	seg, err := safeIntID(deliveryID, "delivery id")
	if err != nil {
		return nil, err
	}
	var out WebhookReplayResponse
	if err := c.doRequest(ctx, http.MethodPost, "/v1/webhooks/deliveries/"+seg+"/replay", map[string]any{}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReplayEvent replays an event to a webhook via POST /v1/webhooks/{id}/replay-event.
func (w *WebhooksService) ReplayEvent(ctx context.Context, id int64, eventUID string) (*WebhookReplayResponse, error) {
	c, err := w.requireClient()
	if err != nil {
		return nil, err
	}
	seg, err := safeIntID(id, "webhook id")
	if err != nil {
		return nil, err
	}
	cleanUID := strings.TrimSpace(eventUID)
	if cleanUID == "" {
		return nil, errors.New("invalid event_uid")
	}
	var out WebhookReplayResponse
	if err := c.doRequest(ctx, http.MethodPost, "/v1/webhooks/"+seg+"/replay-event", map[string]any{"event_uid": cleanUID}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Verify verifies a signed webhook delivery with constant-time comparison and replay check.
func (w *WebhooksService) Verify(rawBody []byte, timestamp, signature, secret string, toleranceSeconds int) bool {
	return VerifyWebhook(rawBody, timestamp, signature, secret, toleranceSeconds)
}

// VerifyAt verifies a signed webhook delivery against an explicit Unix timestamp.
func (w *WebhooksService) VerifyAt(rawBody []byte, timestamp, signature, secret string, toleranceSeconds int, nowUnix int64) bool {
	return VerifyWebhookAt(rawBody, timestamp, signature, secret, toleranceSeconds, nowUnix)
}

// VerifyHeaders verifies X-Impulse-Timestamp and X-Impulse-Signature from an http.Header.
func (w *WebhooksService) VerifyHeaders(rawBody []byte, headers http.Header, secret string, toleranceSeconds int) bool {
	return VerifyWebhookHeaders(rawBody, headers, secret, toleranceSeconds)
}

// Sign computes the X-Impulse-Signature value for a payload and timestamp.
func (w *WebhooksService) Sign(rawBody []byte, timestamp int64, secret string) string {
	return SignWebhook(rawBody, timestamp, secret)
}
