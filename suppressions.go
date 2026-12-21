package impulsemail

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SuppressionsListParams filters GET /v1/suppressions.
type SuppressionsListParams struct {
	Search string
	Limit  int
	Cursor string
}

// Suppression represents a suppressed recipient email address.
type Suppression struct {
	Email     string `json:"email"`
	Kind      string `json:"kind,omitempty"`
	Reason    string `json:"reason,omitempty"`
	TS        string `json:"ts,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// SuppressionsListResponse is returned by GET /v1/suppressions.
type SuppressionsListResponse struct {
	Suppressions []Suppression `json:"suppressions,omitempty"`
	Items        []Suppression `json:"items,omitempty"`
	Cursor       any           `json:"cursor,omitempty"`
	Total        int           `json:"total,omitempty"`
}

// SuppressionMutationResponse is returned by POST /v1/suppressions and DELETE /v1/suppressions/{email}.
type SuppressionMutationResponse struct {
	Email      string `json:"email,omitempty"`
	Suppressed bool   `json:"suppressed,omitempty"`
	Deleted    bool   `json:"deleted,omitempty"`
	Released   bool   `json:"released,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// SuppressionsService manages suppressed recipient addresses.
type SuppressionsService struct {
	client *Client
}

// List returns suppressed addresses via GET /v1/suppressions.
func (s *SuppressionsService) List(ctx context.Context, params *SuppressionsListParams) (*SuppressionsListResponse, error) {
	path := "/v1/suppressions"
	if params != nil {
		q := url.Values{}
		if params.Search != "" {
			q.Set("search", params.Search)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
		if enc := q.Encode(); enc != "" {
			path += "?" + enc
		}
	}
	var out SuppressionsListResponse
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Add adds an email address to the suppression list via POST /v1/suppressions.
func (s *SuppressionsService) Add(ctx context.Context, email string, reason ...string) (*SuppressionMutationResponse, error) {
	clean := strings.TrimSpace(email)
	if clean == "" {
		return nil, errors.New("invalid email")
	}
	r := "manual"
	if len(reason) > 0 && strings.TrimSpace(reason[0]) != "" {
		r = strings.TrimSpace(reason[0])
	}
	var out SuppressionMutationResponse
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/suppressions", map[string]any{
		"email":  clean,
		"reason": r,
	}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Remove releases an email address from the suppression list via DELETE /v1/suppressions/{email}.
func (s *SuppressionsService) Remove(ctx context.Context, email string) (*SuppressionMutationResponse, error) {
	seg, err := safePathSegment(email, "email")
	if err != nil {
		return nil, err
	}
	var out SuppressionMutationResponse
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/suppressions/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
