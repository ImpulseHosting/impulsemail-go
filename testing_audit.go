package impulsemail

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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

// ValidateEmail runs pre-send email hygiene & MX validation via POST /v1/validate.
func (s *TestingService) ValidateEmail(ctx context.Context, email string, checkMx, checkSuppression bool) (map[string]any, error) {
	var out map[string]any
	body := map[string]any{
		"email":             email,
		"check_mx":          checkMx,
		"check_suppression": checkSuppression,
	}
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/validate", body, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ValidateEmailBatch validates up to 100 email addresses via POST /v1/validate/batch.
func (s *TestingService) ValidateEmailBatch(ctx context.Context, emails []string, checkMx, checkSuppression bool) (map[string]any, error) {
	var out map[string]any
	body := map[string]any{
		"emails":            emails,
		"check_mx":          checkMx,
		"check_suppression": checkSuppression,
	}
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/validate/batch", body, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RunPlacementTest runs a pre-send content/spam & optional live seed placement test via POST /v1/tests/placement.
func (s *TestingService) RunPlacementTest(ctx context.Context, params map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/tests/placement", params, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListPlacementTests lists recent placement test runs via GET /v1/tests/placement.
func (s *TestingService) ListPlacementTests(ctx context.Context, limit int) (map[string]any, error) {
	path := "/v1/tests/placement"
	if limit > 0 {
		q := url.Values{}
		q.Set("limit", strconv.Itoa(limit))
		path += "?" + q.Encode()
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPlacementTest retrieves a single placement test via GET /v1/tests/placement/{id}.
func (s *TestingService) GetPlacementTest(ctx context.Context, testID string) (map[string]any, error) {
	var out map[string]any
	path := "/v1/tests/placement/" + url.PathEscape(strings.TrimSpace(testID))
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
