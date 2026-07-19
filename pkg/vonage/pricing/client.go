package pricing

import (
	"context"
	"net/http"
	"net/url"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// DefaultBaseURL is the Vonage Pricing API base URL.
const DefaultBaseURL = "https://rest.nexmo.com"

// Client is a Vonage Pricing API client.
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

// NewClientFromCredentials creates a new Pricing API client. API key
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

// GetCountryPricing retrieves outbound pricing for a single country
// (two-letter country code, e.g. "JP").
func (c *Client) GetCountryPricing(ctx context.Context, typ Type, country string) (*CountryPricing, error) {
	query := url.Values{}
	query.Set("country", country)
	var out CountryPricing
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/account/get-pricing/outbound/" + url.PathEscape(string(typ)),
		Query:  query,
		Auth:   vonage.AuthKeyParams,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPrefixPricing retrieves outbound pricing for all countries sharing an
// international dialing prefix (e.g. "81").
func (c *Client) GetPrefixPricing(ctx context.Context, typ Type, prefix string) (*PricingList, error) {
	query := url.Values{}
	query.Set("prefix", prefix)
	var out PricingList
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/account/get-prefix-pricing/outbound/" + url.PathEscape(string(typ)),
		Query:  query,
		Auth:   vonage.AuthKeyParams,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetFullPricing retrieves outbound pricing for all countries.
func (c *Client) GetFullPricing(ctx context.Context, typ Type) (*PricingList, error) {
	var out PricingList
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/account/get-full-pricing/outbound/" + url.PathEscape(string(typ)),
		Auth:   vonage.AuthKeyParams,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}
