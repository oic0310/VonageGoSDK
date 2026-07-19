package redact

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

func newTestClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	creds, err := vonage.NewCredentials(vonage.WithAPIKey("test-key", "test-secret"))
	if err != nil {
		t.Fatalf("NewCredentials: %v", err)
	}
	c, err := NewClientFromCredentials(creds, WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewClientFromCredentials: %v", err)
	}
	return c
}

func TestRedactTransaction(t *testing.T) {
	tests := []struct {
		name     string
		product  Product
		opts     *TransactionOptions
		wantType string
	}{
		{name: "sms outbound", product: ProductSMS, opts: &TransactionOptions{Type: TypeOutbound}, wantType: "outbound"},
		{name: "voice without type", product: ProductVoice, opts: nil, wantType: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/redact/transaction" || r.Method != http.MethodPost {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("test-key:test-secret"))
				if got := r.Header.Get("Authorization"); got != wantAuth {
					t.Errorf("Authorization = %q", got)
				}
				var body map[string]string
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				if body["id"] != "tx-1" || body["product"] != string(tt.product) {
					t.Errorf("unexpected body: %v", body)
				}
				if got, ok := body["type"]; got != tt.wantType && (ok || tt.wantType != "") {
					t.Errorf("type = %q, want %q", got, tt.wantType)
				}
				w.WriteHeader(http.StatusNoContent)
			}))

			if err := c.RedactTransaction(context.Background(), "tx-1", tt.product, tt.opts); err != nil {
				t.Fatalf("RedactTransaction: %v", err)
			}
		})
	}
}

func TestRedactTransactionErrorMapping(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"type":"https://developer.nexmo.com/api-errors/redact#premature-redaction","title":"Premature Redaction","detail":"You must wait 60 minutes before redacting"}`))
	}))

	err := c.RedactTransaction(context.Background(), "tx-1", ProductSMS, &TransactionOptions{Type: TypeInbound})
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %T", err)
	}
	if !apiErr.IsForbidden() || apiErr.Title != "Premature Redaction" {
		t.Errorf("unexpected error %+v", apiErr)
	}
}

func TestNewClientFromCredentialsRequiresAPIKey(t *testing.T) {
	creds, _ := vonage.NewCredentials()
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Fatal("expected error for missing API key")
	}
}
