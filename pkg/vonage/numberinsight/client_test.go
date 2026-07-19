package numberinsight

import (
	"context"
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

func TestBasic(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ni/basic/json" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("number") != "819012345678" || q.Get("country") != "JP" {
			t.Errorf("unexpected query: %v", q)
		}
		if q.Get("api_key") != "test-key" || q.Get("api_secret") != "test-secret" {
			t.Errorf("missing auth params: %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":0,"status_message":"Success","request_id":"req-1","international_format_number":"819012345678","national_format_number":"090-1234-5678","country_code":"JP","country_code_iso3":"JPN","country_name":"Japan","country_prefix":"81"}`))
	}))

	res, err := c.Basic(context.Background(), "819012345678", &Options{Country: "JP"})
	if err != nil {
		t.Fatalf("Basic: %v", err)
	}
	if res.RequestID != "req-1" || res.CountryCodeISO3 != "JPN" {
		t.Errorf("unexpected result %+v", res)
	}
}

func TestStandard(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ni/standard/json" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":0,"status_message":"Success","request_id":"req-2","international_format_number":"819012345678","country_code":"JP","current_carrier":{"network_code":"44010","name":"NTT DoCoMo","country":"JP","network_type":"mobile"},"original_carrier":{"network_code":"44020","name":"SoftBank","country":"JP","network_type":"mobile"},"ported":"ported"}`))
	}))

	res, err := c.Standard(context.Background(), "819012345678", nil)
	if err != nil {
		t.Fatalf("Standard: %v", err)
	}
	if res.CurrentCarrier == nil || res.CurrentCarrier.Name != "NTT DoCoMo" {
		t.Errorf("unexpected current carrier %+v", res.CurrentCarrier)
	}
	if res.Ported != "ported" {
		t.Errorf("Ported = %q", res.Ported)
	}
}

func TestAdvanced(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ni/advanced/json" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":0,"status_message":"Success","request_id":"req-3","valid_number":"valid","reachable":"reachable","roaming":{"status":"roaming","roaming_country_code":"US","roaming_network_code":"310004","roaming_network_name":"Verizon"},"lookup_outcome":0,"lookup_outcome_message":"Success"}`))
	}))

	res, err := c.Advanced(context.Background(), "819012345678", nil)
	if err != nil {
		t.Fatalf("Advanced: %v", err)
	}
	if res.ValidNumber != "valid" || res.Reachable != "reachable" {
		t.Errorf("unexpected result %+v", res)
	}
	if res.Roaming == nil || res.Roaming.RoamingNetworkName != "Verizon" {
		t.Errorf("unexpected roaming %+v", res.Roaming)
	}
}

func TestAdvancedAsync(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ni/advanced/async/json" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("callback") != "https://example.com/insight" {
			t.Errorf("callback = %q", q.Get("callback"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"request_id":"req-4","number":"819012345678","remaining_balance":"10.000000","request_price":"0.03000000","status":0}`))
	}))

	res, err := c.AdvancedAsync(context.Background(), "819012345678", "https://example.com/insight", nil)
	if err != nil {
		t.Fatalf("AdvancedAsync: %v", err)
	}
	if res.RequestID != "req-4" || res.RemainingBalance != "10.000000" {
		t.Errorf("unexpected result %+v", res)
	}
}

func TestStatusErrorMapping(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":3,"status_message":"Invalid request :: Not valid number format detected"}`))
	}))

	_, err := c.Basic(context.Background(), "invalid", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var niErr *Error
	if !errors.As(err, &niErr) {
		t.Fatalf("expected *numberinsight.Error, got %T: %v", err, err)
	}
	if niErr.Status != 3 || niErr.Message == "" {
		t.Errorf("unexpected error %+v", niErr)
	}
}

func TestHTTPErrorMapping(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"title":"Unauthorized"}`))
	}))

	_, err := c.Advanced(context.Background(), "819012345678", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %T", err)
	}
	if !apiErr.IsUnauthorized() {
		t.Errorf("unexpected error %+v", apiErr)
	}
}

func TestNewClientFromCredentialsRequiresAPIKey(t *testing.T) {
	creds, _ := vonage.NewCredentials()
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Fatal("expected error for missing API key")
	}
}
