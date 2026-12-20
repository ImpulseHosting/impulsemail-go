package impulsemail

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type recordedReq struct {
	Method  string
	Path    string
	Headers http.Header
	RawBody string
	Body    map[string]any
}

type mockReply struct {
	Status  int
	Headers map[string]string
	Body    string
	Delay   time.Duration
}

func newMockServer(t *testing.T) (*httptest.Server, *sync.Mutex, *recordedReq, **mockReply) {
	t.Helper()
	var mu sync.Mutex
	var last recordedReq
	var next *mockReply

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var parsed map[string]any
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &parsed)
		}

		mu.Lock()
		last = recordedReq{
			Method:  r.Method,
			Path:    r.URL.Path,
			Headers: r.Header.Clone(),
			RawBody: string(raw),
			Body:    parsed,
		}
		custom := next
		next = nil
		mu.Unlock()

		if custom != nil {
			if custom.Delay > 0 {
				time.Sleep(custom.Delay)
			}
			for k, v := range custom.Headers {
				w.Header().Set(k, v)
			}
			if w.Header().Get("Content-Type") == "" {
				w.Header().Set("Content-Type", "application/json")
			}
			w.WriteHeader(custom.Status)
			_, _ = w.Write([]byte(custom.Body))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/send":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"message_uid":"m_go_01","accepted":1,"suppressed":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/send/batch":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"results":[{"index":0,"status":202,"message_uid":"m_b1","accepted":1}],"accepted":1,"failed":0}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/messages/m_go_01":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"message_uid":"m_go_01","events":[{"type":"delivered","ts":"2026-12-06T12:00:00Z"}]}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/messages/m_go_01/schedule":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"message_uid":"m_go_01","status":"cancelled"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/messages/m_go_01/resend":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"message_uid":"m_go_02","resent_from":"m_go_01","accepted":1,"suppressed":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/templates":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"templates":[{"slug":"welcome","name":"Welcome","subject":"Hi"}],"total":1}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/templates/welcome":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"slug":"welcome","name":"Welcome","subject":"Hi","html":"<p>Hi</p>","text":"Hi"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/templates":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"slug":"welcome","name":"Welcome","subject":"Hi","html":"<p>Hi</p>","text":"Hi"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/templates/welcome":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"slug":"welcome","deleted":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/domains":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domains":[{"domain":"example.com","status":"verified","verified":true}],"total":1}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not_found"}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &mu, &last, &next
}

func TestNewClientValidationAndEnv(t *testing.T) {
	t.Setenv("IMPULSEMAIL_API_KEY", "")
	t.Setenv("IMPULSEMAIL_BASE_URL", "")

	if _, err := NewClient("", "https://mail.example.com"); err == nil {
		t.Fatal("expected error for missing api key")
	}
	defaultClient, err := NewClient("imk_only", "")
	if err != nil {
		t.Fatalf("expected default baseURL when omitted, got error: %v", err)
	}
	if defaultClient.baseURL != "https://api.impulsemail.io" {
		t.Fatalf("expected default baseURL https://api.impulsemail.io, got %s", defaultClient.baseURL)
	}

	srv, mu, last, _ := newMockServer(t)
	t.Setenv("IMPULSEMAIL_API_KEY", "imk_env")
	t.Setenv("IMPULSEMAIL_BASE_URL", srv.URL+"/v1/")

	client, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	res, err := client.Domains.List(context.Background())
	if err != nil {
		t.Fatalf("Domains.List failed: %v", err)
	}
	if len(res.Domains) != 1 || res.Domains[0].Domain != "example.com" {
		t.Fatalf("unexpected domains response: %+v", res)
	}
	mu.Lock()
	defer mu.Unlock()
	if last.Path != "/v1/domains" {
		t.Fatalf("expected /v1/domains, got %s", last.Path)
	}
	if got := last.Headers.Get("Authorization"); got != "Bearer imk_env" {
		t.Fatalf("unexpected auth header: %s", got)
	}
}

func TestEmailsSendBatchGetCancelResend(t *testing.T) {
	srv, mu, last, _ := newMockServer(t)
	client, err := NewClient("imk_go", srv.URL)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()
	sent, err := client.Emails.Send(ctx, SendEmailRequest{
		From:    "Acme <hello@example.com>",
		To:      []string{"u@example.org"},
		Cc:      []string{"cc@example.org"},
		Bcc:     []string{"bcc@example.org"},
		ReplyTo: "reply@example.com",
		Subject: "Receipt",
		HTML:    "<p>Paid</p>",
		Text:    "Paid",
		Headers: map[string]string{"X-Order": "42"},
		Attachments: []Attachment{
			{Filename: "r.txt", Content: base64.StdEncoding.EncodeToString([]byte("paid")), ContentType: "text/plain"},
		},
		TagMap:         map[string]string{"campaign": "receipt", "env": "prod"},
		Stream:         "transactional",
		SendAt:         "2026-12-08T12:00:00Z",
		TemplateID:     "receipt",
		TemplateVars:   map[string]any{"order": "42"},
		IdempotencyKey: "go-idem-1",
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	if sent.MessageUID != "m_go_01" {
		t.Fatalf("unexpected message_uid: %s", sent.MessageUID)
	}

	mu.Lock()
	if last.Headers.Get("Idempotency-Key") != "go-idem-1" {
		t.Fatalf("missing Idempotency-Key header")
	}
	if _, exists := last.Body["idempotency_key"]; exists {
		t.Fatalf("single send should not include idempotency_key in body")
	}
	tagsRaw, ok := last.Body["tags"].([]any)
	if !ok || len(tagsRaw) != 2 {
		t.Fatalf("expected 2 tags, got %#v", last.Body["tags"])
	}
	mu.Unlock()

	// Slice tags + Batch
	batch, err := client.Emails.Batch(ctx, []SendEmailRequest{
		{
			From:           "hello@example.com",
			To:             []string{"a@example.org"},
			Subject:        "One",
			Text:           "1",
			Tags:           []Tag{{Name: "kind", Value: "otp"}},
			IdempotencyKey: "per-item-1",
		},
	}, "batch-hdr-1")
	if err != nil {
		t.Fatalf("Batch failed: %v", err)
	}
	if batch.Accepted != 1 {
		t.Fatalf("expected 1 accepted, got %d", batch.Accepted)
	}
	mu.Lock()
	if last.Headers.Get("Idempotency-Key") != "batch-hdr-1" {
		t.Fatalf("missing batch Idempotency-Key header")
	}
	msgs := last.Body["messages"].([]any)
	firstMsg := msgs[0].(map[string]any)
	if firstMsg["idempotency_key"] != "per-item-1" {
		t.Fatalf("expected per-item idempotency_key in batch item")
	}
	mu.Unlock()

	msg, err := client.Emails.Get(ctx, "m_go_01")
	if err != nil || len(msg.Events) != 1 || msg.Events[0].Type != "delivered" {
		t.Fatalf("Get failed: %+v, err=%v", msg, err)
	}

	cancelled, err := client.Emails.Cancel(ctx, "m_go_01")
	if err != nil || cancelled.Status != "cancelled" {
		t.Fatalf("Cancel failed: %+v, err=%v", cancelled, err)
	}
	mu.Lock()
	if last.Method != http.MethodDelete || last.Path != "/v1/messages/m_go_01/schedule" {
		t.Fatalf("unexpected cancel request: %s %s", last.Method, last.Path)
	}
	mu.Unlock()

	resent, err := client.Emails.Resend(ctx, "m_go_01")
	if err != nil || resent.MessageUID != "m_go_02" {
		t.Fatalf("Resend failed: %+v, err=%v", resent, err)
	}
}

func TestTemplatesCRUDAndErrors(t *testing.T) {
	srv, mu, last, next := newMockServer(t)
	client, err := NewClient("imk_go", srv.URL, WithTimeout(120*time.Millisecond))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	ctx := context.Background()

	list, err := client.Templates.List(ctx)
	if err != nil || list.Total != 1 {
		t.Fatalf("Templates.List failed: %+v, err=%v", list, err)
	}

	got, err := client.Templates.Get(ctx, "welcome")
	if err != nil || got.Slug != "welcome" {
		t.Fatalf("Templates.Get failed: %+v, err=%v", got, err)
	}

	saved, err := client.Templates.Save(ctx, "welcome", TemplateSaveRequest{
		Name:    "Welcome",
		Subject: "Hi",
		HTML:    "<p>Hi</p>",
	})
	if err != nil || saved.Slug != "welcome" {
		t.Fatalf("Templates.Save failed: %+v, err=%v", saved, err)
	}
	mu.Lock()
	if last.Method != http.MethodPost || last.Path != "/v1/templates" || last.Body["slug"] != "welcome" {
		t.Fatalf("unexpected Templates.Save request: %s %s %#v", last.Method, last.Path, last.Body)
	}
	mu.Unlock()

	del, err := client.Templates.Delete(ctx, "welcome")
	if err != nil || !del.Deleted {
		t.Fatalf("Templates.Delete failed: %+v, err=%v", del, err)
	}

	// Structured APIError
	mu.Lock()
	*next = &mockReply{
		Status:  http.StatusTooManyRequests,
		Headers: map[string]string{"Retry-After": "45"},
		Body:    `{"error":"hourly_burst_exceeded","detail":"slow down"}`,
	}
	mu.Unlock()

	_, err = client.Domains.List(ctx)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 429 || apiErr.Code != "hourly_burst_exceeded" || apiErr.Detail != "slow down" || apiErr.RetryAfter != 45 {
		t.Fatalf("unexpected APIError fields: %+v", apiErr)
	}
}

func TestWebhookVerification(t *testing.T) {
	secret := "whsec_go_secret"
	rawBody := []byte(`{"event_uid":"ev_1","type":"delivered"}`)
	now := int64(1765000000)
	tsStr := strconv.FormatInt(now, 10)
	sig := SignWebhook(rawBody, now, secret)

	if !strings.HasPrefix(sig, "sha256=") || len(sig) != 71 {
		t.Fatalf("unexpected signature shape: %s", sig)
	}
	if !VerifyWebhookAt(rawBody, tsStr, sig, secret, 300, now+12) {
		t.Fatal("expected valid signature to verify")
	}
	if VerifyWebhookAt(rawBody, tsStr, "sha256="+strings.Repeat("0", 64), secret, 300, now) {
		t.Fatal("expected bad signature to fail")
	}
	if VerifyWebhookAt(append(rawBody, ' '), tsStr, sig, secret, 300, now) {
		t.Fatal("expected tampered body to fail")
	}
	if VerifyWebhookAt(rawBody, tsStr, sig, secret, 300, now+301) {
		t.Fatal("expected expired timestamp to fail")
	}
	if VerifyWebhookAt(rawBody, "not-a-ts", sig, secret, 300, now) {
		t.Fatal("expected invalid timestamp to fail")
	}
	if VerifyWebhookAt(rawBody, tsStr, sig, "", 300, now) {
		t.Fatal("expected empty secret to fail")
	}

	ws := &WebhooksService{}
	if !ws.VerifyAt(rawBody, tsStr, sig, secret, 300, now) {
		t.Fatal("expected WebhooksService.VerifyAt to succeed")
	}

	hdrs := http.Header{}
	hdrs.Set("X-Impulse-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
	hdrs.Set("X-Impulse-Signature", "  "+SignWebhook(rawBody, time.Now().Unix(), secret)+"  ")
	if !VerifyWebhookHeaders(rawBody, hdrs, secret, DefaultWebhookToleranceSeconds) {
		t.Fatal("expected VerifyWebhookHeaders with trimmed signature to succeed")
	}
}

func TestClientRefusesRedirectsAndSupportsAutoSubmittedAndSinkOutcomes(t *testing.T) {
	redirSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://attacker.example/steal", http.StatusFound)
	}))
	defer redirSrv.Close()

	c, err := NewClient("imk_test_key", redirSrv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := c.Domains.List(context.Background()); err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("expected redirect refusal error, got: %v", err)
	}

	var gotBody map[string]any
	sinkSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":            true,
			"id":            "m_sink_1",
			"message_uid":   "m_sink_1",
			"accepted":      1,
			"suppressed":    []string{},
			"simulated":     true,
			"sink_outcomes": map[string]string{"delivered@sink.test": "delivered"},
		})
	}))
	defer sinkSrv.Close()

	sc, err := NewClient("imk_test_key", sinkSrv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	autoSub := true
	res, err := sc.Emails.Send(context.Background(), SendEmailRequest{
		From:          "hi@example.com",
		To:            []string{"delivered@sink.test"},
		Subject:       "Test",
		Text:          "Hi",
		AutoSubmitted: &autoSub,
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	if gotBody["auto_submitted"] != true {
		t.Fatalf("expected auto_submitted=true in request body, got %+v", gotBody)
	}
	if !res.OK || res.ID != "m_sink_1" || !res.Simulated || res.SinkOutcomes["delivered@sink.test"] != "delivered" {
		t.Fatalf("unexpected sink response: %+v", res)
	}
}

func TestClientValueAndPointerRedactAPIKey(t *testing.T) {
	secret := "imk_live_supersecret_go_key_999"
	c, err := NewClient(secret, "https://api.example.test")
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	val := *c
	for _, formatted := range []string{
		fmt.Sprintf("%s", c),
		fmt.Sprintf("%v", c),
		fmt.Sprintf("%+v", c),
		fmt.Sprintf("%#v", c),
		fmt.Sprintf("%s", val),
		fmt.Sprintf("%v", val),
		fmt.Sprintf("%+v", val),
		fmt.Sprintf("%#v", val),
	} {
		if strings.Contains(formatted, secret) {
			t.Fatalf("formatted client leaked apiKey: %s", formatted)
		}
		if !strings.Contains(formatted, "[REDACTED]") {
			t.Fatalf("formatted client missing [REDACTED]: %s", formatted)
		}
	}

	// Pass 4: an outer struct holding Client or *Client in an unexported field
	// formatted with %+v or %#v uses reflection and bypasses String()/GoString().
	// Because apiKey is stored inside a closure, reflection can never reveal it.
	type outerVal struct {
		client Client
	}
	type outerPtr struct {
		client *Client
	}
	ov := outerVal{client: val}
	op := outerPtr{client: c}
	for _, formatted := range []string{
		fmt.Sprintf("%v", ov),
		fmt.Sprintf("%+v", ov),
		fmt.Sprintf("%#v", ov),
		fmt.Sprintf("%v", op),
		fmt.Sprintf("%+v", op),
		fmt.Sprintf("%#v", op),
	} {
		if strings.Contains(formatted, secret) {
			t.Fatalf("outer struct formatting leaked apiKey: %s", formatted)
		}
	}
}
