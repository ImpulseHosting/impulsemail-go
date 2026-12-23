package impulsemail

import (
	"context"
	"net/http"
	"net/url"
)

// Domain represents a configured sending domain for the tenant.
type Domain struct {
	Domain          string         `json:"domain"`
	DomainUID       string         `json:"domain_uid,omitempty"`
	Status          string         `json:"status,omitempty"`
	Verified        bool           `json:"verified,omitempty"`
	IsDefault       bool           `json:"is_default,omitempty"`
	DKIMSelector    string         `json:"dkim_selector,omitempty"`
	DKIMStatus      string         `json:"dkim_status,omitempty"`
	RPStatus        string         `json:"rp_status,omitempty"`
	VerifyTXTStatus string         `json:"verify_txt_status,omitempty"`
	DMARCFound      bool           `json:"dmarc_found,omitempty"`
	DMARCPolicy     string         `json:"dmarc_policy,omitempty"`
	ListUnsubMode   string         `json:"list_unsub_mode,omitempty"`
	DNSRecords      map[string]any `json:"dns_records,omitempty"`
}

// DomainListResponse is returned by GET /v1/domains.
type DomainListResponse struct {
	Domains []Domain `json:"domains"`
	Total   int      `json:"total,omitempty"`
}

// DomainUpdateRequest holds fields for PATCH /v1/domains/{domain}.
type DomainUpdateRequest struct {
	ListUnsubMode *string `json:"list_unsub_mode,omitempty"`
	IsDefault     *bool   `json:"is_default,omitempty"`
}

// DomainDeleteResponse is returned by DELETE /v1/domains/{domain}.
type DomainDeleteResponse struct {
	Domain  string `json:"domain"`
	Deleted bool   `json:"deleted"`
}

// DomainVerifyResponse is returned by POST /v1/domains/{domain}/verify.
type DomainVerifyResponse struct {
	Domain          string         `json:"domain"`
	DomainUID       string         `json:"domain_uid,omitempty"`
	Status          string         `json:"status,omitempty"`
	Verified        bool           `json:"verified"`
	DKIMStatus      string         `json:"dkim_status,omitempty"`
	RPStatus        string         `json:"rp_status,omitempty"`
	VerifyTXTStatus string         `json:"verify_txt_status,omitempty"`
	DMARCFound      bool           `json:"dmarc_found,omitempty"`
	DMARCPolicy     string         `json:"dmarc_policy,omitempty"`
	Message         string         `json:"message,omitempty"`
	DNSRecords      map[string]any `json:"dns_records,omitempty"`
}

// DomainAuditResponse is returned by GET /v1/domains/{domain}/audit.
type DomainAuditResponse struct {
	Domain string         `json:"domain"`
	Audit  map[string]any `json:"audit"`
}

// BimiConfig is returned by GET /v1/domains/{domain}/bimi.
type BimiConfig struct {
	Domain      string `json:"domain,omitempty"`
	Enabled     bool   `json:"enabled,omitempty"`
	SVGURL      string `json:"svg_url,omitempty"`
	VMCURL      string `json:"vmc_url,omitempty"`
	RecordHost  string `json:"record_host,omitempty"`
	RecordValue string `json:"record_value,omitempty"`
}

// BimiDeleteResponse is returned by DELETE /v1/domains/{domain}/bimi.
type BimiDeleteResponse struct {
	Domain  string `json:"domain,omitempty"`
	Deleted bool   `json:"deleted"`
}

// DomainsService manages sending domains and BIMI configuration.
type DomainsService struct {
	client *Client
}

// List returns configured sending domains via GET /v1/domains.
func (s *DomainsService) List(ctx context.Context) (*DomainListResponse, error) {
	var out DomainListResponse
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/domains", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create registers a new sending domain via POST /v1/domains.
func (s *DomainsService) Create(ctx context.Context, domain string, listUnsubMode ...string) (*Domain, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	clean, _ := url.PathUnescape(seg)
	payload := map[string]any{"domain": clean}
	if len(listUnsubMode) > 0 && listUnsubMode[0] != "" {
		payload["list_unsub_mode"] = listUnsubMode[0]
	}
	var out Domain
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/domains", payload, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get fetches a sending domain via GET /v1/domains/{domain}.
func (s *DomainsService) Get(ctx context.Context, domain string) (*Domain, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out Domain
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/domains/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update modifies a sending domain via PATCH /v1/domains/{domain}.
func (s *DomainsService) Update(ctx context.Context, domain string, req DomainUpdateRequest) (*Domain, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out Domain
	if err := s.client.doRequest(ctx, http.MethodPatch, "/v1/domains/"+seg, req, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a sending domain via DELETE /v1/domains/{domain}.
func (s *DomainsService) Delete(ctx context.Context, domain string) (*DomainDeleteResponse, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out DomainDeleteResponse
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/domains/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Verify triggers DNS verification via POST /v1/domains/{domain}/verify.
func (s *DomainsService) Verify(ctx context.Context, domain string) (*DomainVerifyResponse, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out DomainVerifyResponse
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/domains/"+seg+"/verify", map[string]any{}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Audit runs a deliverability audit via GET /v1/domains/{domain}/audit.
func (s *DomainsService) Audit(ctx context.Context, domain string) (*DomainAuditResponse, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out DomainAuditResponse
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/domains/"+seg+"/audit", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BimiGet fetches BIMI configuration via GET /v1/domains/{domain}/bimi.
func (s *DomainsService) BimiGet(ctx context.Context, domain string) (*BimiConfig, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out BimiConfig
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/domains/"+seg+"/bimi", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BimiDelete removes BIMI configuration via DELETE /v1/domains/{domain}/bimi.
func (s *DomainsService) BimiDelete(ctx context.Context, domain string) (*BimiDeleteResponse, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out BimiDeleteResponse
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/domains/"+seg+"/bimi", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MtaStsGet fetches Hosted MTA-STS configuration via GET /v1/domains/{domain}/mtasts.
func (s *DomainsService) MtaStsGet(ctx context.Context, domain string) (map[string]any, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/domains/"+seg+"/mtasts", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MtaStsSet updates Hosted MTA-STS configuration via PUT /v1/domains/{domain}/mtasts.
func (s *DomainsService) MtaStsSet(ctx context.Context, domain string, body map[string]any) (map[string]any, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodPut, "/v1/domains/"+seg+"/mtasts", body, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MtaStsDelete removes Hosted MTA-STS configuration via DELETE /v1/domains/{domain}/mtasts.
func (s *DomainsService) MtaStsDelete(ctx context.Context, domain string) (map[string]any, error) {
	seg, err := safeDomain(domain)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/domains/"+seg+"/mtasts", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
