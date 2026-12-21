package impulsemail

import (
	"context"
	"net/http"
)

// TrackingDNSRecord describes the CNAME record required for custom tracking domains.
type TrackingDNSRecord struct {
	Type  string `json:"type"`
	Host  string `json:"host"`
	Value string `json:"value"`
}

// TrackingSettings is returned by GET/PATCH /v1/settings/tracking.
type TrackingSettings struct {
	TrackOpens            bool               `json:"track_opens"`
	TrackClicks           bool               `json:"track_clicks"`
	TrackingDomain        *string            `json:"tracking_domain,omitempty"`
	CustomTrackingAllowed bool               `json:"custom_tracking_allowed,omitempty"`
	CNAMETarget           *string            `json:"cname_target,omitempty"`
	HostnameStatus        *string            `json:"hostname_status,omitempty"`
	SSLStatus             *string            `json:"ssl_status,omitempty"`
	DNSRecord             *TrackingDNSRecord `json:"dns_record,omitempty"`
}

// UpdateTrackingSettingsRequest holds fields for PATCH /v1/settings/tracking.
type UpdateTrackingSettingsRequest struct {
	TrackOpens     *bool   `json:"track_opens,omitempty"`
	TrackClicks    *bool   `json:"track_clicks,omitempty"`
	TrackingDomain *string `json:"tracking_domain,omitempty"`
}

// SettingsService manages workspace settings.
type SettingsService struct {
	client *Client
}

// GetTracking fetches workspace tracking settings via GET /v1/settings/tracking.
func (s *SettingsService) GetTracking(ctx context.Context) (*TrackingSettings, error) {
	var out TrackingSettings
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/settings/tracking", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateTracking updates workspace tracking settings via PATCH /v1/settings/tracking.
func (s *SettingsService) UpdateTracking(ctx context.Context, req UpdateTrackingSettingsRequest) (*TrackingSettings, error) {
	var out TrackingSettings
	if err := s.client.doRequest(ctx, http.MethodPatch, "/v1/settings/tracking", req, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
