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
	Method   string
	Path     string
	RawQuery string
	Headers  http.Header
	RawBody  string
	Body     map[string]any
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
			Method:   r.Method,
			Path:     r.URL.Path,
			RawQuery: r.URL.RawQuery,
			Headers:  r.Header.Clone(),
			RawBody:  string(raw),
			Body:     parsed,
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
		case r.Method == http.MethodPost && r.URL.Path == "/v1/domains":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"domain":"example.com","list_unsub_mode":"oneclick","verified":false}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/domains/example.com":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","status":"verified","verified":true}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/domains/example.com":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","list_unsub_mode":"mailto","is_default":true}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/domains/example.com":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","deleted":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/domains/example.com/verify":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","verified":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/domains/example.com/audit":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","audit":{"score":95}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/domains/example.com/bimi":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","enabled":true}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/domains/example.com/bimi":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","deleted":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"webhooks":[{"id":7,"url":"https://hooks.example.com/ev","events":["delivered"]}],"total":1}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/webhooks":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":7,"url":"https://hooks.example.com/ev","events":["delivered","bounced"],"secret":"whsec_new"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/7":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":7,"url":"https://hooks.example.com/ev","events":["delivered"]}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/webhooks/7":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":7,"url":"https://hooks.example.com/ev","events":["bounced"]}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/webhooks/7":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":7,"deleted":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/webhooks/7/test":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":7,"delivered":true,"status_code":200}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/7/deliveries":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"deliveries":[{"id":91,"webhook_id":7,"event_type":"delivered","status_code":200,"ok":true}],"total":1}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/webhooks/deliveries/91/replay":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true,"delivered":true,"delivery_id":92}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/webhooks/7/replay-event":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true,"delivered":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/events":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"events":[{"event_uid":"ev_1","type":"bounced"}],"cursor":0}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/suppressions":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"suppressions":[{"email":"bad@example.org","reason":"manual"}],"total":1}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/suppressions":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"email":"bad@example.org","reason":"manual","suppressed":true}`))
		case r.Method == http.MethodDelete && (r.URL.EscapedPath() == "/v1/suppressions/bad%40example.org" || r.URL.Path == "/v1/suppressions/bad@example.org"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"email":"bad@example.org","deleted":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/dmarc/reports":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"total_reports":3,"summary":{"pass_rate":99.5}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/settings/tracking":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"track_opens":true,"track_clicks":false}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/settings/tracking":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"track_opens":false,"track_clicks":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/reports/summary":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"days":30,"totals":{"delivered":98}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/reports/charts":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"days":7,"series":[{"delivered":42}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/testing/audit":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","score":92}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/credentials":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"credentials":[{"id":12,"kind":"api","scope":"full","label":"CI"}],"total":1}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/credentials":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":13,"kind":"api","scope":"send","secret":"imk_new"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/credentials/13":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":13,"revoked":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/inbound":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"routes":[{"domain":"example.com","webhook_url":"https://hooks.example.com/in","enabled":true}],"total":1}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v1/inbound/example.com":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","webhook_url":"https://hooks.example.com/in","enabled":true}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/inbound/example.com":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"domain":"example.com","deleted":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/team":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"members":[{"id":5,"email":"dev@example.com","role":"developer"}],"total":1}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/team":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":6,"email":"new@example.com","role":"admin","display_name":"Ada"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/team/6":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":6,"email":"new@example.com","role":"viewer"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/team/6":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":6,"removed":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/healthz":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true,"status":"healthy"}`))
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

func TestFullV11ApiParityAndPathValidation(t *testing.T) {
	srv, mu, last, _ := newMockServer(t)
	c, err := NewClient("imk_full_go", srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	// Domains
	dom, err := c.Domains.Create(ctx, "Example.COM.", "oneclick")
	if err != nil || dom.Domain != "example.com" {
		t.Fatalf("Domains.Create failed: %+v, err=%v", dom, err)
	}
	mu.Lock()
	if gotUA := last.Headers.Get("User-Agent"); gotUA != "impulsemail-go/0.2.0" {
		t.Fatalf("expected impulsemail-go/0.2.0 User-Agent, got %q", gotUA)
	}
	mu.Unlock()

	if d, err := c.Domains.Get(ctx, "example.com"); err != nil || !d.Verified {
		t.Fatalf("Domains.Get failed: %+v, err=%v", d, err)
	}
	mode := "mailto"
	isDef := true
	if d, err := c.Domains.Update(ctx, "example.com", DomainUpdateRequest{ListUnsubMode: &mode, IsDefault: &isDef}); err != nil || !d.IsDefault {
		t.Fatalf("Domains.Update failed: %+v, err=%v", d, err)
	}
	if v, err := c.Domains.Verify(ctx, "example.com"); err != nil || !v.Verified {
		t.Fatalf("Domains.Verify failed: %+v, err=%v", v, err)
	}
	if a, err := c.Domains.Audit(ctx, "example.com"); err != nil || a.Domain != "example.com" {
		t.Fatalf("Domains.Audit failed: %+v, err=%v", a, err)
	}
	if b, err := c.Domains.BimiGet(ctx, "example.com"); err != nil || !b.Enabled {
		t.Fatalf("Domains.BimiGet failed: %+v, err=%v", b, err)
	}
	if bd, err := c.Domains.BimiDelete(ctx, "example.com"); err != nil || !bd.Deleted {
		t.Fatalf("Domains.BimiDelete failed: %+v, err=%v", bd, err)
	}
	if dd, err := c.Domains.Delete(ctx, "example.com"); err != nil || !dd.Deleted {
		t.Fatalf("Domains.Delete failed: %+v, err=%v", dd, err)
	}

	// Webhooks
	if wl, err := c.Webhooks.List(ctx); err != nil || len(wl.Webhooks) != 1 {
		t.Fatalf("Webhooks.List failed: %+v, err=%v", wl, err)
	}
	if wc, err := c.Webhooks.Create(ctx, "https://hooks.example.com/ev", []string{"delivered", "bounced"}); err != nil || wc.Secret != "whsec_new" {
		t.Fatalf("Webhooks.Create failed: %+v, err=%v", wc, err)
	}
	if wg, err := c.Webhooks.Get(ctx, 7); err != nil || wg.ID != 7 {
		t.Fatalf("Webhooks.Get failed: %+v, err=%v", wg, err)
	}
	if wu, err := c.Webhooks.Update(ctx, 7, WebhookUpdateRequest{Events: []string{"bounced"}}); err != nil || len(wu.Events) != 1 {
		t.Fatalf("Webhooks.Update failed: %+v, err=%v", wu, err)
	}
	if wt, err := c.Webhooks.Test(ctx, 7, "delivered"); err != nil || !wt.Delivered {
		t.Fatalf("Webhooks.Test failed: %+v, err=%v", wt, err)
	}
	if wd, err := c.Webhooks.ListDeliveries(ctx, 7, 25); err != nil || len(wd.Deliveries) != 1 || wd.Deliveries[0].ID != 91 {
		t.Fatalf("Webhooks.ListDeliveries failed: %+v, err=%v", wd, err)
	}
	mu.Lock()
	if last.RawQuery != "limit=25" {
		t.Fatalf("expected limit=25 query, got %q", last.RawQuery)
	}
	mu.Unlock()
	if wr, err := c.Webhooks.ReplayDelivery(ctx, 91); err != nil || wr.DeliveryID != 92 {
		t.Fatalf("Webhooks.ReplayDelivery failed: %+v, err=%v", wr, err)
	}
	if wre, err := c.Webhooks.ReplayEvent(ctx, 7, "ev_1"); err != nil || !wre.OK {
		t.Fatalf("Webhooks.ReplayEvent failed: %+v, err=%v", wre, err)
	}
	if wdel, err := c.Webhooks.Delete(ctx, 7); err != nil || !wdel.Deleted {
		t.Fatalf("Webhooks.Delete failed: %+v, err=%v", wdel, err)
	}

	// Events
	if evs, err := c.Events.List(ctx, &EventsListParams{
		Type: "bounced", Domain: "example.com", Recipient: "bad@example.org", MessageUID: "m_1", Tag: "campaign:promo", Limit: 50, Cursor: "10",
	}); err != nil || len(evs.Events) != 1 {
		t.Fatalf("Events.List failed: %+v, err=%v", evs, err)
	}
	mu.Lock()
	if !strings.Contains(last.RawQuery, "type=bounced") || !strings.Contains(last.RawQuery, "tag=campaign%3Apromo") || !strings.Contains(last.RawQuery, "cursor=10") {
		t.Fatalf("unexpected events query: %q", last.RawQuery)
	}
	mu.Unlock()

	// Suppressions
	if sups, err := c.Suppressions.List(ctx, &SuppressionsListParams{Search: "bad@", Limit: 20, Cursor: "0"}); err != nil || len(sups.Suppressions) != 1 {
		t.Fatalf("Suppressions.List failed: %+v, err=%v", sups, err)
	}
	if sa, err := c.Suppressions.Add(ctx, "bad@example.org", "manual"); err != nil || !sa.Suppressed {
		t.Fatalf("Suppressions.Add failed: %+v, err=%v", sa, err)
	}
	if sr, err := c.Suppressions.Remove(ctx, "bad@example.org"); err != nil || !sr.Deleted {
		t.Fatalf("Suppressions.Remove failed: %+v, err=%v", sr, err)
	}

	// DMARC
	if dm, err := c.DMARC.Reports(ctx, &DMARCReportsParams{Domain: "example.com", Days: 14, Limit: 30}); err != nil || dm.TotalReports != 3 {
		t.Fatalf("DMARC.Reports failed: %+v, err=%v", dm, err)
	}

	// Settings
	if st, err := c.Settings.GetTracking(ctx); err != nil || !st.TrackOpens {
		t.Fatalf("Settings.GetTracking failed: %+v, err=%v", st, err)
	}
	trFalse, trTrue := false, true
	trDom := "t.example.com"
	if st, err := c.Settings.UpdateTracking(ctx, UpdateTrackingSettingsRequest{TrackOpens: &trFalse, TrackClicks: &trTrue, TrackingDomain: &trDom}); err != nil || st.TrackOpens {
		t.Fatalf("Settings.UpdateTracking failed: %+v, err=%v", st, err)
	}

	// Reports
	if rs, err := c.Reports.Summary(ctx, &ReportsSummaryParams{Days: 30, Domain: "example.com"}); err != nil || rs.Days != 30 {
		t.Fatalf("Reports.Summary failed: %+v, err=%v", rs, err)
	}
	if rc, err := c.Reports.Charts(ctx, &ReportsChartsParams{Days: 7, Domain: "example.com", Tag: "env:prod"}); err != nil || rc.Days != 7 {
		t.Fatalf("Reports.Charts failed: %+v, err=%v", rc, err)
	}

	// Testing
	if ta, err := c.Testing.Audit(ctx, "Example.COM."); err != nil || ta.Score != 92 {
		t.Fatalf("Testing.Audit failed: %+v, err=%v", ta, err)
	}

	// Credentials
	if cl, err := c.Credentials.List(ctx); err != nil || len(cl.Credentials) != 1 {
		t.Fatalf("Credentials.List failed: %+v, err=%v", cl, err)
	}
	if cc, err := c.Credentials.Create(ctx, CreateCredentialRequest{Kind: "api", Scope: "send", Label: "Worker"}); err != nil || cc.ID != 13 {
		t.Fatalf("Credentials.Create failed: %+v, err=%v", cc, err)
	}
	if cr, err := c.Credentials.Revoke(ctx, 13); err != nil || !cr.Revoked {
		t.Fatalf("Credentials.Revoke failed: %+v, err=%v", cr, err)
	}

	// Inbound
	if il, err := c.Inbound.List(ctx); err != nil || len(il.Routes) != 1 {
		t.Fatalf("Inbound.List failed: %+v, err=%v", il, err)
	}
	if is, err := c.Inbound.Set(ctx, "example.com", "https://hooks.example.com/in", true); err != nil || !is.Enabled {
		t.Fatalf("Inbound.Set failed: %+v, err=%v", is, err)
	}
	if idel, err := c.Inbound.Delete(ctx, "example.com"); err != nil || !idel.Deleted {
		t.Fatalf("Inbound.Delete failed: %+v, err=%v", idel, err)
	}

	// Team
	if tl, err := c.Team.List(ctx); err != nil || len(tl.Members) != 1 {
		t.Fatalf("Team.List failed: %+v, err=%v", tl, err)
	}
	if ti, err := c.Team.Invite(ctx, "new@example.com", "admin", "Ada"); err != nil || ti.ID != 6 {
		t.Fatalf("Team.Invite failed: %+v, err=%v", ti, err)
	}
	if tu, err := c.Team.UpdateRole(ctx, 6, "viewer"); err != nil || tu.Role != "viewer" {
		t.Fatalf("Team.UpdateRole failed: %+v, err=%v", tu, err)
	}
	if tr, err := c.Team.Remove(ctx, 6); err != nil || !tr.Removed {
		t.Fatalf("Team.Remove failed: %+v, err=%v", tr, err)
	}

	// Health
	if h, err := c.Health(ctx); err != nil || !h.OK {
		t.Fatalf("Health failed: %+v, err=%v", h, err)
	}

	// Path traversal & invalid dynamic segment validation
	if _, err := c.Domains.Get(ctx, "../etc/passwd"); err == nil {
		t.Fatal("expected error for domain path traversal")
	}
	if _, err := c.Domains.BimiGet(ctx, "evil.com/../../x"); err == nil {
		t.Fatal("expected error for bimi domain path traversal")
	}
	if _, err := c.Suppressions.Remove(ctx, "../admin"); err == nil {
		t.Fatal("expected error for suppression email path traversal")
	}
	if _, err := c.Templates.Get(ctx, "foo/bar"); err == nil {
		t.Fatal("expected error for template slug path traversal")
	}
	if _, err := c.Emails.Get(ctx, "..\\secret"); err == nil {
		t.Fatal("expected error for message_uid path traversal")
	}
	if _, err := c.Webhooks.Get(ctx, 0); err == nil {
		t.Fatal("expected error for invalid webhook id")
	}
	if _, err := c.Webhooks.ReplayDelivery(ctx, -5); err == nil {
		t.Fatal("expected error for invalid delivery id")
	}
	if _, err := c.Credentials.Revoke(ctx, 0); err == nil {
		t.Fatal("expected error for invalid credential id")
	}
	if _, err := c.Team.Remove(ctx, 0); err == nil {
		t.Fatal("expected error for invalid team member id")
	}
	if _, err := c.Inbound.Delete(ctx, "../bad"); err == nil {
		t.Fatal("expected error for inbound domain path traversal")
	}
}
