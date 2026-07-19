package account

import (
	"context"
	"net/http"
	"net/url"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

const (
	// DefaultRESTBaseURL is the base URL for balance, top-up and settings.
	DefaultRESTBaseURL = "https://rest.nexmo.com"
	// DefaultAPIBaseURL is the base URL for the API secrets endpoints.
	DefaultAPIBaseURL = "https://api.nexmo.com"
)

// Client is a Vonage Account API client.
type Client struct {
	api         *vonage.APIClient
	restBaseURL string
	apiBaseURL  string
}

// ClientOption is a functional option for configuring the client.
type ClientOption func(*Client)

// WithBaseURL overrides both base URLs (useful for testing).
func WithBaseURL(u string) ClientOption {
	return func(c *Client) {
		c.restBaseURL = u
		c.apiBaseURL = u
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.api.HTTPClient = httpClient
	}
}

// NewClientFromCredentials creates a new Account API client. API key
// credentials are required.
func NewClientFromCredentials(creds *vonage.Credentials, opts ...ClientOption) (*Client, error) {
	if creds == nil || !creds.HasAPIKey() {
		return nil, vonage.ErrNotConfigured
	}
	c := &Client{
		api:         vonage.NewAPIClient(creds),
		restBaseURL: DefaultRESTBaseURL,
		apiBaseURL:  DefaultAPIBaseURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// GetBalance retrieves the current account balance.
func (c *Client) GetBalance(ctx context.Context) (*Balance, error) {
	var out Balance
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.restBaseURL + "/account/get-balance",
		Auth:   vonage.AuthKeyParams,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// TopUp tops up the account balance using a transaction reference from a
// previous auto-reload enabled payment.
func (c *Client) TopUp(ctx context.Context, trx string) error {
	form := url.Values{}
	form.Set("trx", trx)
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.restBaseURL + "/account/top-up",
		FormBody: form,
		Auth:     vonage.AuthKeyParams,
	})
}

// UpdateSettings updates the default incoming SMS and delivery receipt
// webhook URLs. Empty fields are left unchanged.
func (c *Client) UpdateSettings(ctx context.Context, req *SettingsRequest) (*Settings, error) {
	form := url.Values{}
	if req != nil {
		if req.MOCallbackURL != "" {
			form.Set("moCallBackUrl", req.MOCallbackURL)
		}
		if req.DRCallbackURL != "" {
			form.Set("drCallBackUrl", req.DRCallbackURL)
		}
	}
	var out Settings
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.restBaseURL + "/account/settings",
		FormBody: form,
		Auth:     vonage.AuthKeyParams,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSecrets lists the API secrets of the account.
func (c *Client) ListSecrets(ctx context.Context) ([]Secret, error) {
	var out secretsListResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.secretsURL(""),
		Auth:   vonage.AuthBasic,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return out.Embedded.Secrets, nil
}

// CreateSecret creates a new API secret.
func (c *Client) CreateSecret(ctx context.Context, secret string) (*Secret, error) {
	var out Secret
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.secretsURL(""),
		JSONBody: map[string]string{"secret": secret},
		Auth:     vonage.AuthBasic,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSecret retrieves a single API secret by ID.
func (c *Client) GetSecret(ctx context.Context, secretID string) (*Secret, error) {
	var out Secret
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.secretsURL(secretID),
		Auth:   vonage.AuthBasic,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteSecret revokes an API secret by ID.
func (c *Client) DeleteSecret(ctx context.Context, secretID string) error {
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodDelete,
		URL:    c.secretsURL(secretID),
		Auth:   vonage.AuthBasic,
	})
}

func (c *Client) secretsURL(secretID string) string {
	u := c.apiBaseURL + "/accounts/" + url.PathEscape(c.api.Credentials.APIKey) + "/secrets"
	if secretID != "" {
		u += "/" + url.PathEscape(secretID)
	}
	return u
}
