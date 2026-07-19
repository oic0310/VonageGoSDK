package pricing

import (
	"context"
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

const countryJSON = `{
	"countryCode": "JP",
	"countryName": "Japan",
	"currency": "EUR",
	"defaultPrice": "0.07000000",
	"dialingPrefix": "81",
	"networks": [
		{"type": "mobile", "price": "0.07000000", "currency": "EUR", "mcc": "440", "mnc": "10", "networkCode": "44010", "networkName": "NTT DoCoMo"}
	]
}`

func TestGetCountryPricing(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/get-pricing/outbound/sms" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("country") != "JP" {
			t.Errorf("country = %q", q.Get("country"))
		}
		if q.Get("api_key") != "test-key" || q.Get("api_secret") != "test-secret" {
			t.Errorf("missing api key auth params: %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(countryJSON))
	}))

	p, err := c.GetCountryPricing(context.Background(), TypeSMS, "JP")
	if err != nil {
		t.Fatalf("GetCountryPricing: %v", err)
	}
	if p.CountryCode != "JP" || p.DefaultPrice != "0.07000000" {
		t.Errorf("unexpected pricing %+v", p)
	}
	if len(p.Networks) != 1 || p.Networks[0].NetworkCode != "44010" {
		t.Errorf("unexpected networks %+v", p.Networks)
	}
}

func TestGetPrefixPricing(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/get-prefix-pricing/outbound/voice" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.URL.Query().Get("prefix") != "81" {
			t.Errorf("prefix = %q", r.URL.Query().Get("prefix"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"count": 1, "countries": [` + countryJSON + `]}`))
	}))

	p, err := c.GetPrefixPricing(context.Background(), TypeVoice, "81")
	if err != nil {
		t.Fatalf("GetPrefixPricing: %v", err)
	}
	if p.Count != 1 || len(p.Countries) != 1 || p.Countries[0].CountryName != "Japan" {
		t.Errorf("unexpected pricing %+v", p)
	}
}

func TestGetFullPricing(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/get-full-pricing/outbound/sms-transit" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"count": 1, "countries": [` + countryJSON + `]}`))
	}))

	p, err := c.GetFullPricing(context.Background(), TypeSMSTransit)
	if err != nil {
		t.Fatalf("GetFullPricing: %v", err)
	}
	if p.Count != 1 || len(p.Countries) != 1 {
		t.Errorf("unexpected pricing %+v", p)
	}
}

func TestGetCountryPricingError(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"type":"BAD_REQUEST","title":"Bad Request","detail":"Unknown country"}`))
	}))

	_, err := c.GetCountryPricing(context.Background(), TypeSMS, "XX")
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*vonage.Error)
	if !ok {
		t.Fatalf("expected *vonage.Error, got %T", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Detail != "Unknown country" {
		t.Errorf("unexpected error %+v", apiErr)
	}
}

func TestNewClientFromCredentialsRequiresAPIKey(t *testing.T) {
	creds, _ := vonage.NewCredentials()
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Fatal("expected error for missing API key")
	}
}
