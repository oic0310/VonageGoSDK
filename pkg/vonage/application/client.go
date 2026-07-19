package application

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// DefaultBaseURL is the Vonage Applications API base URL.
const DefaultBaseURL = "https://api.nexmo.com"

// Client is a Vonage Applications API v2 client.
type Client struct {
	api     *vonage.APIClient
	baseURL string
}

// ClientOption is a functional option for configuring the client.
type ClientOption func(*Client)

// WithBaseURL overrides the base URL (useful for testing).
func WithBaseURL(u string) ClientOption {
	return func(c *Client) {
		c.baseURL = u
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.api.HTTPClient = httpClient
	}
}

// NewClientFromCredentials creates a new Applications API client. API key
// credentials are required.
func NewClientFromCredentials(creds *vonage.Credentials, opts ...ClientOption) (*Client, error) {
	if creds == nil || !creds.HasAPIKey() {
		return nil, vonage.ErrNotConfigured
	}
	c := &Client{
		api:     vonage.NewAPIClient(creds),
		baseURL: DefaultBaseURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// List retrieves a page of applications.
func (c *Client) List(ctx context.Context, opts *ListOptions) (*ListResponse, error) {
	query := url.Values{}
	if opts != nil {
		if opts.PageSize > 0 {
			query.Set("page_size", strconv.Itoa(opts.PageSize))
		}
		if opts.Page > 0 {
			query.Set("page", strconv.Itoa(opts.Page))
		}
	}
	var out ListResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/v2/applications",
		Query:  query,
		Auth:   vonage.AuthBasic,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Create creates a new application.
func (c *Client) Create(ctx context.Context, app *Application) (*Application, error) {
	var out Application
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/v2/applications",
		JSONBody: app,
		Auth:     vonage.AuthBasic,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Get retrieves an application by ID.
func (c *Client) Get(ctx context.Context, appID string) (*Application, error) {
	var out Application
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.applicationURL(appID),
		Auth:   vonage.AuthBasic,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update replaces the definition of an application.
func (c *Client) Update(ctx context.Context, appID string, app *Application) (*Application, error) {
	var out Application
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPut,
		URL:      c.applicationURL(appID),
		JSONBody: app,
		Auth:     vonage.AuthBasic,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes an application by ID.
func (c *Client) Delete(ctx context.Context, appID string) error {
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodDelete,
		URL:    c.applicationURL(appID),
		Auth:   vonage.AuthBasic,
	})
}

func (c *Client) applicationURL(appID string) string {
	return c.baseURL + "/v2/applications/" + url.PathEscape(appID)
}
