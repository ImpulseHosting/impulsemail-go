package impulsemail

import (
	"context"
	"net/http"
)

// TeamMember represents a workspace team member with an RBAC role.
type TeamMember struct {
	ID             int64  `json:"id"`
	Email          string `json:"email"`
	DisplayName    string `json:"display_name,omitempty"`
	Role           string `json:"role"`
	Status         string `json:"status,omitempty"`
	InvitedByEmail string `json:"invited_by_email,omitempty"`
	LastLoginAt    string `json:"last_login_at,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
}

// TeamListResponse is returned by GET /v1/team.
type TeamListResponse struct {
	Members []TeamMember `json:"members"`
	Total   int          `json:"total,omitempty"`
}

// TeamRemoveResponse is returned by DELETE /v1/team/{id}.
type TeamRemoveResponse struct {
	ID      int64 `json:"id,omitempty"`
	Removed bool  `json:"removed,omitempty"`
	Deleted bool  `json:"deleted,omitempty"`
}

// TeamService manages workspace team members and RBAC roles.
type TeamService struct {
	client *Client
}

// List returns workspace team members via GET /v1/team.
func (s *TeamService) List(ctx context.Context) (*TeamListResponse, error) {
	var out TeamListResponse
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/team", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Invite invites a workspace team member via POST /v1/team.
func (s *TeamService) Invite(ctx context.Context, email, role string, displayName ...string) (*TeamMember, error) {
	payload := map[string]any{
		"email": email,
		"role":  role,
	}
	if len(displayName) > 0 && displayName[0] != "" {
		payload["display_name"] = displayName[0]
	}
	var out TeamMember
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/team", payload, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRole changes a team member's role via PATCH /v1/team/{id}.
func (s *TeamService) UpdateRole(ctx context.Context, id int64, role string) (*TeamMember, error) {
	seg, err := safeIntID(id, "team member id")
	if err != nil {
		return nil, err
	}
	var out TeamMember
	if err := s.client.doRequest(ctx, http.MethodPatch, "/v1/team/"+seg, map[string]any{"role": role}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Remove deletes a team member via DELETE /v1/team/{id}.
func (s *TeamService) Remove(ctx context.Context, id int64) (*TeamRemoveResponse, error) {
	seg, err := safeIntID(id, "team member id")
	if err != nil {
		return nil, err
	}
	var out TeamRemoveResponse
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/team/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
