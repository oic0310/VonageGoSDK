package webhooks

import "errors"

// WebhookClaims are the JWT claims Vonage attaches to signed webhooks.
type WebhookClaims struct {
	// APIKey is the account API key the webhook belongs to.
	APIKey string `json:"api_key"`
	// IssuedAt is the "iat" claim as a Unix timestamp.
	IssuedAt int64 `json:"iat"`
	// JTI is the unique token identifier.
	JTI string `json:"jti"`
	// PayloadHash is the SHA-256 hex digest of the raw request body.
	PayloadHash string `json:"payload_hash"`
}

// Verification errors.
var (
	// ErrMissingAuthHeader is returned when the request carries no Bearer token.
	ErrMissingAuthHeader = errors.New("webhooks: missing Authorization bearer token")
	// ErrInvalidToken is returned when the JWT fails validation.
	ErrInvalidToken = errors.New("webhooks: invalid token")
	// ErrPayloadHashMismatch is returned when the request body does not match
	// the payload_hash claim.
	ErrPayloadHashMismatch = errors.New("webhooks: payload hash mismatch")
)
