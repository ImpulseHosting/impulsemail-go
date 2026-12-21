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
