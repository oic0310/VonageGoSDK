package network

// OAuth scopes used by the Network APIs.
const (
	// ScopeCheckSIMSwap authorizes POST /camara/sim-swap/v040/check.
	ScopeCheckSIMSwap = "openid dpv:FraudPreventionAndDetection#check-sim-swap"
	// ScopeRetrieveSIMSwapDate authorizes POST /camara/sim-swap/v040/retrieve-date.
	ScopeRetrieveSIMSwapDate = "openid dpv:FraudPreventionAndDetection#retrieve-sim-swap-date"
	// ScopeNumberVerification authorizes POST /camara/number-verification/v031/verify.
	ScopeNumberVerification = "openid dpv:FraudPreventionAndDetection#number-verification-verify-read"
)

// CIBAAuthResponse is the response of POST /oauth2/bc-authorize.
type CIBAAuthResponse struct {
	AuthReqID string `json:"auth_req_id"`
	ExpiresIn int    `json:"expires_in"`
	Interval  int    `json:"interval"`
}

// TokenResponse is the response of POST /oauth2/token.
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// simSwapCheckRequest is the body of POST /camara/sim-swap/v040/check.
type simSwapCheckRequest struct {
	PhoneNumber string `json:"phoneNumber"`
	MaxAge      int    `json:"maxAge,omitempty"`
}

// simSwapCheckResponse is the response of POST /camara/sim-swap/v040/check.
type simSwapCheckResponse struct {
	Swapped bool `json:"swapped"`
}

// simSwapDateRequest is the body of POST /camara/sim-swap/v040/retrieve-date.
type simSwapDateRequest struct {
	PhoneNumber string `json:"phoneNumber"`
}

// simSwapDateResponse is the response of POST /camara/sim-swap/v040/retrieve-date.
type simSwapDateResponse struct {
	LatestSimChange string `json:"latestSimChange"`
}

// numberVerifyRequest is the body of POST /camara/number-verification/v031/verify.
type numberVerifyRequest struct {
	PhoneNumber string `json:"phoneNumber"`
}

// numberVerifyResponse is the response of POST /camara/number-verification/v031/verify.
type numberVerifyResponse struct {
	DevicePhoneNumberVerified bool `json:"devicePhoneNumberVerified"`
}
