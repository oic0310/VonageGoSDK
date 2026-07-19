package users

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// DefaultBaseURL is the Vonage Users API base URL.
const DefaultBaseURL = "https://api.nexmo.com"

// Client is a Vonage Users API v1 client.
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

// NewClientFromCredentials creates a new Users API client. Application
// credentials (application ID and private key) are required.
func NewClientFromCredentials(creds *vonage.Credentials, opts ...ClientOption) (*Client, error) {
	if creds == nil || !creds.HasApplication() {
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

// List retrieves a page of users.
func (c *Client) List(ctx context.Context, opts *ListOptions) (*ListResponse, error) {
	query := url.Values{}
	if opts != nil {
		if opts.PageSize > 0 {
			query.Set("page_size", strconv.Itoa(opts.PageSize))
		}
		if opts.Order != "" {
			query.Set("order", opts.Order)
		}
		if opts.Cursor != "" {
			query.Set("cursor", opts.Cursor)
		}
		if opts.Name != "" {
			query.Set("name", opts.Name)
		}
	}
	var out ListResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/v1/users",
		Query:  query,
		Auth:   vonage.AuthJWT,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll retrieves all users, following the paging cursors. opts.Cursor
// selects the starting page; subsequent cursors are tracked automatically.
func (c *Client) ListAll(ctx context.Context, opts *ListOptions) ([]User, error) {
	var pageOpts ListOptions
	if opts != nil {
		pageOpts = *opts
	}
	var all []User
	for {
		page, err := c.List(ctx, &pageOpts)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Users()...)
		next := page.NextCursor()
		if next == "" {
			return all, nil
		}
		pageOpts.Cursor = next
	}
}

// Create creates a new user.
func (c *Client) Create(ctx context.Context, user *User) (*User, error) {
	var out User
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/v1/users",
		JSONBody: user,
		Auth:     vonage.AuthJWT,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Get retrieves a user by ID.
func (c *Client) Get(ctx context.Context, userID string) (*User, error) {
	var out User
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.userURL(userID),
		Auth:   vonage.AuthJWT,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update modifies a user.
func (c *Client) Update(ctx context.Context, userID string, user *User) (*User, error) {
	var out User
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPatch,
		URL:      c.userURL(userID),
		JSONBody: user,
		Auth:     vonage.AuthJWT,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a user by ID.
func (c *Client) Delete(ctx context.Context, userID string) error {
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodDelete,
		URL:    c.userURL(userID),
		Auth:   vonage.AuthJWT,
	})
}

func (c *Client) userURL(userID string) string {
	return c.baseURL + "/v1/users/" + url.PathEscape(userID)
}
