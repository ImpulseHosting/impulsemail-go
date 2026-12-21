package impulsemail

import (
	"context"
	"net/http"
	"sort"
	"strings"
)

// Tag is a name/value metadata pair attached to a message.
type Tag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// TagsFromMap converts a key-value map into a deterministically sorted slice of Tag.
func TagsFromMap(m map[string]string) []Tag {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]Tag, 0, len(keys))
	for _, k := range keys {
		out = append(out, Tag{Name: k, Value: m[k]})
	}
	return out
}

// Attachment represents a base64-encoded file attached to an email.
type Attachment struct {
	Filename    string `json:"filename"`
	Content     string `json:"content"`
	ContentType string `json:"content_type,omitempty"`
	Disposition string `json:"disposition,omitempty"`
	ContentID   string `json:"content_id,omitempty"`
}

// SendEmailRequest describes a single outbound email.
type SendEmailRequest struct {
	From            string            `json:"from"`
	To              []string          `json:"to"`
	Cc              []string          `json:"cc,omitempty"`
	Bcc             []string          `json:"bcc,omitempty"`
	ReplyTo         string            `json:"reply_to,omitempty"`
	Subject         string            `json:"subject,omitempty"`
	HTML            string            `json:"html,omitempty"`
	Text            string            `json:"text,omitempty"`
	Headers         map[string]string `json:"headers,omitempty"`
	Attachments     []Attachment      `json:"attachments,omitempty"`
	Tags            []Tag             `json:"tags,omitempty"`
	TagMap          map[string]string `json:"-"`
	Stream          string            `json:"stream,omitempty"`
	SendAt          string            `json:"send_at,omitempty"`
	TemplateID      string            `json:"template_id,omitempty"`
	TemplateSlug    string            `json:"-"`
	TemplateVars    map[string]any    `json:"template_vars,omitempty"`
	TrackOpens      *bool             `json:"track_opens,omitempty"`
	TrackClicks     *bool             `json:"track_clicks,omitempty"`
	AutoSubmitted   *bool             `json:"auto_submitted,omitempty"`
	ListUnsubscribe any               `json:"list_unsubscribe,omitempty"`
	// Sent via the Idempotency-Key HTTP header on single sends, or inside each item on batch sends.
	IdempotencyKey string `json:"-"`
}

type sendEmailWire struct {
	From            string            `json:"from"`
	To              []string          `json:"to"`
	Cc              []string          `json:"cc,omitempty"`
	Bcc             []string          `json:"bcc,omitempty"`
	ReplyTo         string            `json:"reply_to,omitempty"`
	Subject         string            `json:"subject,omitempty"`
	HTML            string            `json:"html,omitempty"`
	Text            string            `json:"text,omitempty"`
	Headers         map[string]string `json:"headers,omitempty"`
	Attachments     []Attachment      `json:"attachments,omitempty"`
	Tags            []Tag             `json:"tags,omitempty"`
	Stream          string            `json:"stream,omitempty"`
	SendAt          string            `json:"send_at,omitempty"`
	TemplateID      string            `json:"template_id,omitempty"`
	TemplateSlug    string            `json:"-"`
	TemplateVars    map[string]any    `json:"template_vars,omitempty"`
	TrackOpens      *bool             `json:"track_opens,omitempty"`
	TrackClicks     *bool             `json:"track_clicks,omitempty"`
	AutoSubmitted   *bool             `json:"auto_submitted,omitempty"`
	ListUnsubscribe any               `json:"list_unsubscribe,omitempty"`
	IdempotencyKey  string            `json:"idempotency_key,omitempty"`
}

func (r SendEmailRequest) toWire(includeIdempotencyInBody bool) sendEmailWire {
	tags := make([]Tag, 0, len(r.Tags)+len(r.TagMap))
	tags = append(tags, r.Tags...)
	if len(r.TagMap) > 0 {
		tags = append(tags, TagsFromMap(r.TagMap)...)
	}
	tplID := strings.TrimSpace(r.TemplateID)
	if tplID == "" {
		tplID = strings.TrimSpace(r.TemplateSlug)
	}
	w := sendEmailWire{
		From:            r.From,
		To:              r.To,
		Cc:              r.Cc,
		Bcc:             r.Bcc,
		ReplyTo:         r.ReplyTo,
		Subject:         r.Subject,
		HTML:            r.HTML,
		Text:            r.Text,
		Headers:         r.Headers,
		Attachments:     r.Attachments,
		Tags:            tags,
		Stream:          r.Stream,
		SendAt:          r.SendAt,
		TemplateID:      tplID,
		TemplateVars:    r.TemplateVars,
		TrackOpens:      r.TrackOpens,
		TrackClicks:     r.TrackClicks,
		AutoSubmitted:   r.AutoSubmitted,
		ListUnsubscribe: r.ListUnsubscribe,
	}
	if includeIdempotencyInBody {
		w.IdempotencyKey = strings.TrimSpace(r.IdempotencyKey)
	}
	return w
}

// SendEmailResponse is returned by POST /v1/send.
type SendEmailResponse struct {
	OK           bool              `json:"ok,omitempty"`
	ID           string            `json:"id,omitempty"`
	MessageUID   string            `json:"message_uid"`
	Accepted     int               `json:"accepted"`
	Suppressed   []string          `json:"suppressed"`
	Deferred     []string          `json:"deferred,omitempty"`
	Status       string            `json:"status,omitempty"`
	SendAt       string            `json:"send_at,omitempty"`
	Replayed     bool              `json:"replayed,omitempty"`
	Simulated    bool              `json:"simulated,omitempty"`
	SinkOutcomes map[string]string `json:"sink_outcomes,omitempty"`
}

// BatchItemResult is one entry inside BatchSendResponse.Results.
type BatchItemResult struct {
	Index        int               `json:"index"`
	Status       int               `json:"status"`
	OK           bool              `json:"ok,omitempty"`
	ID           string            `json:"id,omitempty"`
	MessageUID   string            `json:"message_uid,omitempty"`
	Accepted     int               `json:"accepted,omitempty"`
	Suppressed   []string          `json:"suppressed,omitempty"`
	Deferred     []string          `json:"deferred,omitempty"`
	Error        string            `json:"error,omitempty"`
	Detail       string            `json:"detail,omitempty"`
	Replayed     bool              `json:"replayed,omitempty"`
	Simulated    bool              `json:"simulated,omitempty"`
	SinkOutcomes map[string]string `json:"sink_outcomes,omitempty"`
}

// BatchSendResponse is returned by POST /v1/send/batch.
type BatchSendResponse struct {
	Results  []BatchItemResult `json:"results"`
	Accepted int               `json:"accepted"`
	Failed   int               `json:"failed"`
}

// MessageEvent is a single delivery lifecycle event in a message timeline.
type MessageEvent struct {
	Type      string `json:"type"`
	TS        string `json:"ts"`
	Recipient string `json:"recipient,omitempty"`
	SMTPCode  *int   `json:"smtp_code,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// MessageResponse is returned by GET /v1/messages/{messageUid}.
type MessageResponse struct {
	MessageUID      string         `json:"message_uid"`
	Events          []MessageEvent `json:"events"`
	Body            string         `json:"body,omitempty"`
	ContentRetained bool           `json:"content_retained,omitempty"`
}

// CancelMessageResponse is returned by DELETE /v1/messages/{messageUid}/schedule.
type CancelMessageResponse struct {
	MessageUID string `json:"message_uid"`
	Status     string `json:"status"`
}

// ResendMessageResponse is returned by POST /v1/messages/{messageUid}/resend.
type ResendMessageResponse struct {
	MessageUID string   `json:"message_uid"`
	ResentFrom string   `json:"resent_from"`
	Accepted   int      `json:"accepted"`
	Suppressed []string `json:"suppressed"`
	Deferred   []string `json:"deferred,omitempty"`
}

// ScheduledMessage describes a pending scheduled message.
type ScheduledMessage struct {
	MessageUID  string   `json:"message_uid"`
	SendAt      string   `json:"send_at"`
	SendAtEpoch int64    `json:"send_at_epoch"`
	FromDomain  string   `json:"from_domain"`
	Recipients  []string `json:"recipients"`
	Subject     string   `json:"subject"`
	Stream      string   `json:"stream"`
	CreatedAt   string   `json:"created_at"`
}

// ScheduledListResponse is returned by GET /v1/scheduled.
type ScheduledListResponse struct {
	Scheduled []ScheduledMessage `json:"scheduled"`
	Total     int                `json:"total"`
}

// EmailsService groups email sending and message management endpoints.
type EmailsService struct {
	client *Client
}

// Send dispatches a single email via POST /v1/send.
func (s *EmailsService) Send(ctx context.Context, req SendEmailRequest) (*SendEmailResponse, error) {
	headers := map[string]string{}
	if idem := strings.TrimSpace(req.IdempotencyKey); idem != "" {
		headers["Idempotency-Key"] = idem
	}
	var out SendEmailResponse
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/send", req.toWire(false), headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Batch dispatches up to 50 emails via POST /v1/send/batch.
func (s *EmailsService) Batch(ctx context.Context, messages []SendEmailRequest, idempotencyKey string) (*BatchSendResponse, error) {
	encoded := make([]sendEmailWire, 0, len(messages))
	for _, msg := range messages {
		encoded = append(encoded, msg.toWire(true))
	}
	headers := map[string]string{}
	if idem := strings.TrimSpace(idempotencyKey); idem != "" {
		headers["Idempotency-Key"] = idem
	}
	payload := map[string]any{"messages": encoded}
	var out BatchSendResponse
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/send/batch", payload, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get fetches a message's delivery timeline via GET /v1/messages/{messageUid}.
func (s *EmailsService) Get(ctx context.Context, messageUID string) (*MessageResponse, error) {
	seg, err := safePathSegment(messageUID, "message_uid")
	if err != nil {
		return nil, err
	}
	var out MessageResponse
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/messages/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel cancels a pending scheduled message via DELETE /v1/messages/{messageUid}/schedule.
func (s *EmailsService) Cancel(ctx context.Context, messageUID string) (*CancelMessageResponse, error) {
	seg, err := safePathSegment(messageUID, "message_uid")
	if err != nil {
		return nil, err
	}
	var out CancelMessageResponse
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/messages/"+seg+"/schedule", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Resend re-dispatches a retained message via POST /v1/messages/{messageUid}/resend.
func (s *EmailsService) Resend(ctx context.Context, messageUID string) (*ResendMessageResponse, error) {
	seg, err := safePathSegment(messageUID, "message_uid")
	if err != nil {
		return nil, err
	}
	var out ResendMessageResponse
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/messages/"+seg+"/resend", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListScheduled returns pending scheduled messages via GET /v1/scheduled.
func (s *EmailsService) ListScheduled(ctx context.Context) (*ScheduledListResponse, error) {
	var out ScheduledListResponse
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/scheduled", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
