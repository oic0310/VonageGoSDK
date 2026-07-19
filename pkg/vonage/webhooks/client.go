package webhooks

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// VerifyJWT validates a webhook JWT signed with the account signature secret.
// Only HS256 tokens are accepted; any other algorithm is rejected.
func VerifyJWT(tokenString, signatureSecret string) (*WebhookClaims, error) {
	token, err := jwt.Parse(tokenString,
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(signatureSecret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if !token.Valid {
		return nil, ErrInvalidToken
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	claims := &WebhookClaims{}
	if v, ok := mapClaims["api_key"].(string); ok {
		claims.APIKey = v
	}
	if v, ok := mapClaims["jti"].(string); ok {
		claims.JTI = v
	}
	if v, ok := mapClaims["payload_hash"].(string); ok {
		claims.PayloadHash = v
	}
	if v, ok := mapClaims["iat"].(float64); ok {
		claims.IssuedAt = int64(v)
	}
	return claims, nil
}

// VerifyPayloadHash reports whether body matches the payload_hash claim
// (SHA-256 hex of the raw request body). The comparison is case-insensitive
// and constant time. It returns false when the claim is absent.
func VerifyPayloadHash(claims *WebhookClaims, body []byte) bool {
	if claims == nil || claims.PayloadHash == "" {
		return false
	}
	sum := sha256.Sum256(body)
	expected := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare(
		[]byte(strings.ToLower(claims.PayloadHash)),
		[]byte(expected),
	) == 1
}

// VerifyRequest validates the Bearer JWT of an inbound webhook request and
// checks the request body against the payload_hash claim when present. It
// returns the verified claims and the raw body; the request body is replaced
// so downstream handlers can still read it.
func VerifyRequest(r *http.Request, signatureSecret string) (*WebhookClaims, []byte, error) {
	tokenString := bearerToken(r)
	if tokenString == "" {
		return nil, nil, ErrMissingAuthHeader
	}

	var body []byte
	if r.Body != nil {
		var err error
		body, err = io.ReadAll(r.Body)
		if err != nil {
			return nil, nil, fmt.Errorf("webhooks: failed to read request body: %w", err)
		}
		r.Body.Close()
		r.Body = io.NopCloser(bytes.NewReader(body))
	}

	claims, err := VerifyJWT(tokenString, signatureSecret)
	if err != nil {
		return nil, body, err
	}

	if claims.PayloadHash != "" && !VerifyPayloadHash(claims, body) {
		return claims, body, ErrPayloadHashMismatch
	}
	return claims, body, nil
}

// bearerToken extracts the Bearer token from the Authorization header.
func bearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	const prefix = "bearer "
	if len(auth) > len(prefix) && strings.EqualFold(auth[:len(prefix)], prefix) {
		return strings.TrimSpace(auth[len(prefix):])
	}
	return ""
}
