package impulsemail

import (
	"context"
	"net/http"
)

// Domain represents a configured sending domain for the tenant.
type Domain struct {
	Domain        string `json:"domain"`
	Status        string `json:"status,omitempty"`
	Verified      bool   `json:"verified,omitempty"`
	DKIMSelector  string `json:"dkim_selector,omitempty"`
	ListUnsubMode string `json:"list_unsub_mode,omitempty"`
}

// DomainListResponse is returned by GET /v1/domains.
type DomainListResponse struct {
	Domains []Domain `json:"domains"`
	Total   int      `json:"total,omitempty"`
}

// DomainsService lists sending domains.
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
