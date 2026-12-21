package impulsemail

import (
	"context"
	"net/http"
)

// TemplateSummary describes a stored template returned by GET /v1/templates.
type TemplateSummary struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Subject   string `json:"subject"`
	UpdatedAt string `json:"updated_at"`
}

// Template is a full stored template record.
type Template struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Subject   string `json:"subject"`
	HTML      string `json:"html"`
	Text      string `json:"text"`
	UpdatedAt string `json:"updated_at"`
}

// TemplateSaveRequest contains fields for creating or updating a template.
type TemplateSaveRequest struct {
	Name    string `json:"name,omitempty"`
	Subject string `json:"subject,omitempty"`
	HTML    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
}

// TemplateListResponse is returned by GET /v1/templates.
type TemplateListResponse struct {
	Templates []TemplateSummary `json:"templates"`
	Total     int               `json:"total"`
}

// TemplateDeleteResponse is returned by DELETE /v1/templates/{slug}.
type TemplateDeleteResponse struct {
	Slug    string `json:"slug"`
	Deleted bool   `json:"deleted"`
}

// TemplatesService manages stored email templates.
type TemplatesService struct {
	client *Client
}

// List returns all stored templates via GET /v1/templates.
func (s *TemplatesService) List(ctx context.Context) (*TemplateListResponse, error) {
	var out TemplateListResponse
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/templates", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get fetches a single template via GET /v1/templates/{slug}.
func (s *TemplatesService) Get(ctx context.Context, slug string) (*Template, error) {
	seg, err := safePathSegment(slug, "slug")
	if err != nil {
		return nil, err
	}
	var out Template
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/templates/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Save creates or updates a template via POST /v1/templates.
func (s *TemplatesService) Save(ctx context.Context, slug string, req TemplateSaveRequest) (*Template, error) {
	payload := struct {
		Slug    string `json:"slug"`
		Name    string `json:"name,omitempty"`
		Subject string `json:"subject,omitempty"`
		HTML    string `json:"html,omitempty"`
		Text    string `json:"text,omitempty"`
	}{
		Slug:    slug,
		Name:    req.Name,
		Subject: req.Subject,
		HTML:    req.HTML,
		Text:    req.Text,
	}
	var out Template
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/templates", payload, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a template via DELETE /v1/templates/{slug}.
func (s *TemplatesService) Delete(ctx context.Context, slug string) (*TemplateDeleteResponse, error) {
	seg, err := safePathSegment(slug, "slug")
	if err != nil {
		return nil, err
	}
	var out TemplateDeleteResponse
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/templates/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
