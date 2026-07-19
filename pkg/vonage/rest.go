package vonage

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// AuthMethod specifies how a request is authenticated.
type AuthMethod int

const (
	// AuthNone sends no authentication.
	AuthNone AuthMethod = iota
	// AuthJWT sends an application JWT as "Authorization: Bearer <token>".
	AuthJWT
	// AuthBasic sends API key/secret as HTTP Basic authentication.
	AuthBasic
	// AuthKeyParams sends api_key/api_secret as request parameters
	// (query string for GET, form/JSON fields must be added by the caller for POST).
	AuthKeyParams
)

// RequestSpec describes a single REST API request.
type RequestSpec struct {
	Method string     // HTTP method (GET, POST, ...)
	URL    string     // absolute URL
	Query  url.Values // optional query parameters
	// JSONBody, if non-nil, is marshalled as the JSON request body.
	JSONBody interface{}
	// FormBody, if non-nil, is sent as application/x-www-form-urlencoded.
	FormBody url.Values
	// Auth selects the authentication method.
	Auth AuthMethod
	// Out, if non-nil, receives the decoded JSON response body.
	Out interface{}
	// OKStatuses lists acceptable HTTP status codes. Defaults to 200/201/202/204.
	OKStatuses []int
}

// APIClient is a small shared REST helper used by all sub-packages.
type APIClient struct {
	HTTPClient  *http.Client
	Credentials *Credentials
	JWTGen      *JWTGenerator
}

// NewAPIClient builds an APIClient from credentials. JWTGen is set only when
// application credentials are available.
func NewAPIClient(creds *Credentials) *APIClient {
	c := &APIClient{
		HTTPClient:  &http.Client{Timeout: DefaultTimeout},
		Credentials: creds,
	}
	if creds != nil && creds.HasApplication() {
		c.JWTGen = NewJWTGenerator(creds.AppID, creds.PrivateKey)
	}
	return c
}

// Do executes the request described by spec.
func (c *APIClient) Do(ctx context.Context, spec *RequestSpec) error {
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{Timeout: DefaultTimeout}
	}

	reqURL := spec.URL
	query := spec.Query
	if spec.Auth == AuthKeyParams {
		if c.Credentials == nil || !c.Credentials.HasAPIKey() {
			return ErrNotConfigured
		}
		if query == nil {
			query = url.Values{}
		}
		if spec.FormBody != nil {
			spec.FormBody.Set("api_key", c.Credentials.APIKey)
			spec.FormBody.Set("api_secret", c.Credentials.APISecret)
		} else {
			query.Set("api_key", c.Credentials.APIKey)
			query.Set("api_secret", c.Credentials.APISecret)
		}
	}
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(reqURL, "?") {
			sep = "&"
		}
		reqURL += sep + query.Encode()
	}

	var body io.Reader
	contentType := ""
	switch {
	case spec.JSONBody != nil:
		b, err := json.Marshal(spec.JSONBody)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		body = bytes.NewReader(b)
		contentType = "application/json"
	case spec.FormBody != nil:
		body = strings.NewReader(spec.FormBody.Encode())
		contentType = "application/x-www-form-urlencoded"
	}

	req, err := http.NewRequestWithContext(ctx, spec.Method, reqURL, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "application/json")

	switch spec.Auth {
	case AuthJWT:
		if c.JWTGen == nil {
			return ErrPrivateKeyMissing
		}
		token, err := c.JWTGen.GenerateAPIJWT()
		if err != nil {
			return fmt.Errorf("failed to generate JWT: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	case AuthBasic:
		if c.Credentials == nil || !c.Credentials.HasAPIKey() {
			return ErrNotConfigured
		}
		auth := base64.StdEncoding.EncodeToString(
			[]byte(c.Credentials.APIKey + ":" + c.Credentials.APISecret))
		req.Header.Set("Authorization", "Basic "+auth)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	ok := false
	statuses := spec.OKStatuses
	if len(statuses) == 0 {
		statuses = []int{http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent}
	}
	for _, s := range statuses {
		if resp.StatusCode == s {
			ok = true
			break
		}
	}
	if !ok {
		return ParseAPIError(resp.StatusCode, respBody)
	}

	if spec.Out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, spec.Out); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}
	return nil
}

// BasicAuthHeader returns the value of an HTTP Basic Authorization header for
// the configured API key and secret.
func (c *Credentials) BasicAuthHeader() string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(c.APIKey+":"+c.APISecret))
}

// DefaultBackoff is a tiny helper used by callers that poll async APIs.
func DefaultBackoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		return 5 * time.Second
	}
	return d
}
