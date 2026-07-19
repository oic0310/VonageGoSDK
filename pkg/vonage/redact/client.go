package redact

import (
	"context"
	"net/http"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// DefaultBaseURL is the Vonage Redact API base URL.
const DefaultBaseURL = "https://api.nexmo.com"

// Client is a Vonage Redact API client.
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

// NewClientFromCredentials creates a new Redact API client. API key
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

// RedactTransaction redacts a specific transaction. id is the transaction ID
// (e.g. a message ID or call UUID) and product the Vonage product it belongs
// to. For the sms and messages products, opts.Type must specify the message
// direction.
func (c *Client) RedactTransaction(ctx context.Context, id string, product Product, opts *TransactionOptions) error {
	req := transactionRequest{ID: id, Product: product}
	if opts != nil {
		req.Type = opts.Type
	}
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/v1/redact/transaction",
		JSONBody: &req,
		Auth:     vonage.AuthBasic,
	})
}
