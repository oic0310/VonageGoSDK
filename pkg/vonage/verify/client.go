package verify

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// BaseURL is the default base URL for both Verify v1 and v2.
const BaseURL = "https://api.nexmo.com"

// v1ErrorTypePrefix marks *vonage.Error values synthesised from a Verify v1
// non-zero status response.
const v1ErrorTypePrefix = "verify:v1:status:"

// ErrBrandRequired is returned when neither StartOptions.Brand nor the
// client-level WithBrand default is set.
var ErrBrandRequired = errors.New("verify: brand is required (set StartOptions.Brand or verify.WithBrand)")

// Client is a Vonage Verify API client supporting both v1 (legacy) and v2.
type Client struct {
	api        *vonage.APIClient
	baseURL    string
	brand      string
	locale     string
	codeLength int
	// authV2 is the auth method used for v2 and template calls: AuthJWT
	// when application credentials are available, AuthBasic otherwise.
	authV2 vonage.AuthMethod

	mu       sync.Mutex
	versions map[string]int // request ID -> Verify API version (1 or 2)
}

// ClientOption is a functional option for configuring the verify client.
type ClientOption func(*Client)

// WithBaseURL overrides the base URL for both v1 and v2 calls (useful for
// testing).
func WithBaseURL(u string) ClientOption {
	return func(c *Client) {
		c.baseURL = strings.TrimSuffix(u, "/")
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.api.HTTPClient = httpClient
	}
}

// WithBrand sets the default brand shown in verification messages.
func WithBrand(brand string) ClientOption {
	return func(c *Client) {
		c.brand = brand
	}
}

// WithLocale sets the default message locale (e.g. "ja-jp").
func WithLocale(locale string) ClientOption {
	return func(c *Client) {
		c.locale = locale
	}
}

// WithCodeLength sets the default verification code length (4-10).
func WithCodeLength(n int) ClientOption {
	return func(c *Client) {
		c.codeLength = n
	}
}

// NewClientFromCredentials creates a new verify client. API key credentials
// enable Verify v1; application (JWT) or API key credentials enable Verify v2.
func NewClientFromCredentials(creds *vonage.Credentials, opts ...ClientOption) (*Client, error) {
	if creds == nil || (!creds.HasAPIKey() && !creds.HasApplication()) {
		return nil, vonage.ErrNotConfigured
	}

	c := &Client{
		api:      vonage.NewAPIClient(creds),
		baseURL:  BaseURL,
		authV2:   vonage.AuthBasic,
		versions: make(map[string]int),
	}
	if creds.HasApplication() {
		c.authV2 = vonage.AuthJWT
	}

	for _, opt := range opts {
		opt(c)
	}

	return c, nil
}

// ========================================
// Unified high-level API
// ========================================

// StartVerification starts a verification for the given number. Verify v2 is
// used when opts.V2Channels is non-empty; Verify v1 otherwise.
func (c *Client) StartVerification(ctx context.Context, number string, opts *StartOptions) (*StartResult, error) {
	if opts != nil && len(opts.V2Channels) > 0 {
		return c.StartV2(ctx, number, opts)
	}
	return c.StartV1(ctx, number, opts)
}

// CheckVerification checks a verification code against the API version the
// request was started with. For request IDs unknown to this client instance
// it tries v2 first and falls back to v1 on a 404. A wrong (but well-formed)
// code yields Verified=false with a nil error.
func (c *Client) CheckVerification(ctx context.Context, requestID, code string) (*CheckResult, error) {
	switch c.versionOf(requestID) {
	case 1:
		return c.checkV1Lenient(ctx, requestID, code)
	case 2:
		return c.checkV2Lenient(ctx, requestID, code)
	}

	result, err := c.checkV2Lenient(ctx, requestID, code)
	if err == nil {
		return result, nil
	}
	var apiErr *vonage.Error
	if errors.As(err, &apiErr) && apiErr.IsNotFound() {
		return c.checkV1Lenient(ctx, requestID, code)
	}
	return nil, err
}

// CancelVerification cancels an in-progress verification, routing to the API
// version the request was started with (v2 first, then v1, when unknown).
func (c *Client) CancelVerification(ctx context.Context, requestID string) error {
	switch c.versionOf(requestID) {
	case 1:
		return c.CancelV1(ctx, requestID)
	case 2:
		return c.CancelV2(ctx, requestID)
	}

	err := c.CancelV2(ctx, requestID)
	if err != nil {
		var apiErr *vonage.Error
		if errors.As(err, &apiErr) && apiErr.IsNotFound() {
			return c.CancelV1(ctx, requestID)
		}
	}
	return err
}

// ========================================
// Verify v2
// ========================================

// StartV2 starts a verification using Verify v2 (POST /v2/verify).
func (c *Client) StartV2(ctx context.Context, number string, opts *StartOptions) (*StartResult, error) {
	if opts == nil {
		opts = &StartOptions{}
	}

	brand := opts.Brand
	if brand == "" {
		brand = c.brand
	}
	if brand == "" {
		return nil, ErrBrandRequired
	}

	channels := opts.V2Channels
	if len(channels) == 0 {
		channels = []V2Channel{V2ChannelSMS}
	}
	workflow := make([]V2WorkflowStep, 0, len(channels))
	for _, ch := range channels {
		step := V2WorkflowStep{Channel: ch, To: number}
		if opts.From != "" && (ch == V2ChannelSMS || ch == V2ChannelWhatsApp || ch == V2ChannelEmail) {
			step.From = opts.From
		}
		workflow = append(workflow, step)
	}

	locale := opts.Locale
	if locale == "" {
		locale = c.locale
	}
	codeLength := opts.CodeLength
	if codeLength == 0 {
		codeLength = c.codeLength
	}

	req := &StartV2Request{
		Brand:          brand,
		Workflow:       workflow,
		Locale:         locale,
		ChannelTimeout: opts.ChannelTimeout,
		ClientRef:      opts.ClientRef,
		CodeLength:     codeLength,
	}

	var resp StartV2Response
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:     http.MethodPost,
		URL:        c.baseURL + "/v2/verify",
		JSONBody:   req,
		Auth:       c.authV2,
		Out:        &resp,
		OKStatuses: []int{http.StatusOK, http.StatusAccepted},
	})
	if err != nil {
		return nil, err
	}

	c.recordVersion(resp.RequestID, 2)
	return &StartResult{
		RequestID: resp.RequestID,
		Status:    "pending",
		Channel:   string(channels[0]),
		CheckURL:  resp.CheckURL,
		Version:   2,
	}, nil
}

// CheckV2 checks a verification code using Verify v2
// (POST /v2/verify/{request_id}). An invalid code is returned as a 400
// *vonage.Error by the API.
func (c *Client) CheckV2(ctx context.Context, requestID, code string) (*CheckResult, error) {
	var resp CheckV2Response
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:     http.MethodPost,
		URL:        c.baseURL + "/v2/verify/" + url.PathEscape(requestID),
		JSONBody:   map[string]string{"code": code},
		Auth:       c.authV2,
		Out:        &resp,
		OKStatuses: []int{http.StatusOK},
	})
	if err != nil {
		return nil, err
	}
	return &CheckResult{
		Verified: resp.Status == "completed",
		Status:   resp.Status,
		Version:  2,
	}, nil
}

// CancelV2 cancels an in-progress v2 verification
// (DELETE /v2/verify/{request_id}).
func (c *Client) CancelV2(ctx context.Context, requestID string) error {
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method:     http.MethodDelete,
		URL:        c.baseURL + "/v2/verify/" + url.PathEscape(requestID),
		Auth:       c.authV2,
		OKStatuses: []int{http.StatusNoContent},
	})
}

// NextWorkflow advances a v2 verification to its next workflow step
// (POST /v2/verify/{request_id}/next_workflow).
func (c *Client) NextWorkflow(ctx context.Context, requestID string) error {
	return c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodPost,
		URL:    c.baseURL + "/v2/verify/" + url.PathEscape(requestID) + "/next_workflow",
		Auth:   c.authV2,
	})
}

// checkV2Lenient wraps CheckV2, converting the API's 400 "invalid code"
// error into a non-error Verified=false result.
func (c *Client) checkV2Lenient(ctx context.Context, requestID, code string) (*CheckResult, error) {
	result, err := c.CheckV2(ctx, requestID, code)
	if err != nil {
		var apiErr *vonage.Error
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusBadRequest {
			return &CheckResult{Verified: false, Status: "failed", Version: 2}, nil
		}
		return nil, err
	}
	return result, nil
}

// ========================================
// Verify v1 (legacy)
// ========================================

// StartV1 starts a verification using the legacy Verify v1 API
// (POST /verify/json).
func (c *Client) StartV1(ctx context.Context, number string, opts *StartOptions) (*StartResult, error) {
	if opts == nil {
		opts = &StartOptions{}
	}

	brand := opts.Brand
	if brand == "" {
		brand = c.brand
	}
	if brand == "" {
		return nil, ErrBrandRequired
	}

	form := url.Values{}
	form.Set("number", number)
	form.Set("brand", brand)
	if codeLength := firstNonZero(opts.CodeLength, c.codeLength); codeLength > 0 {
		form.Set("code_length", strconv.Itoa(codeLength))
	}
	if locale := firstNonEmpty(opts.Locale, c.locale); locale != "" {
		form.Set("lg", locale)
	}
	if opts.PINExpiry > 0 {
		form.Set("pin_expiry", strconv.Itoa(opts.PINExpiry))
	}
	if opts.ChannelTimeout > 0 {
		form.Set("next_event_wait", strconv.Itoa(opts.ChannelTimeout))
	}
	if opts.WorkflowID > 0 {
		form.Set("workflow_id", strconv.Itoa(int(opts.WorkflowID)))
	}

	var resp StartV1Response
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/verify/json",
		FormBody: form,
		Auth:     vonage.AuthKeyParams,
		Out:      &resp,
	})
	if err != nil {
		return nil, err
	}
	if resp.Status != V1StatusSuccess {
		return nil, newV1Error(resp.Status, resp.ErrorText)
	}

	c.recordVersion(resp.RequestID, 1)
	return &StartResult{
		RequestID: resp.RequestID,
		Status:    resp.Status,
		Version:   1,
	}, nil
}

// CheckV1 checks a verification code using the legacy Verify v1 API
// (POST /verify/check/json). A non-"0" status is returned as a
// *vonage.Error.
func (c *Client) CheckV1(ctx context.Context, requestID, code string) (*CheckResult, error) {
	form := url.Values{}
	form.Set("request_id", requestID)
	form.Set("code", code)

	var resp CheckV1Response
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/verify/check/json",
		FormBody: form,
		Auth:     vonage.AuthKeyParams,
		Out:      &resp,
	})
	if err != nil {
		return nil, err
	}
	if resp.Status != V1StatusSuccess {
		return nil, newV1Error(resp.Status, resp.ErrorText)
	}

	return &CheckResult{
		Verified:                   true,
		Status:                     resp.Status,
		Version:                    1,
		Price:                      resp.Price,
		Currency:                   resp.Currency,
		EstimatedPriceMessagesSent: resp.EstimatedPriceMessagesSent,
	}, nil
}

// ControlV1 sends a control command ("cancel" or "trigger_next_event") for a
// v1 verification (POST /verify/control/json).
func (c *Client) ControlV1(ctx context.Context, requestID, cmd string) (*ControlV1Response, error) {
	form := url.Values{}
	form.Set("request_id", requestID)
	form.Set("cmd", cmd)

	var resp ControlV1Response
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/verify/control/json",
		FormBody: form,
		Auth:     vonage.AuthKeyParams,
		Out:      &resp,
	})
	if err != nil {
		return nil, err
	}
	if resp.Status != V1StatusSuccess {
		return nil, newV1Error(resp.Status, resp.ErrorText)
	}
	return &resp, nil
}

// CancelV1 cancels an in-progress v1 verification.
func (c *Client) CancelV1(ctx context.Context, requestID string) error {
	_, err := c.ControlV1(ctx, requestID, CommandCancel)
	return err
}

// TriggerNextEventV1 advances a v1 verification to its next workflow event.
func (c *Client) TriggerNextEventV1(ctx context.Context, requestID string) error {
	_, err := c.ControlV1(ctx, requestID, CommandTriggerNextEvent)
	return err
}

// SearchV1 looks up the state of a v1 verification
// (GET /verify/search/json).
func (c *Client) SearchV1(ctx context.Context, requestID string) (*SearchV1Response, error) {
	query := url.Values{}
	query.Set("request_id", requestID)

	var resp SearchV1Response
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method: http.MethodGet,
		URL:    c.baseURL + "/verify/search/json",
		Query:  query,
		Auth:   vonage.AuthKeyParams,
		Out:    &resp,
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// checkV1Lenient wraps CheckV1, converting the "wrong code" status (16) into
// a non-error Verified=false result.
func (c *Client) checkV1Lenient(ctx context.Context, requestID, code string) (*CheckResult, error) {
	result, err := c.CheckV1(ctx, requestID, code)
	if err != nil {
		if status, ok := v1ErrorStatus(err); ok && status == V1StatusWrongCode {
			return &CheckResult{Verified: false, Status: status, Version: 1}, nil
		}
		return nil, err
	}
	return result, nil
}

// ========================================
// Helpers
// ========================================

// newV1Error maps a Verify v1 non-zero status response to a *vonage.Error.
// The v1 API reports failures with HTTP 200, so the original status code is
// preserved and the v1 status is carried in the Type field.
func newV1Error(status, errorText string) *vonage.Error {
	return &vonage.Error{
		StatusCode: http.StatusOK,
		Type:       v1ErrorTypePrefix + status,
		Title:      "Verify v1 error (status " + status + ")",
		Detail:     errorText,
	}
}

// v1ErrorStatus extracts the Verify v1 status code from an error produced by
// newV1Error.
func v1ErrorStatus(err error) (string, bool) {
	var apiErr *vonage.Error
	if errors.As(err, &apiErr) && strings.HasPrefix(apiErr.Type, v1ErrorTypePrefix) {
		return strings.TrimPrefix(apiErr.Type, v1ErrorTypePrefix), true
	}
	return "", false
}

func (c *Client) recordVersion(requestID string, version int) {
	if requestID == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.versions[requestID] = version
}

// versionOf returns the recorded Verify API version for a request ID, or 0
// when unknown.
func (c *Client) versionOf(requestID string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.versions[requestID]
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func firstNonZero(values ...int) int {
	for _, v := range values {
		if v != 0 {
			return v
		}
	}
	return 0
}
