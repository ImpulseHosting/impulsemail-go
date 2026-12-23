package impulsemail

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// DMARCReportsParams filters GET /v1/dmarc/reports.
type DMARCReportsParams struct {
	Domain string
	Days   int
	Limit  int
}

// DMARCReportsSummary summarizes DMARC alignment across reports.
type DMARCReportsSummary struct {
	TotalMessages int64    `json:"total_messages,omitempty"`
	PassCount     int64    `json:"pass_count,omitempty"`
	FailCount     int64    `json:"fail_count,omitempty"`
	PassRate      *float64 `json:"pass_rate,omitempty"`
	DKIMPassRate  *float64 `json:"dkim_pass_rate,omitempty"`
	SPFPassRate   *float64 `json:"spf_pass_rate,omitempty"`
	Domains       []string `json:"domains,omitempty"`
}

// DMARCReportsResponse is returned by GET /v1/dmarc/reports.
type DMARCReportsResponse struct {
	TotalReports int64                `json:"total_reports,omitempty"`
	Reports      []map[string]any     `json:"reports,omitempty"`
	Summary      *DMARCReportsSummary `json:"summary,omitempty"`
}

// DMARCService queries parsed DMARC aggregate reports.
type DMARCService struct {
	client *Client
}

// Reports fetches DMARC aggregate reports via GET /v1/dmarc/reports.
func (s *DMARCService) Reports(ctx context.Context, params *DMARCReportsParams) (*DMARCReportsResponse, error) {
	path := "/v1/dmarc/reports"
	if params != nil {
		q := url.Values{}
		if params.Domain != "" {
			q.Set("domain", params.Domain)
		}
		if params.Days > 0 {
			q.Set("days", strconv.Itoa(params.Days))
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if enc := q.Encode(); enc != "" {
			path += "?" + enc
		}
	}
	var out DMARCReportsResponse
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ShieldSummary fetches Domain Shield summary via GET /v1/shield/summary.
func (s *DMARCService) ShieldSummary(ctx context.Context, domain string) (map[string]any, error) {
	path := "/v1/shield/summary"
	if domain != "" {
		q := url.Values{}
		q.Set("domain", domain)
		path += "?" + q.Encode()
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// TlsRptReports fetches RFC 8460 SMTP TLS-RPT reports via GET /v1/tlsrpt/reports.
func (s *DMARCService) TlsRptReports(ctx context.Context, domain string, limit int) (map[string]any, error) {
	path := "/v1/tlsrpt/reports"
	q := url.Values{}
	if domain != "" {
		q.Set("domain", domain)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeliverabilityAdvisor fetches the 0-100 health score and prioritized fixes via GET /v1/deliverability/advisor.
func (s *DMARCService) DeliverabilityAdvisor(ctx context.Context, domain string, days int) (map[string]any, error) {
	path := "/v1/deliverability/advisor"
	q := url.Values{}
	if domain != "" {
		q.Set("domain", domain)
	}
	if days > 0 {
		q.Set("days", strconv.Itoa(days))
	}
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// PostmasterStats fetches Google Postmaster Tools daily metrics via GET /v1/reputation/postmaster.
func (s *DMARCService) PostmasterStats(ctx context.Context, domain string, days int) (map[string]any, error) {
	path := "/v1/reputation/postmaster"
	q := url.Values{}
	if domain != "" {
		q.Set("domain", domain)
	}
	if days > 0 {
		q.Set("days", strconv.Itoa(days))
	}
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SndsStats fetches Microsoft SNDS IP snapshots via GET /v1/reputation/snds.
func (s *DMARCService) SndsStats(ctx context.Context, days int) (map[string]any, error) {
	path := "/v1/reputation/snds"
	if days > 0 {
		q := url.Values{}
		q.Set("days", strconv.Itoa(days))
		path += "?" + q.Encode()
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
