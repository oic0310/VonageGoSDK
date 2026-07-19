package sms

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// BaseURL is the legacy SMS API base URL.
const BaseURL = "https://rest.nexmo.com"

// Client sends messages through the legacy Vonage SMS API.
type Client struct {
	baseURL         string
	api             *vonage.APIClient
	signatureSecret string
	signatureMethod SignatureMethod
	now             func() time.Time
}

// ClientOption is a functional option for configuring the SMS client.
type ClientOption func(*Client)

// WithBaseURL overrides the base URL (useful for testing).
func WithBaseURL(u string) ClientOption {
	return func(c *Client) { c.baseURL = u }
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) { c.api.HTTPClient = httpClient }
}

// WithSignatureSecret enables signed requests: instead of api_secret the
// client sends "timestamp" and "sig" parameters computed with the given
// secret and signature method.
func WithSignatureSecret(secret string, method SignatureMethod) ClientOption {
	return func(c *Client) {
		c.signatureSecret = secret
		c.signatureMethod = method
	}
}

// NewClientFromCredentials creates a new legacy SMS API client. The
// credentials must contain an API key; the API secret may be omitted when the
// client is configured with WithSignatureSecret.
func NewClientFromCredentials(creds *vonage.Credentials, opts ...ClientOption) (*Client, error) {
	if creds == nil || creds.APIKey == "" {
		return nil, vonage.ErrNotConfigured
	}

	c := &Client{
		baseURL: BaseURL,
		api:     vonage.NewAPIClient(creds),
		now:     time.Now,
	}
	for _, opt := range opts {
		opt(c)
	}

	if c.signatureSecret == "" && !creds.HasAPIKey() {
		return nil, vonage.ErrNotConfigured
	}
	return c, nil
}

// SendSMS sends a text message and applies any options to the request.
func (c *Client) SendSMS(ctx context.Context, from, to, text string, opts ...SendOption) (*Response, error) {
	req := &SendRequest{From: from, To: to, Text: text}
	for _, opt := range opts {
		opt(req)
	}
	return c.Send(ctx, req)
}

// Send submits a fully specified SendRequest. It returns the API response
// alongside a *MessageError when any message part has a non-zero status, so
// callers can still inspect the raw response on partial failure.
func (c *Client) Send(ctx context.Context, req *SendRequest) (*Response, error) {
	if req == nil {
		return nil, errors.New("sms: nil request")
	}
	if req.From == "" || req.To == "" {
		return nil, errors.New("sms: from and to are required")
	}

	form := url.Values{}
	form.Set("from", req.From)
	form.Set("to", req.To)
	if req.Text != "" {
		form.Set("text", req.Text)
	}
	if req.Type != "" {
		form.Set("type", string(req.Type))
	}
	if req.StatusReportReq {
		form.Set("status-report-req", "1")
	}
	if req.ClientRef != "" {
		form.Set("client-ref", req.ClientRef)
	}
	if req.TTL > 0 {
		form.Set("ttl", strconv.Itoa(req.TTL))
	}
	if req.Callback != "" {
		form.Set("callback", req.Callback)
	}
	if req.MessageClass != nil {
		form.Set("message-class", strconv.Itoa(*req.MessageClass))
	}
	if req.UDH != "" {
		form.Set("udh", req.UDH)
	}
	if req.Body != "" {
		form.Set("body", req.Body)
	}

	auth := vonage.AuthKeyParams
	if c.signatureSecret != "" {
		// Signed request: api_key + timestamp + sig instead of api_secret.
		auth = vonage.AuthNone
		form.Set("api_key", c.api.Credentials.APIKey)
		form.Set("timestamp", strconv.FormatInt(c.now().UTC().Unix(), 10))
		form.Set("sig", GenerateSignature(form, c.signatureSecret, c.signatureMethod))
	}

	var resp Response
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/sms/json",
		FormBody: form,
		Auth:     auth,
		Out:      &resp,
	})
	if err != nil {
		return nil, err
	}

	for i := range resp.Messages {
		if m := &resp.Messages[i]; !m.IsSuccess() {
			return &resp, &MessageError{
				Index:     i,
				To:        m.To,
				Status:    m.Status,
				ErrorText: m.ErrorText,
			}
		}
	}
	return &resp, nil
}
