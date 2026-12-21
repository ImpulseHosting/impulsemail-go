package impulsemail

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ReportsSummaryParams filters GET /v1/reports/summary.
type ReportsSummaryParams struct {
	Days   int
	Domain string
}

// ReportsSummaryResponse is returned by GET /v1/reports/summary.
type ReportsSummaryResponse struct {
	Days       int              `json:"days,omitempty"`
	Domain     string           `json:"domain,omitempty"`
	Totals     map[string]any   `json:"totals,omitempty"`
	Rates      map[string]any   `json:"rates,omitempty"`
	TopReasons []map[string]any `json:"top_reasons,omitempty"`
}

// ReportsChartsParams filters GET /v1/reports/charts.
type ReportsChartsParams struct {
	Days   int
	Domain string
	Tag    string
}

// ReportsChartsResponse is returned by GET /v1/reports/charts.
type ReportsChartsResponse struct {
	Days    int              `json:"days,omitempty"`
	Domain  string           `json:"domain,omitempty"`
	Tag     string           `json:"tag,omitempty"`
	Series  []map[string]any `json:"series,omitempty"`
	Buckets []map[string]any `json:"buckets,omitempty"`
}

// ReportsService queries deliverability summary and time-series chart reports.
type ReportsService struct {
	client *Client
}

// Summary fetches deliverability summary metrics via GET /v1/reports/summary.
func (s *ReportsService) Summary(ctx context.Context, params *ReportsSummaryParams) (*ReportsSummaryResponse, error) {
	path := "/v1/reports/summary"
	if params != nil {
		q := url.Values{}
		if params.Days > 0 {
			q.Set("days", strconv.Itoa(params.Days))
		}
		if params.Domain != "" {
			q.Set("domain", params.Domain)
		}
		if enc := q.Encode(); enc != "" {
			path += "?" + enc
		}
	}
	var out ReportsSummaryResponse
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Charts fetches time-series chart data via GET /v1/reports/charts.
func (s *ReportsService) Charts(ctx context.Context, params *ReportsChartsParams) (*ReportsChartsResponse, error) {
	path := "/v1/reports/charts"
	if params != nil {
		q := url.Values{}
		if params.Days > 0 {
			q.Set("days", strconv.Itoa(params.Days))
		}
		if params.Domain != "" {
			q.Set("domain", params.Domain)
		}
		if params.Tag != "" {
			q.Set("tag", params.Tag)
		}
		if enc := q.Encode(); enc != "" {
			path += "?" + enc
		}
	}
	var out ReportsChartsResponse
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
