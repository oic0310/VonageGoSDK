package subaccounts

import (
	"context"
	"net/http"
	"net/url"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// DefaultBaseURL is the Vonage Subaccounts API base URL.
const DefaultBaseURL = "https://api.nexmo.com"

// Client is a Vonage Subaccounts API client. It authenticates with the
// primary account's API key/secret.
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

// NewClientFromCredentials creates a new Subaccounts API client. The primary
// account's API key credentials are required.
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

// List retrieves the primary account and all its subaccounts.
func (c *Client) List(ctx context.Context) (*SubaccountsList, error) {
	var out listResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.accountURL("/subaccounts"),
		Auth:   vonage.AuthBasic,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &SubaccountsList{
		PrimaryAccount: out.Embedded.PrimaryAccount,
		Subaccounts:    out.Embedded.Subaccounts,
	}, nil
}

// Create creates a new subaccount under the primary account.
func (c *Client) Create(ctx context.Context, req *CreateSubaccountRequest) (*Account, error) {
	var out Account
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.accountURL("/subaccounts"),
		JSONBody: req,
		Auth:     vonage.AuthBasic,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Get retrieves a subaccount by its API key.
func (c *Client) Get(ctx context.Context, subaccountKey string) (*Account, error) {
	var out Account
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.accountURL("/subaccounts/" + url.PathEscape(subaccountKey)),
		Auth:   vonage.AuthBasic,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update modifies a subaccount (suspension, balance sharing, name).
func (c *Client) Update(ctx context.Context, subaccountKey string, req *UpdateSubaccountRequest) (*Account, error) {
	var out Account
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPatch,
		URL:      c.accountURL("/subaccounts/" + url.PathEscape(subaccountKey)),
		JSONBody: req,
		Auth:     vonage.AuthBasic,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListBalanceTransfers lists balance transfers.
func (c *Client) ListBalanceTransfers(ctx context.Context, opts *ListTransfersOptions) ([]BalanceTransfer, error) {
	var out balanceTransfersResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.accountURL("/balance-transfers"),
		Query:  transfersQuery(opts),
		Auth:   vonage.AuthBasic,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return out.Embedded.BalanceTransfers, nil
}

// TransferBalance transfers balance between the primary account and a
// subaccount.
func (c *Client) TransferBalance(ctx context.Context, req *TransferRequest) (*BalanceTransfer, error) {
	var out BalanceTransfer
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.accountURL("/balance-transfers"),
		JSONBody: req,
		Auth:     vonage.AuthBasic,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListCreditTransfers lists credit transfers.
func (c *Client) ListCreditTransfers(ctx context.Context, opts *ListTransfersOptions) ([]CreditTransfer, error) {
	var out creditTransfersResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.accountURL("/credit-transfers"),
		Query:  transfersQuery(opts),
		Auth:   vonage.AuthBasic,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return out.Embedded.CreditTransfers, nil
}

// TransferCredit transfers credit between the primary account and a
// subaccount.
func (c *Client) TransferCredit(ctx context.Context, req *TransferRequest) (*CreditTransfer, error) {
	var out CreditTransfer
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.accountURL("/credit-transfers"),
		JSONBody: req,
		Auth:     vonage.AuthBasic,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// TransferNumber transfers a number between the primary account and a
// subaccount.
func (c *Client) TransferNumber(ctx context.Context, req *NumberTransferRequest) (*NumberTransfer, error) {
	var out NumberTransfer
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.accountURL("/transfer-number"),
		JSONBody: req,
		Auth:     vonage.AuthBasic,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) accountURL(suffix string) string {
	return c.baseURL + "/accounts/" + url.PathEscape(c.api.Credentials.APIKey) + suffix
}

func transfersQuery(opts *ListTransfersOptions) url.Values {
	query := url.Values{}
	if opts != nil {
		if opts.StartDate != "" {
			query.Set("start_date", opts.StartDate)
		}
		if opts.EndDate != "" {
			query.Set("end_date", opts.EndDate)
		}
		if opts.Subaccount != "" {
			query.Set("subaccount", opts.Subaccount)
		}
	}
	return query
}
