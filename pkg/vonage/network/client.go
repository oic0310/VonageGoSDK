package network

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

const (
	// BaseURL is the Vonage Network APIs base URL.
	BaseURL = "https://api-eu.vonage.com"
	// OIDCAuthURL is the authorization endpoint used to build Number
	// Verification authorization URLs (URL building only; never called).
	OIDCAuthURL = "https://oidc.idp.vonage.com/oauth2/auth"

	grantTypeCIBA = "urn:openid:params:grant-type:ciba"
)

// ClientOption is a functional option shared by every client in this package.
type ClientOption func(*clientConfig)

type clientConfig struct {
	baseURL    string
	authURL    string
	httpClient *http.Client
}

// WithBaseURL overrides the API base URL (useful for testing).
func WithBaseURL(u string) ClientOption {
	return func(c *clientConfig) { c.baseURL = u }
}

// WithAuthURL overrides the OIDC authorization endpoint used by
// NumberVerificationClient.AuthURL (URL building only).
func WithAuthURL(u string) ClientOption {
	return func(c *clientConfig) { c.authURL = u }
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *clientConfig) { c.httpClient = httpClient }
}

func newConfig(opts ...ClientOption) *clientConfig {
	cfg := &clientConfig{baseURL: BaseURL, authURL: OIDCAuthURL}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// ========================================
// OAuthClient
// ========================================

// OAuthClient obtains OAuth2 access tokens for the Network APIs using an
// application JWT as client authentication.
type OAuthClient struct {
	baseURL string
	appID   string
	api     *vonage.APIClient
}

// NewOAuthClientFromCredentials creates an OAuthClient. Application
// credentials (app ID + private key) are required.
func NewOAuthClientFromCredentials(creds *vonage.Credentials, opts ...ClientOption) (*OAuthClient, error) {
	if creds == nil || !creds.HasApplication() {
		return nil, vonage.ErrNotConfigured
	}
	cfg := newConfig(opts...)
	api := vonage.NewAPIClient(creds)
	if cfg.httpClient != nil {
		api.HTTPClient = cfg.httpClient
	}
	return &OAuthClient{baseURL: cfg.baseURL, appID: creds.AppID, api: api}, nil
}

// AppID returns the configured application ID.
func (c *OAuthClient) AppID() string { return c.appID }

// Authorize starts a CIBA backend authorization for the given login hint
// (e.g. "tel:+819012345678") and scope.
func (c *OAuthClient) Authorize(ctx context.Context, loginHint, scope string) (*CIBAAuthResponse, error) {
	form := url.Values{}
	form.Set("login_hint", loginHint)
	form.Set("scope", scope)

	var out CIBAAuthResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/oauth2/bc-authorize",
		FormBody: form,
		Auth:     vonage.AuthJWT,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	if out.AuthReqID == "" {
		return nil, errors.New("network: bc-authorize returned no auth_req_id")
	}
	return &out, nil
}

// ExchangeCIBA exchanges a CIBA auth_req_id for an access token.
func (c *OAuthClient) ExchangeCIBA(ctx context.Context, authReqID string) (*TokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", grantTypeCIBA)
	form.Set("auth_req_id", authReqID)
	return c.token(ctx, form)
}

// ExchangeAuthorizationCode exchanges a three-legged authorization code for an
// access token.
func (c *OAuthClient) ExchangeAuthorizationCode(ctx context.Context, code, redirectURI string) (*TokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	return c.token(ctx, form)
}

// RequestCIBAToken runs the full CIBA flow (bc-authorize + token) for a phone
// number and scope, returning the access token.
func (c *OAuthClient) RequestCIBAToken(ctx context.Context, number, scope string) (*TokenResponse, error) {
	auth, err := c.Authorize(ctx, loginHint(number), scope)
	if err != nil {
		return nil, err
	}
	return c.ExchangeCIBA(ctx, auth.AuthReqID)
}

func (c *OAuthClient) token(ctx context.Context, form url.Values) (*TokenResponse, error) {
	var out TokenResponse
	err := c.api.Do(ctx, &vonage.RequestSpec{
		Method:   http.MethodPost,
		URL:      c.baseURL + "/oauth2/token",
		FormBody: form,
		Auth:     vonage.AuthJWT,
		Out:      &out,
	})
	if err != nil {
		return nil, err
	}
	if out.AccessToken == "" {
		return nil, errors.New("network: token endpoint returned no access_token")
	}
	return &out, nil
}

// doBearerJSON posts a JSON body authorized with a raw OAuth access token and
// decodes the JSON response. Errors are returned as *vonage.Error.
func (c *OAuthClient) doBearerJSON(ctx context.Context, u, accessToken string, in, out interface{}) error {
	body, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("network: failed to marshal request body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("network: failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	httpClient := c.api.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: vonage.DefaultTimeout}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("network: API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return vonage.ParseAPIError(resp.StatusCode, respBody)
	}
	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("network: failed to decode response: %w", err)
		}
	}
	return nil
}

// loginHint formats a phone number as a CIBA login hint ("tel:+<number>").
func loginHint(number string) string {
	n := strings.TrimSpace(number)
	if strings.HasPrefix(n, "tel:") {
		return n
	}
	if !strings.HasPrefix(n, "+") {
		n = "+" + n
	}
	return "tel:" + n
}

// ========================================
// SIMSwapClient
// ========================================

// SIMSwapClient implements the CAMARA SIM Swap API. Each call runs the full
// CIBA flow (bc-authorize + token) internally before invoking the API.
type SIMSwapClient struct {
	oauth *OAuthClient
}

// NewSIMSwapClientFromCredentials creates a SIMSwapClient. Application
// credentials (app ID + private key) are required.
func NewSIMSwapClientFromCredentials(creds *vonage.Credentials, opts ...ClientOption) (*SIMSwapClient, error) {
	oauth, err := NewOAuthClientFromCredentials(creds, opts...)
	if err != nil {
		return nil, err
	}
	return &SIMSwapClient{oauth: oauth}, nil
}

// Check reports whether the SIM for the given phone number was swapped within
// the last maxAge hours (0 uses the API default of 240 hours).
func (c *SIMSwapClient) Check(ctx context.Context, number string, maxAge int) (bool, error) {
	token, err := c.oauth.RequestCIBAToken(ctx, number, ScopeCheckSIMSwap)
	if err != nil {
		return false, err
	}
	var out simSwapCheckResponse
	err = c.oauth.doBearerJSON(ctx,
		c.oauth.baseURL+"/camara/sim-swap/v040/check",
		token.AccessToken,
		&simSwapCheckRequest{PhoneNumber: phoneNumber(number), MaxAge: maxAge},
		&out,
	)
	if err != nil {
		return false, err
	}
	return out.Swapped, nil
}

// RetrieveDate returns the timestamp of the latest SIM swap for the given
// phone number.
func (c *SIMSwapClient) RetrieveDate(ctx context.Context, number string) (time.Time, error) {
	token, err := c.oauth.RequestCIBAToken(ctx, number, ScopeRetrieveSIMSwapDate)
	if err != nil {
		return time.Time{}, err
	}
	var out simSwapDateResponse
	err = c.oauth.doBearerJSON(ctx,
		c.oauth.baseURL+"/camara/sim-swap/v040/retrieve-date",
		token.AccessToken,
		&simSwapDateRequest{PhoneNumber: phoneNumber(number)},
		&out,
	)
	if err != nil {
		return time.Time{}, err
	}
	if out.LatestSimChange == "" {
		return time.Time{}, errors.New("network: retrieve-date returned no latestSimChange")
	}
	ts, err := time.Parse(time.RFC3339, out.LatestSimChange)
	if err != nil {
		return time.Time{}, fmt.Errorf("network: failed to parse latestSimChange: %w", err)
	}
	return ts, nil
}

// phoneNumber normalizes a number to E.164 with a leading "+".
func phoneNumber(number string) string {
	n := strings.TrimSpace(strings.TrimPrefix(number, "tel:"))
	if n != "" && !strings.HasPrefix(n, "+") {
		n = "+" + n
	}
	return n
}

// ========================================
// NumberVerificationClient
// ========================================

// NumberVerificationClient implements the CAMARA Number Verification API
// (three-legged authorization code flow).
type NumberVerificationClient struct {
	oauth   *OAuthClient
	authURL string
}

// NewNumberVerificationClientFromCredentials creates a
// NumberVerificationClient. Application credentials are required.
func NewNumberVerificationClientFromCredentials(creds *vonage.Credentials, opts ...ClientOption) (*NumberVerificationClient, error) {
	oauth, err := NewOAuthClientFromCredentials(creds, opts...)
	if err != nil {
		return nil, err
	}
	cfg := newConfig(opts...)
	return &NumberVerificationClient{oauth: oauth, authURL: cfg.authURL}, nil
}

// AuthURL builds the authorization URL the end-user device must visit to
// start the three-legged Number Verification flow.
func (c *NumberVerificationClient) AuthURL(redirectURI, state string) string {
	q := url.Values{}
	q.Set("client_id", c.oauth.appID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", ScopeNumberVerification)
	if state != "" {
		q.Set("state", state)
	}
	sep := "?"
	if strings.Contains(c.authURL, "?") {
		sep = "&"
	}
	return c.authURL + sep + q.Encode()
}

// ExchangeCode exchanges the authorization code received on the redirect URI
// for an access token.
func (c *NumberVerificationClient) ExchangeCode(ctx context.Context, code, redirectURI string) (string, error) {
	token, err := c.oauth.ExchangeAuthorizationCode(ctx, code, redirectURI)
	if err != nil {
		return "", err
	}
	return token.AccessToken, nil
}

// Verify checks whether the given phone number matches the device that
// completed the authorization flow for accessToken.
func (c *NumberVerificationClient) Verify(ctx context.Context, accessToken, number string) (bool, error) {
	var out numberVerifyResponse
	err := c.oauth.doBearerJSON(ctx,
		c.oauth.baseURL+"/camara/number-verification/v031/verify",
		accessToken,
		&numberVerifyRequest{PhoneNumber: phoneNumber(number)},
		&out,
	)
	if err != nil {
		return false, err
	}
	return out.DevicePhoneNumberVerified, nil
}
