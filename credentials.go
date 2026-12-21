package impulsemail

import (
	"context"
	"net/http"
)

// Credential represents an API or SMTP credential.
type Credential struct {
	ID             int64  `json:"id"`
	Kind           string `json:"kind,omitempty"`
	Scope          string `json:"scope,omitempty"`
	Label          string `json:"label,omitempty"`
	Username       string `json:"username,omitempty"`
	KeyPrefix      string `json:"key_prefix,omitempty"`
	Secret         string `json:"secret,omitempty"`
	Password       string `json:"password,omitempty"`
	AllowedDomains any    `json:"allowed_domains,omitempty"`
	AllowedIPs     any    `json:"allowed_ips,omitempty"`
	Status         string `json:"status,omitempty"`
	LastUsedAt     string `json:"last_used_at,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
}

// CredentialsListResponse is returned by GET /v1/credentials.
type CredentialsListResponse struct {
	Credentials []Credential `json:"credentials"`
	Total       int          `json:"total,omitempty"`
}

// CreateCredentialRequest holds fields for POST /v1/credentials.
type CreateCredentialRequest struct {
	Kind           string   `json:"kind,omitempty"`
	Scope          string   `json:"scope,omitempty"`
	Label          string   `json:"label,omitempty"`
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	AllowedIPs     []string `json:"allowed_ips,omitempty"`
}

// RevokeCredentialResponse is returned by DELETE /v1/credentials/{id}.
type RevokeCredentialResponse struct {
	ID      int64 `json:"id,omitempty"`
	Revoked bool  `json:"revoked,omitempty"`
	Deleted bool  `json:"deleted,omitempty"`
}

// CredentialsService manages API and SMTP credentials.
type CredentialsService struct {
	client *Client
}

// List returns configured credentials via GET /v1/credentials.
func (s *CredentialsService) List(ctx context.Context) (*CredentialsListResponse, error) {
	var out CredentialsListResponse
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/credentials", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create mints a new credential via POST /v1/credentials.
func (s *CredentialsService) Create(ctx context.Context, req CreateCredentialRequest) (*Credential, error) {
	var out Credential
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/credentials", req, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Revoke revokes a credential via DELETE /v1/credentials/{id}.
func (s *CredentialsService) Revoke(ctx context.Context, id int64) (*RevokeCredentialResponse, error) {
	seg, err := safeIntID(id, "credential id")
	if err != nil {
		return nil, err
	}
	var out RevokeCredentialResponse
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/credentials/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
