package numbers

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

func TestList(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/numbers" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("api_key") != "test-key" || q.Get("api_secret") != "test-secret" {
			t.Errorf("missing auth params: %v", q)
		}
		if q.Get("country") != "JP" || q.Get("size") != "25" || q.Get("has_application") != "false" {
			t.Errorf("unexpected query: %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"count":1,"numbers":[{"country":"JP","msisdn":"81901234567","moHttpUrl":"https://example.com/mo","type":"mobile-lvn","features":["SMS","VOICE"],"voiceCallbackType":"app","voiceCallbackValue":"app-1","app_id":"app-1"}]}`))
	}))

	hasApp := false
	resp, err := c.List(context.Background(), &ListOptions{Country: "JP", Size: 25, HasApplication: &hasApp})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if resp.Count != 1 || len(resp.Numbers) != 1 {
		t.Fatalf("unexpected response %+v", resp)
	}
	n := resp.Numbers[0]
	if n.MSISDN != "81901234567" || n.AppID != "app-1" || len(n.Features) != 2 {
		t.Errorf("unexpected number %+v", n)
	}
}

func TestSearch(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/number/search" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("country") != "JP" || q.Get("type") != TypeMobileLVN ||
			q.Get("features") != "SMS,VOICE" || q.Get("search_pattern") != "1" || q.Get("pattern") != "090" {
			t.Errorf("unexpected query: %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"count":1,"numbers":[{"country":"JP","msisdn":"81900000001","type":"mobile-lvn","cost":"1.25","features":["SMS","VOICE"]}]}`))
	}))

	sp := SearchPatternAnywhere
	resp, err := c.Search(context.Background(), "JP", &SearchOptions{
		Type:          TypeMobileLVN,
		Pattern:       "090",
		SearchPattern: &sp,
		Features:      "SMS,VOICE",
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if resp.Count != 1 || resp.Numbers[0].Cost != "1.25" {
		t.Errorf("unexpected response %+v", resp)
	}
}

func TestBuy(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/number/buy" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.PostForm.Get("country") != "JP" || r.PostForm.Get("msisdn") != "81900000001" {
			t.Errorf("unexpected form: %v", r.PostForm)
		}
		if r.PostForm.Get("api_key") != "test-key" || r.PostForm.Get("api_secret") != "test-secret" {
			t.Errorf("missing auth in form: %v", r.PostForm)
		}
		if r.PostForm.Get("target_api_key") != "sub-key" {
			t.Errorf("target_api_key = %q", r.PostForm.Get("target_api_key"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"error-code":"200","error-code-label":"success"}`))
	}))

	if err := c.Buy(context.Background(), "JP", "81900000001", "sub-key"); err != nil {
		t.Fatalf("Buy: %v", err)
	}
}

func TestBuyErrorCodeMapping(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"error-code":"420","error-code-label":"method failed"}`))
	}))

	err := c.Buy(context.Background(), "JP", "81900000001", "")
	if err == nil {
		t.Fatal("expected error")
	}
	var numErr *Error
	if !errors.As(err, &numErr) {
		t.Fatalf("expected *numbers.Error, got %T: %v", err, err)
	}
	if numErr.Code != "420" || numErr.Label != "method failed" {
		t.Errorf("unexpected error %+v", numErr)
	}
}

func TestCancel(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/number/cancel" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"error-code":"200","error-code-label":"success"}`))
	}))

	if err := c.Cancel(context.Background(), "JP", "81900000001", ""); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
}

func TestUpdate(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/number/update" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.PostForm.Get("app_id") != "app-2" || r.PostForm.Get("voiceCallbackType") != "app" {
			t.Errorf("unexpected form: %v", r.PostForm)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"error-code":"200","error-code-label":"success"}`))
	}))

	err := c.Update(context.Background(), "JP", "81900000001", &UpdateOptions{
		AppID:             "app-2",
		VoiceCallbackType: "app",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
}

func TestUpdateHTTPError(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(420)
		w.Write([]byte(`{"error-code":"420","error-code-label":"method failed"}`))
	}))

	err := c.Update(context.Background(), "JP", "81900000001", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %T", err)
	}
	if apiErr.StatusCode != 420 {
		t.Errorf("StatusCode = %d", apiErr.StatusCode)
	}
}

func TestNewClientFromCredentialsRequiresAPIKey(t *testing.T) {
	creds, _ := vonage.NewCredentials()
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Fatal("expected error for missing API key")
	}
}
