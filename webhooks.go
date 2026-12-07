package impulsemail

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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
// a replay window of toleranceSeconds (defaulting to 300 when toleranceSeconds is omitted via VerifyWebhookDefault).
func VerifyWebhook(rawBody []byte, timestamp, signature, secret string, toleranceSeconds int) bool {
	return VerifyWebhookAt(rawBody, timestamp, signature, secret, toleranceSeconds, time.Now().Unix())
}

// VerifyWebhookAt verifies a webhook signature against an explicit current Unix timestamp (useful in tests).
func VerifyWebhookAt(rawBody []byte, timestamp, signature, secret string, toleranceSeconds int, nowUnix int64) bool {
	if secret == "" || !strings.HasPrefix(signature, webhookSignaturePrefix) {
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
	if toleranceSeconds < 0 {
		return false
	}
	if toleranceSeconds > 0 {
		diff := nowUnix - ts
		if diff < 0 {
			diff = -diff
		}
		if diff > int64(toleranceSeconds) {
			return false
		}
	}

	expected := SignWebhook(rawBody, ts, secret)
	return hmac.Equal([]byte(expected), []byte(strings.TrimSpace(signature)))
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

// WebhooksService exposes webhook helpers on Client.Webhooks.
type WebhooksService struct{}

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
