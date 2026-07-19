package numbers

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// DefaultBaseURL is the Vonage Numbers API base URL.
const DefaultBaseURL = "https://rest.nexmo.com"

// Client is a Vonage Numbers API client.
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

// NewClientFromCredentials creates a new Numbers API client. API key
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

// List retrieves the numbers owned by the account.
func (c *Client) List(ctx context.Context, opts *ListOptions) (*OwnedNumbersResponse, error) {
	query := url.Values{}
	if opts != nil {
		if opts.ApplicationID != "" {
			query.Set("application_id", opts.ApplicationID)
		}
		if opts.HasApplication != nil {
			query.Set("has_application", strconv.FormatBool(*opts.HasApplication))
		}
		if opts.Country != "" {
			query.Set("country", opts.Country)
		}
		if opts.Pattern != "" {
			query.Set("pattern", opts.Pattern)
		}
		if opts.SearchPattern != nil {
			query.Set("search_pattern", strconv.Itoa(int(*opts.SearchPattern)))
		}
		if opts.Size > 0 {
			query.Set("size", strconv.Itoa(opts.Size))
		}
		if opts.Index > 0 {
			query.Set("index", strconv.Itoa(opts.Index))
		}
	}
	var out OwnedNumbersResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/account/numbers",
		Query:  query,
		Auth:   vonage.AuthKeyParams,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Search retrieves numbers available for purchase in a country.
func (c *Client) Search(ctx context.Context, country string, opts *SearchOptions) (*SearchResponse, error) {
	query := url.Values{}
	query.Set("country", country)
	if opts != nil {
		if opts.Type != "" {
			query.Set("type", opts.Type)
		}
		if opts.Pattern != "" {
			query.Set("pattern", opts.Pattern)
		}
		if opts.SearchPattern != nil {
			query.Set("search_pattern", strconv.Itoa(int(*opts.SearchPattern)))
		}
		if opts.Features != "" {
			query.Set("features", opts.Features)
		}
		if opts.Size > 0 {
			query.Set("size", strconv.Itoa(opts.Size))
		}
		if opts.Index > 0 {
			query.Set("index", strconv.Itoa(opts.Index))
		}
	}
	var out SearchResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/number/search",
		Query:  query,
		Auth:   vonage.AuthKeyParams,
		Out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Buy purchases an available number. targetAPIKey optionally buys the
// number on behalf of a subaccount; pass "" to buy for this account.
func (c *Client) Buy(ctx context.Context, country, msisdn, targetAPIKey string) error {
	form := url.Values{}
	form.Set("country", country)
	form.Set("msisdn", msisdn)
	if targetAPIKey != "" {
		form.Set("target_api_key", targetAPIKey)
	}
	return c.doAction(ctx, "/number/buy", form)
}

// Cancel releases an owned number. targetAPIKey optionally cancels a number
// owned by a subaccount; pass "" for this account.
func (c *Client) Cancel(ctx context.Context, country, msisdn, targetAPIKey string) error {
	form := url.Values{}
	form.Set("country", country)
	form.Set("msisdn", msisdn)
	if targetAPIKey != "" {
		form.Set("target_api_key", targetAPIKey)
	}
	return c.doAction(ctx, "/number/cancel", form)
}

// Update changes the attributes of an owned number.
func (c *Client) Update(ctx context.Context, country, msisdn string, opts *UpdateOptions) error {
	form := url.Values{}
	form.Set("country", country)
	form.Set("msisdn", msisdn)
	if opts != nil {
		if opts.AppID != "" {
			form.Set("app_id", opts.AppID)
		}
		if opts.MOHTTPURL != "" {
			form.Set("moHttpUrl", opts.MOHTTPURL)
		}
		if opts.MOSMPPSysType != "" {
			form.Set("moSmppSysType", opts.MOSMPPSysType)
		}
		if opts.VoiceCallbackType != "" {
			form.Set("voiceCallbackType", opts.VoiceCallbackType)
		}
		if opts.VoiceCallbackValue != "" {
			form.Set("voiceCallbackValue", opts.VoiceCallbackValue)
		}
		if opts.VoiceStatusCallback != "" {
			form.Set("voiceStatusCallback", opts.VoiceStatusCallback)
		}
	}
	return c.doAction(ctx, "/number/update", form)
}

// doAction executes a POST action endpoint and maps error-code != "200" to
// *Error.
func (c *Client) doAction(ctx context.Context, path string, form url.Values) error {
	var out actionResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + path,
		FormBody: form,
		Auth:     vonage.AuthKeyParams,
		Out:      &out,
	})
	if err != nil {
		return err
	}
	if out.ErrorCode != "" && out.ErrorCode != "200" {
		return &Error{Code: out.ErrorCode, Label: out.ErrorCodeLabel}
	}
	return nil
}
