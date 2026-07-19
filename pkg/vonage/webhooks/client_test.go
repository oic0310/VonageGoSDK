package webhooks

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "webhook-signature-secret"

func signHS256(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	return s
}

func payloadHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func TestVerifyJWTRoundTrip(t *testing.T) {
	now := time.Now().Unix()
	tokenString := signHS256(t, testSecret, jwt.MapClaims{
		"api_key":      "abcd1234",
		"iat":          now,
		"jti":          "jti-1",
		"payload_hash": "cafe",
	})

	claims, err := VerifyJWT(tokenString, testSecret)
	if err != nil {
		t.Fatalf("VerifyJWT: %v", err)
	}
	if claims.APIKey != "abcd1234" || claims.JTI != "jti-1" ||
		claims.PayloadHash != "cafe" || claims.IssuedAt != now {
		t.Errorf("unexpected claims: %+v", claims)
	}
}

func TestVerifyJWTWrongSecret(t *testing.T) {
	tokenString := signHS256(t, "other-secret", jwt.MapClaims{"api_key": "k"})
	if _, err := VerifyJWT(tokenString, testSecret); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("expected ErrInvalidToken, got %v", err)
	}
}

func TestVerifyJWTRejectsOtherAlgorithms(t *testing.T) {
	// HS512 signed with the correct secret must still be rejected.
	hs512 := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.MapClaims{"api_key": "k"})
	s512, err := hs512.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	if _, err := VerifyJWT(s512, testSecret); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("HS512: expected ErrInvalidToken, got %v", err)
	}

	// RS256 must be rejected too.
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	rs256 := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{"api_key": "k"})
	sRS, err := rs256.SignedString(key)
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	if _, err := VerifyJWT(sRS, testSecret); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("RS256: expected ErrInvalidToken, got %v", err)
	}

	// alg=none must be rejected.
	none := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"api_key": "k"})
	sNone, err := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	if _, err := VerifyJWT(sNone, testSecret); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("none: expected ErrInvalidToken, got %v", err)
	}
}

func TestVerifyPayloadHash(t *testing.T) {
	body := []byte(`{"message_uuid":"uuid-1"}`)
	claims := &WebhookClaims{PayloadHash: payloadHash(body)}
	if !VerifyPayloadHash(claims, body) {
		t.Error("valid payload hash rejected")
	}

	// Uppercase hex should also verify.
	claims.PayloadHash = strings.ToUpper(claims.PayloadHash)
	if !VerifyPayloadHash(claims, body) {
		t.Error("uppercase payload hash rejected")
	}

	if VerifyPayloadHash(claims, []byte("tampered")) {
		t.Error("mismatching body accepted")
	}
	if VerifyPayloadHash(&WebhookClaims{}, body) {
		t.Error("empty hash claim accepted")
	}
	if VerifyPayloadHash(nil, body) {
		t.Error("nil claims accepted")
	}
}

func TestVerifyRequest(t *testing.T) {
	body := `{"from":"819012345678","text":"hi"}`
	tokenString := signHS256(t, testSecret, jwt.MapClaims{
		"api_key":      "abcd1234",
		"iat":          time.Now().Unix(),
		"jti":          "jti-2",
		"payload_hash": payloadHash([]byte(body)),
	})

	r := httptest.NewRequest("POST", "/webhooks/inbound", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+tokenString)

	claims, gotBody, err := VerifyRequest(r, testSecret)
	if err != nil {
		t.Fatalf("VerifyRequest: %v", err)
	}
	if claims.APIKey != "abcd1234" {
		t.Errorf("unexpected api_key: %s", claims.APIKey)
	}
	if string(gotBody) != body {
		t.Errorf("unexpected body: %s", gotBody)
	}

	// The body must still be readable by downstream handlers.
	buf := make([]byte, len(body))
	if n, _ := r.Body.Read(buf); string(buf[:n]) != body {
		t.Errorf("request body not restored: %s", buf[:n])
	}
}

func TestVerifyRequestPayloadHashMismatch(t *testing.T) {
	tokenString := signHS256(t, testSecret, jwt.MapClaims{
		"api_key":      "abcd1234",
		"payload_hash": payloadHash([]byte("original body")),
	})

	r := httptest.NewRequest("POST", "/webhooks/inbound", strings.NewReader("tampered body"))
	r.Header.Set("Authorization", "Bearer "+tokenString)

	if _, _, err := VerifyRequest(r, testSecret); !errors.Is(err, ErrPayloadHashMismatch) {
		t.Errorf("expected ErrPayloadHashMismatch, got %v", err)
	}
}

func TestVerifyRequestMissingAuthHeader(t *testing.T) {
	r := httptest.NewRequest("POST", "/webhooks/inbound", strings.NewReader("{}"))
	if _, _, err := VerifyRequest(r, testSecret); !errors.Is(err, ErrMissingAuthHeader) {
		t.Errorf("expected ErrMissingAuthHeader, got %v", err)
	}
}

func TestVerifyRequestNoPayloadHashClaim(t *testing.T) {
	// Tokens without payload_hash (e.g. status callbacks) verify by JWT only.
	tokenString := signHS256(t, testSecret, jwt.MapClaims{"api_key": "abcd1234"})
	r := httptest.NewRequest("POST", "/webhooks/status", strings.NewReader("{}"))
	r.Header.Set("Authorization", "Bearer "+tokenString)

	claims, _, err := VerifyRequest(r, testSecret)
	if err != nil {
		t.Fatalf("VerifyRequest: %v", err)
	}
	if claims.PayloadHash != "" {
		t.Errorf("unexpected payload hash: %s", claims.PayloadHash)
	}
}
