// Package webhooks verifies inbound Vonage webhook requests.
//
// Vonage signs Messages and Voice webhooks with a JWT (HS256, signed with the
// account signature secret) carried in the Authorization header. The token
// claims include a payload_hash: the SHA-256 hex digest of the raw request
// body.
//
//	claims, body, err := webhooks.VerifyRequest(r, signatureSecret)
//	if err != nil {
//		// reject the request
//	}
//
// VerifyJWT validates a bare token string, and VerifyPayloadHash checks a
// request body against already-verified claims.
package webhooks
