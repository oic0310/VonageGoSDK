package numberinsight

import (
	"context"
	"net/http"
	"net/url"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// DefaultBaseURL is the Vonage Number Insight API base URL.
const DefaultBaseURL = "https://api.nexmo.com"

// Client is a Vonage Number Insight API client.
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

// NewClientFromCredentials creates a new Number Insight API client. API key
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

// Basic performs a basic (free) number lookup.
func (c *Client) Basic(ctx context.Context, number string, opts *Options) (*BasicResult, error) {
	var out BasicResult
	if err := c.lookup(ctx, "/ni/basic/json", number, opts, &out); err != nil {
		return nil, err
	}
	if out.Status != 0 {
		return nil, &Error{Status: out.Status, Message: out.StatusMessage}
	}
	return &out, nil
}

// Standard performs a standard number lookup.
func (c *Client) Standard(ctx context.Context, number string, opts *Options) (*StandardResult, error) {
	var out StandardResult
	if err := c.lookup(ctx, "/ni/standard/json", number, opts, &out); err != nil {
		return nil, err
	}
	if out.Status != 0 {
		return nil, &Error{Status: out.Status, Message: out.StatusMessage}
	}
	return &out, nil
}

// Advanced performs an advanced synchronous number lookup.
func (c *Client) Advanced(ctx context.Context, number string, opts *Options) (*AdvancedResult, error) {
	var out AdvancedResult
	if err := c.lookup(ctx, "/ni/advanced/json", number, opts, &out); err != nil {
		return nil, err
	}
	if out.Status != 0 {
		return nil, &Error{Status: out.Status, Message: out.StatusMessage}
	}
	return &out, nil
}

// AdvancedAsync starts an advanced asynchronous lookup. The full insight is
// POSTed to callbackURL when ready.
func (c *Client) AdvancedAsync(ctx context.Context, number, callbackURL string, opts *Options) (*AsyncResult, error) {
	query := url.Values{}
	query.Set("number", number)
	query.Set("callback", callbackURL)
	if opts != nil && opts.Country != "" {
		query.Set("country", opts.Country)
	}
	var out AsyncResult
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/ni/advanced/async/json",
		Query:  query,
		Auth:   vonage.AuthKeyParams,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	if out.Status != 0 {
		msg := out.StatusMessage
		if msg == "" {
			msg = out.ErrorText
		}
		return nil, &Error{Status: out.Status, Message: msg}
	}
	return &out, nil
}

func (c *Client) lookup(ctx context.Context, path, number string, opts *Options, out interface{}) error {
	query := url.Values{}
	query.Set("number", number)
	if opts != nil && opts.Country != "" {
		query.Set("country", opts.Country)
	}
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + path,
		Query:  query,
		Auth:   vonage.AuthKeyParams,
		Out:    out,
	})
}
