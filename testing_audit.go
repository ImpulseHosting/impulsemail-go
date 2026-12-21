package impulsemail

import (
	"context"
	"net/http"
	"net/url"
)

// TestingAuditResponse is returned by POST /v1/testing/audit.
type TestingAuditResponse struct {
	Domain string `json:"domain,omitempty"`
	Score  int    `json:"score,omitempty"`
	Checks any    `json:"checks,omitempty"`
}

// TestingService exposes deliverability testing endpoints.
type TestingService struct {
	client *Client
}

// Audit runs a live deliverability audit via POST /v1/testing/audit.
func (s *TestingService) Audit(ctx context.Context, domain string) (*TestingAuditResponse, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	clean, _ := url.PathUnescape(seg)
	var out TestingAuditResponse
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/testing/audit", map[string]any{"domain": clean}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
