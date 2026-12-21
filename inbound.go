package impulsemail

import (
	"context"
	"net/http"
)

// InboundRoute describes an inbound email-to-webhook route for a domain.
type InboundRoute struct {
	Domain     string           `json:"domain"`
	WebhookURL string           `json:"webhook_url"`
	Enabled    bool             `json:"enabled,omitempty"`
	MXRecords  []map[string]any `json:"mx_records,omitempty"`
}

// InboundListResponse is returned by GET /v1/inbound.
type InboundListResponse struct {
	Routes  []InboundRoute `json:"routes,omitempty"`
	Inbound []InboundRoute `json:"inbound,omitempty"`
	Total   int            `json:"total,omitempty"`
}

// InboundDeleteResponse is returned by DELETE /v1/inbound/{domain}.
type InboundDeleteResponse struct {
	Domain  string `json:"domain,omitempty"`
	Deleted bool   `json:"deleted"`
}

// InboundService manages inbound webhook routing rules.
type InboundService struct {
	client *Client
}

// List returns configured inbound routes via GET /v1/inbound.
func (s *InboundService) List(ctx context.Context) (*InboundListResponse, error) {
	var out InboundListResponse
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/inbound", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Set creates or updates an inbound webhook route via PUT /v1/inbound/{domain}.
func (s *InboundService) Set(ctx context.Context, domain, webhookURL string, enabled ...bool) (*InboundRoute, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"webhook_url": webhookURL}
	if len(enabled) > 0 {
		payload["enabled"] = enabled[0]
	}
	var out InboundRoute
	if err := s.client.doRequest(ctx, http.MethodPut, "/v1/inbound/"+seg, payload, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes an inbound webhook route via DELETE /v1/inbound/{domain}.
func (s *InboundService) Delete(ctx context.Context, domain string) (*InboundDeleteResponse, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out InboundDeleteResponse
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/inbound/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
