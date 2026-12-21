package impulsemail

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// EventsListParams filters GET /v1/events.
type EventsListParams struct {
	Type       string
	Domain     string
	Recipient  string
	MessageUID string
	Tag        string
	Limit      int
	Cursor     string
}

// EventRecord represents a delivery lifecycle event.
type EventRecord struct {
	ID         int64  `json:"id,omitempty"`
	EventUID   string `json:"event_uid,omitempty"`
	Type       string `json:"type"`
	TS         string `json:"ts,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
	MessageUID string `json:"message_uid,omitempty"`
	Domain     string `json:"domain,omitempty"`
	Recipient  string `json:"recipient,omitempty"`
	SMTPCode   *int   `json:"smtp_code,omitempty"`
	Reason     string `json:"reason,omitempty"`
	Tags       []Tag  `json:"tags,omitempty"`
}

// EventsListResponse is returned by GET /v1/events.
type EventsListResponse struct {
	Events []EventRecord `json:"events"`
	Cursor any           `json:"cursor,omitempty"`
	Total  int           `json:"total,omitempty"`
}

// EventsService queries delivery events.
type EventsService struct {
	client *Client
}

// List queries delivery events via GET /v1/events.
func (s *EventsService) List(ctx context.Context, params *EventsListParams) (*EventsListResponse, error) {
	path := "/v1/events"
	if params != nil {
		q := url.Values{}
		if params.Type != "" {
			q.Set("type", params.Type)
		}
		if params.Domain != "" {
			q.Set("domain", params.Domain)
		}
		if params.Recipient != "" {
			q.Set("recipient", params.Recipient)
		}
		if params.MessageUID != "" {
			q.Set("message_uid", params.MessageUID)
		}
		if params.Tag != "" {
			q.Set("tag", params.Tag)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
		if enc := q.Encode(); enc != "" {
			path += "?" + enc
		}
	}
	var out EventsListResponse
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
