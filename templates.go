package impulsemail

import (
	"context"
	"net/http"
	"net/url"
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

// Compile compiles Visual Blocks, MJML, or Master Layout composition via POST /v1/templates/compile.
func (s *TemplatesService) Compile(ctx context.Context, params map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/templates/compile", params, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListLayouts returns configured Master Layouts via GET /v1/layouts.
func (s *TemplatesService) ListLayouts(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/layouts", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SaveLayout creates or updates a Master Layout via POST /v1/layouts.
func (s *TemplatesService) SaveLayout(ctx context.Context, params map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/layouts", params, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteLayout deletes a Master Layout via DELETE /v1/layouts/{slug}.
func (s *TemplatesService) DeleteLayout(ctx context.Context, slug string) (map[string]any, error) {
	seg, err := safePathSegment(slug, "slug")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/layouts/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListTopics lists preference-center subscription topics via GET /v1/topics.
func (s *TemplatesService) ListTopics(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/topics", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SaveTopic creates or updates a subscription topic via POST /v1/topics.
func (s *TemplatesService) SaveTopic(ctx context.Context, params map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodPost, "/v1/topics", params, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteTopic removes a subscription topic via DELETE /v1/topics/{slug}.
func (s *TemplatesService) DeleteTopic(ctx context.Context, slug string) (map[string]any, error) {
	seg, err := safePathSegment(slug, "slug")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodDelete, "/v1/topics/"+seg, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPreferences returns per-topic subscription status & signed preference token via GET /v1/preferences/{email}.
func (s *TemplatesService) GetPreferences(ctx context.Context, email string) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodGet, "/v1/preferences/"+url.PathEscape(email), nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdatePreferences updates per-topic subscription preferences via PUT /v1/preferences/{email}.
func (s *TemplatesService) UpdatePreferences(ctx context.Context, email string, topics map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := s.client.doRequest(ctx, http.MethodPut, "/v1/preferences/"+url.PathEscape(email), map[string]any{"topics": topics}, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
