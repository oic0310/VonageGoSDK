package verify

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// ========================================
// Verify v2 templates
// ========================================

func (c *Client) templatesURL() string {
	return c.baseURL + "/v2/verify/templates"
}

func (c *Client) templateURL(templateID string) string {
	return c.templatesURL() + "/" + url.PathEscape(templateID)
}

func pageQuery(page, pageSize int) url.Values {
	query := url.Values{}
	if page > 0 {
		query.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		query.Set("page_size", strconv.Itoa(pageSize))
	}
	return query
}

// ListTemplates lists Verify v2 templates (GET /v2/verify/templates).
// Pass 0 for page/pageSize to use the API defaults.
func (c *Client) ListTemplates(ctx context.Context, page, pageSize int) (*TemplateList, error) {
	var resp TemplateList
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.templatesURL(),
		Query:  pageQuery(page, pageSize),
		Auth:   c.authV2,
		Out:    &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateTemplate creates a Verify v2 template (POST /v2/verify/templates).
func (c *Client) CreateTemplate(ctx context.Context, name string) (*Template, error) {
	var resp Template
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.templatesURL(),
		JSONBody: map[string]string{"name": name},
		Auth:     c.authV2,
		Out:      &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTemplate retrieves a template (GET /v2/verify/templates/{template_id}).
func (c *Client) GetTemplate(ctx context.Context, templateID string) (*Template, error) {
	var resp Template
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.templateURL(templateID),
		Auth:   c.authV2,
		Out:    &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateTemplate updates a template (PATCH /v2/verify/templates/{template_id}).
func (c *Client) UpdateTemplate(ctx context.Context, templateID string, update *TemplateUpdate) (*Template, error) {
	var resp Template
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPatch,
		URL:      c.templateURL(templateID),
		JSONBody: update,
		Auth:     c.authV2,
		Out:      &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteTemplate deletes a template
// (DELETE /v2/verify/templates/{template_id}).
func (c *Client) DeleteTemplate(ctx context.Context, templateID string) error {
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method:     http.MethodDelete,
		URL:        c.templateURL(templateID),
		Auth:       c.authV2,
		OKStatuses: []int{http.StatusNoContent},
	})
}

// ========================================
// Verify v2 template fragments
// ========================================

func (c *Client) fragmentsURL(templateID string) string {
	return c.templateURL(templateID) + "/template_fragments"
}

func (c *Client) fragmentURL(templateID, fragmentID string) string {
	return c.fragmentsURL(templateID) + "/" + url.PathEscape(fragmentID)
}

// ListTemplateFragments lists a template's fragments
// (GET /v2/verify/templates/{template_id}/template_fragments).
// Pass 0 for page/pageSize to use the API defaults.
func (c *Client) ListTemplateFragments(ctx context.Context, templateID string, page, pageSize int) (*TemplateFragmentList, error) {
	var resp TemplateFragmentList
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.fragmentsURL(templateID),
		Query:  pageQuery(page, pageSize),
		Auth:   c.authV2,
		Out:    &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateTemplateFragment creates a template fragment
// (POST /v2/verify/templates/{template_id}/template_fragments).
func (c *Client) CreateTemplateFragment(ctx context.Context, templateID string, fragment *TemplateFragmentRequest) (*TemplateFragment, error) {
	var resp TemplateFragment
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.fragmentsURL(templateID),
		JSONBody: fragment,
		Auth:     c.authV2,
		Out:      &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTemplateFragment retrieves a template fragment
// (GET /v2/verify/templates/{template_id}/template_fragments/{fragment_id}).
func (c *Client) GetTemplateFragment(ctx context.Context, templateID, fragmentID string) (*TemplateFragment, error) {
	var resp TemplateFragment
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.fragmentURL(templateID, fragmentID),
		Auth:   c.authV2,
		Out:    &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateTemplateFragment updates a template fragment's text
// (PATCH /v2/verify/templates/{template_id}/template_fragments/{fragment_id}).
func (c *Client) UpdateTemplateFragment(ctx context.Context, templateID, fragmentID, text string) (*TemplateFragment, error) {
	var resp TemplateFragment
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPatch,
		URL:      c.fragmentURL(templateID, fragmentID),
		JSONBody: map[string]string{"text": text},
		Auth:     c.authV2,
		Out:      &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteTemplateFragment deletes a template fragment
// (DELETE /v2/verify/templates/{template_id}/template_fragments/{fragment_id}).
func (c *Client) DeleteTemplateFragment(ctx context.Context, templateID, fragmentID string) error {
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method:     http.MethodDelete,
		URL:        c.fragmentURL(templateID, fragmentID),
		Auth:       c.authV2,
		OKStatuses: []int{http.StatusNoContent},
	})
}
