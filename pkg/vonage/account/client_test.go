package account

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

func testCreds(t *testing.T) *vonage.Credentials {
	t.Helper()
	creds, err := vonage.NewCredentials(vonage.WithAPIKey("test-key", "test-secret"))
	if err != nil {
		t.Fatalf("NewCredentials: %v", err)
	}
	return creds
}

func newTestClient(t *testing.T, handler http.Handler) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := NewClientFromCredentials(testCreds(t), WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewClientFromCredentials: %v", err)
	}
	return c, srv
}

func TestNewClientFromCredentialsRequiresAPIKey(t *testing.T) {
	creds, _ := vonage.NewCredentials()
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Fatal("expected error for missing API key")
	}
	if _, err := NewClientFromCredentials(nil); err == nil {
		t.Fatal("expected error for nil credentials")
	}
}

func TestGetBalance(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/get-balance" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("api_key"); got != "test-key" {
			t.Errorf("api_key = %q, want test-key", got)
		}
		if got := r.URL.Query().Get("api_secret"); got != "test-secret" {
			t.Errorf("api_secret = %q, want test-secret", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"value": 10.28, "autoReload": true}`))
	}))

	bal, err := c.GetBalance(context.Background())
	if err != nil {
		t.Fatalf("GetBalance: %v", err)
	}
	if bal.Value != 10.28 || !bal.AutoReload {
		t.Errorf("unexpected balance %+v", bal)
	}
}

func TestTopUp(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/top-up" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if got := r.PostForm.Get("trx"); got != "trx-123" {
			t.Errorf("trx = %q", got)
		}
		if got := r.PostForm.Get("api_key"); got != "test-key" {
			t.Errorf("api_key = %q", got)
		}
		w.WriteHeader(http.StatusOK)
	}))

	if err := c.TopUp(context.Background(), "trx-123"); err != nil {
		t.Fatalf("TopUp: %v", err)
	}
}

func TestUpdateSettings(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/settings" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if got := r.PostForm.Get("moCallBackUrl"); got != "https://example.com/mo" {
			t.Errorf("moCallBackUrl = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"mo-callback-url":"https://example.com/mo","dr-callback-url":"https://example.com/dr","max-outbound-request":30,"max-inbound-request":30,"max-calls-per-second":10}`))
	}))

	s, err := c.UpdateSettings(context.Background(), &SettingsRequest{MOCallbackURL: "https://example.com/mo"})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if s.MOCallbackURL != "https://example.com/mo" || s.MaxOutboundRequest != 30 {
		t.Errorf("unexpected settings %+v", s)
	}
}

func TestSecretsCRUD(t *testing.T) {
	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("test-key:test-secret"))

	c, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != wantAuth {
			t.Errorf("Authorization = %q, want %q", got, wantAuth)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/accounts/test-key/secrets":
			w.Write([]byte(`{"_embedded":{"secrets":[{"id":"s1","created_at":"2026-01-01T00:00:00Z"}]}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/accounts/test-key/secrets":
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"id":"s2","created_at":"2026-01-02T00:00:00Z"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/accounts/test-key/secrets/s1":
			w.Write([]byte(`{"id":"s1","created_at":"2026-01-01T00:00:00Z"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/accounts/test-key/secrets/s1":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	ctx := context.Background()

	secrets, err := c.ListSecrets(ctx)
	if err != nil {
		t.Fatalf("ListSecrets: %v", err)
	}
	if len(secrets) != 1 || secrets[0].ID != "s1" {
		t.Errorf("unexpected secrets %+v", secrets)
	}

	created, err := c.CreateSecret(ctx, "new-secret")
	if err != nil {
		t.Fatalf("CreateSecret: %v", err)
	}
	if created.ID != "s2" {
		t.Errorf("created.ID = %q", created.ID)
	}

	got, err := c.GetSecret(ctx, "s1")
	if err != nil {
		t.Fatalf("GetSecret: %v", err)
	}
	if got.ID != "s1" {
		t.Errorf("got.ID = %q", got.ID)
	}

	if err := c.DeleteSecret(ctx, "s1"); err != nil {
		t.Fatalf("DeleteSecret: %v", err)
	}
}

func TestGetBalanceErrorMapping(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"type":"UNAUTHORIZED","title":"Unauthorized","detail":"Invalid credentials"}`))
	}))

	_, err := c.GetBalance(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*vonage.Error)
	if !ok {
		t.Fatalf("expected *vonage.Error, got %T: %v", err, err)
	}
	if !apiErr.IsUnauthorized() || apiErr.Title != "Unauthorized" {
		t.Errorf("unexpected error %+v", apiErr)
	}
}
