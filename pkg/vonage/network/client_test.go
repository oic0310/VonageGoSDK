package network

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

const (
	testAppID       = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	testAuthReqID   = "auth-req-123"
	testAccessToken = "camara-access-token"
)

func testCredentials(t *testing.T) *vonage.Credentials {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	creds, err := vonage.NewCredentials(
		vonage.WithApplication(testAppID, ""),
		vonage.WithPrivateKey(key),
	)
	if err != nil {
		t.Fatalf("NewCredentials: %v", err)
	}
	return creds
}

// requireAppJWT asserts the request carries a Bearer application JWT for
// testAppID (signature is not verified; the claim shape is).
func requireAppJWT(t *testing.T, r *http.Request) {
	t.Helper()
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		t.Fatalf("missing Bearer app JWT: %q", auth)
	}
	token, _, err := jwt.NewParser().ParseUnverified(
		strings.TrimPrefix(auth, "Bearer "), jwt.MapClaims{})
	if err != nil {
		t.Fatalf("ParseUnverified: %v", err)
	}
	claims := token.Claims.(jwt.MapClaims)
	if claims["application_id"] != testAppID {
		t.Errorf("application_id = %v, want %s", claims["application_id"], testAppID)
	}
}

// newCAMARAServer builds a fake server implementing bc-authorize, token and
// the CAMARA endpoints. wantScope is checked on bc-authorize.
func newCAMARAServer(t *testing.T, wantScope string, camara http.HandlerFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/oauth2/bc-authorize", func(w http.ResponseWriter, r *http.Request) {
		requireAppJWT(t, r)
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if got := r.PostForm.Get("login_hint"); got != "tel:+819012345678" {
			t.Errorf("login_hint = %q", got)
		}
		if got := r.PostForm.Get("scope"); got != wantScope {
			t.Errorf("scope = %q, want %q", got, wantScope)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"auth_req_id": testAuthReqID, "expires_in": 120, "interval": 2,
		})
	})

	mux.HandleFunc("/oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		requireAppJWT(t, r)
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		switch r.PostForm.Get("grant_type") {
		case "urn:openid:params:grant-type:ciba":
			if got := r.PostForm.Get("auth_req_id"); got != testAuthReqID {
				t.Errorf("auth_req_id = %q", got)
			}
		case "authorization_code":
			if got := r.PostForm.Get("code"); got != "code-abc" {
				t.Errorf("code = %q", got)
			}
			if got := r.PostForm.Get("redirect_uri"); got != "https://example.com/cb" {
				t.Errorf("redirect_uri = %q", got)
			}
		default:
			t.Errorf("unexpected grant_type: %q", r.PostForm.Get("grant_type"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": testAccessToken, "token_type": "Bearer", "expires_in": 3600,
		})
	})

	mux.HandleFunc("/camara/", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testAccessToken {
			t.Errorf("CAMARA Authorization = %q", got)
		}
		camara(w, r)
	})

	return httptest.NewServer(mux)
}

func TestSIMSwapCheckFullCIBAFlow(t *testing.T) {
	server := newCAMARAServer(t, ScopeCheckSIMSwap, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/camara/sim-swap/v040/check" {
			t.Errorf("unexpected CAMARA path: %s", r.URL.Path)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["phoneNumber"] != "+819012345678" {
			t.Errorf("phoneNumber = %v", body["phoneNumber"])
		}
		if body["maxAge"] != float64(240) {
			t.Errorf("maxAge = %v", body["maxAge"])
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"swapped": true})
	})
	defer server.Close()

	client, err := NewSIMSwapClientFromCredentials(testCredentials(t), WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("NewSIMSwapClientFromCredentials: %v", err)
	}

	swapped, err := client.Check(context.Background(), "+819012345678", 240)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !swapped {
		t.Error("expected swapped = true")
	}
}

func TestSIMSwapRetrieveDate(t *testing.T) {
	want := time.Date(2026, 6, 30, 12, 34, 56, 0, time.UTC)
	server := newCAMARAServer(t, ScopeRetrieveSIMSwapDate, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/camara/sim-swap/v040/retrieve-date" {
			t.Errorf("unexpected CAMARA path: %s", r.URL.Path)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["phoneNumber"] != "+819012345678" {
			t.Errorf("phoneNumber = %v", body["phoneNumber"])
		}
		if _, ok := body["maxAge"]; ok {
			t.Error("maxAge must not be sent for retrieve-date")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"latestSimChange": want.Format(time.RFC3339),
		})
	})
	defer server.Close()

	client, err := NewSIMSwapClientFromCredentials(testCredentials(t), WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("NewSIMSwapClientFromCredentials: %v", err)
	}

	// Number without "+" must be normalized.
	got, err := client.RetrieveDate(context.Background(), "819012345678")
	if err != nil {
		t.Fatalf("RetrieveDate: %v", err)
	}
	if !got.Equal(want) {
		t.Errorf("RetrieveDate = %v, want %v", got, want)
	}
}

func TestSIMSwapCheckAPIError(t *testing.T) {
	server := newCAMARAServer(t, ScopeCheckSIMSwap, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"title": "Not Found", "detail": "phone number not found",
		})
	})
	defer server.Close()

	client, err := NewSIMSwapClientFromCredentials(testCredentials(t), WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("NewSIMSwapClientFromCredentials: %v", err)
	}

	_, err = client.Check(context.Background(), "+819012345678", 0)
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*vonage.Error)
	if !ok {
		t.Fatalf("expected *vonage.Error, got %T: %v", err, err)
	}
	if !apiErr.IsNotFound() {
		t.Errorf("expected 404, got %d", apiErr.StatusCode)
	}
}

func TestNumberVerificationAuthURL(t *testing.T) {
	client, err := NewNumberVerificationClientFromCredentials(testCredentials(t),
		WithAuthURL("https://oidc.example.test/oauth2/auth"))
	if err != nil {
		t.Fatalf("NewNumberVerificationClientFromCredentials: %v", err)
	}

	raw := client.AuthURL("https://example.com/cb", "state-1")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("Parse(%q): %v", raw, err)
	}
	if u.Host != "oidc.example.test" || u.Path != "/oauth2/auth" {
		t.Errorf("unexpected endpoint: %s", raw)
	}
	q := u.Query()
	if q.Get("client_id") != testAppID {
		t.Errorf("client_id = %q", q.Get("client_id"))
	}
	if q.Get("redirect_uri") != "https://example.com/cb" {
		t.Errorf("redirect_uri = %q", q.Get("redirect_uri"))
	}
	if q.Get("response_type") != "code" {
		t.Errorf("response_type = %q", q.Get("response_type"))
	}
	if q.Get("scope") != ScopeNumberVerification {
		t.Errorf("scope = %q", q.Get("scope"))
	}
	if q.Get("state") != "state-1" {
		t.Errorf("state = %q", q.Get("state"))
	}
}

func TestNumberVerificationExchangeCodeAndVerify(t *testing.T) {
	server := newCAMARAServer(t, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/camara/number-verification/v031/verify" {
			t.Errorf("unexpected CAMARA path: %s", r.URL.Path)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["phoneNumber"] != "+819012345678" {
			t.Errorf("phoneNumber = %v", body["phoneNumber"])
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"devicePhoneNumberVerified": true})
	})
	defer server.Close()

	client, err := NewNumberVerificationClientFromCredentials(testCredentials(t), WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("NewNumberVerificationClientFromCredentials: %v", err)
	}

	accessToken, err := client.ExchangeCode(context.Background(), "code-abc", "https://example.com/cb")
	if err != nil {
		t.Fatalf("ExchangeCode: %v", err)
	}
	if accessToken != testAccessToken {
		t.Errorf("access token = %q, want %q", accessToken, testAccessToken)
	}

	verified, err := client.Verify(context.Background(), accessToken, "+819012345678")
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !verified {
		t.Error("expected devicePhoneNumberVerified = true")
	}
}

func TestOAuthClientRequiresApplicationCredentials(t *testing.T) {
	if _, err := NewOAuthClientFromCredentials(nil); err == nil {
		t.Error("expected error for nil credentials")
	}
	creds, _ := vonage.NewCredentials(vonage.WithAPIKey("k", "s"))
	if _, err := NewOAuthClientFromCredentials(creds); err == nil {
		t.Error("expected error for key-only credentials")
	}
	if _, err := NewSIMSwapClientFromCredentials(creds); err == nil {
		t.Error("expected error for key-only credentials (sim swap)")
	}
	if _, err := NewNumberVerificationClientFromCredentials(creds); err == nil {
		t.Error("expected error for key-only credentials (number verification)")
	}
}
