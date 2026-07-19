package verify

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

var (
	testKeyOnce sync.Once
	testKey     *rsa.PrivateKey
)

func testRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	testKeyOnce.Do(func() {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			panic(err)
		}
		testKey = key
	})
	return testKey
}

// newTestClient builds a client with both API key and application credentials
// pointed at the given test server URL.
func newTestClient(t *testing.T, serverURL string, opts ...ClientOption) *Client {
	t.Helper()
	creds, err := vonage.NewCredentials(
		vonage.WithAPIKey("test-key", "test-secret"),
		vonage.WithApplication("test-app-id", ""),
		vonage.WithPrivateKey(testRSAKey(t)),
	)
	if err != nil {
		t.Fatalf("NewCredentials: %v", err)
	}
	client, err := NewClientFromCredentials(creds, append([]ClientOption{WithBaseURL(serverURL)}, opts...)...)
	if err != nil {
		t.Fatalf("NewClientFromCredentials: %v", err)
	}
	return client
}

// newKeyOnlyTestClient builds a client with API key credentials only.
func newKeyOnlyTestClient(t *testing.T, serverURL string, opts ...ClientOption) *Client {
	t.Helper()
	creds, err := vonage.NewCredentials(vonage.WithAPIKey("test-key", "test-secret"))
	if err != nil {
		t.Fatalf("NewCredentials: %v", err)
	}
	client, err := NewClientFromCredentials(creds, append([]ClientOption{WithBaseURL(serverURL)}, opts...)...)
	if err != nil {
		t.Fatalf("NewClientFromCredentials: %v", err)
	}
	return client
}

func writeJSON(t *testing.T, w http.ResponseWriter, status int, body string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write([]byte(body)); err != nil {
		t.Errorf("write response: %v", err)
	}
}

func TestNewClientFromCredentials_NotConfigured(t *testing.T) {
	creds, err := vonage.NewCredentials()
	if err != nil {
		t.Fatalf("NewCredentials: %v", err)
	}
	if _, err := NewClientFromCredentials(creds); !errors.Is(err, vonage.ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
	if _, err := NewClientFromCredentials(nil); !errors.Is(err, vonage.ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured for nil creds, got %v", err)
	}
}

// ========================================
// Verify v2
// ========================================

func TestStartV2(t *testing.T) {
	var gotReq StartV2Request
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v2/verify" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
			t.Errorf("decode body: %v", err)
		}
		writeJSON(t, w, http.StatusAccepted, `{"request_id":"v2-req-1","check_url":"https://api.nexmo.com/v2/verify/v2-req-1/silent-auth/redirect"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, WithBrand("DefaultBrand"), WithLocale("ja-jp"), WithCodeLength(6))
	result, err := client.StartV2(context.Background(), "81901234567", &StartOptions{
		V2Channels:     []V2Channel{V2ChannelSMS, V2ChannelWhatsApp, V2ChannelVoice},
		ChannelTimeout: 60,
		ClientRef:      "ref-1",
		From:           "MyService",
	})
	if err != nil {
		t.Fatalf("StartV2: %v", err)
	}

	if !strings.HasPrefix(gotAuth, "Bearer ") {
		t.Errorf("expected JWT Bearer auth, got %q", gotAuth)
	}
	if gotReq.Brand != "DefaultBrand" {
		t.Errorf("brand = %q, want DefaultBrand", gotReq.Brand)
	}
	if gotReq.Locale != "ja-jp" || gotReq.CodeLength != 6 {
		t.Errorf("locale/code_length = %q/%d, want ja-jp/6", gotReq.Locale, gotReq.CodeLength)
	}
	if gotReq.ChannelTimeout != 60 || gotReq.ClientRef != "ref-1" {
		t.Errorf("channel_timeout/client_ref = %d/%q", gotReq.ChannelTimeout, gotReq.ClientRef)
	}
	if len(gotReq.Workflow) != 3 {
		t.Fatalf("workflow steps = %d, want 3", len(gotReq.Workflow))
	}
	wantChannels := []V2Channel{V2ChannelSMS, V2ChannelWhatsApp, V2ChannelVoice}
	for i, step := range gotReq.Workflow {
		if step.Channel != wantChannels[i] {
			t.Errorf("workflow[%d].channel = %q, want %q", i, step.Channel, wantChannels[i])
		}
		if step.To != "81901234567" {
			t.Errorf("workflow[%d].to = %q", i, step.To)
		}
	}
	// From applies to sms/whatsapp but not voice.
	if gotReq.Workflow[0].From != "MyService" || gotReq.Workflow[1].From != "MyService" {
		t.Errorf("sms/whatsapp from = %q/%q, want MyService", gotReq.Workflow[0].From, gotReq.Workflow[1].From)
	}
	if gotReq.Workflow[2].From != "" {
		t.Errorf("voice from = %q, want empty", gotReq.Workflow[2].From)
	}

	if result.RequestID != "v2-req-1" || result.Version != 2 || result.Channel != "sms" {
		t.Errorf("unexpected result: %+v", result)
	}
	if result.CheckURL == "" {
		t.Error("expected check_url to be set")
	}
}

func TestStartV2_BasicAuthFallback(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		writeJSON(t, w, http.StatusAccepted, `{"request_id":"v2-req-basic"}`)
	}))
	defer srv.Close()

	client := newKeyOnlyTestClient(t, srv.URL, WithBrand("MyApp"))
	if _, err := client.StartV2(context.Background(), "81901234567", &StartOptions{V2Channels: []V2Channel{V2ChannelSMS}}); err != nil {
		t.Fatalf("StartV2: %v", err)
	}
	if !strings.HasPrefix(gotAuth, "Basic ") {
		t.Errorf("expected Basic auth for key-only credentials, got %q", gotAuth)
	}
}

func TestStartV2_BrandRequired(t *testing.T) {
	client := newTestClient(t, "http://unused.invalid")
	if _, err := client.StartV2(context.Background(), "81901234567", &StartOptions{V2Channels: []V2Channel{V2ChannelSMS}}); !errors.Is(err, ErrBrandRequired) {
		t.Fatalf("expected ErrBrandRequired, got %v", err)
	}
}

func TestCheckV2(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v2/verify/v2-req-1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body["code"] != "1234" {
			t.Errorf("code = %q, want 1234", body["code"])
		}
		writeJSON(t, w, http.StatusOK, `{"request_id":"v2-req-1","status":"completed"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	result, err := client.CheckV2(context.Background(), "v2-req-1", "1234")
	if err != nil {
		t.Fatalf("CheckV2: %v", err)
	}
	if !result.Verified || result.Status != "completed" || result.Version != 2 {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestCheckV2_InvalidCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusBadRequest,
			`{"type":"https://developer.vonage.com/api-errors/verify#invalid-code","title":"Invalid Code","detail":"The code you provided does not match the expected value."}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)

	// Explicit CheckV2 surfaces the API error.
	_, err := client.CheckV2(context.Background(), "v2-req-1", "0000")
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %v", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Title != "Invalid Code" {
		t.Errorf("unexpected error: %+v", apiErr)
	}

	// The unified CheckVerification is lenient for wrong codes.
	client.recordVersion("v2-req-1", 2)
	result, err := client.CheckVerification(context.Background(), "v2-req-1", "0000")
	if err != nil {
		t.Fatalf("CheckVerification: %v", err)
	}
	if result.Verified || result.Version != 2 {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestCancelV2(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Method != http.MethodDelete || r.URL.Path != "/v2/verify/v2-req-1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	if err := client.CancelV2(context.Background(), "v2-req-1"); err != nil {
		t.Fatalf("CancelV2: %v", err)
	}
	if !called {
		t.Error("cancel endpoint not called")
	}
}

func TestNextWorkflow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v2/verify/v2-req-1/next_workflow" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		writeJSON(t, w, http.StatusOK, `{"request_id":"v2-req-1"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	if err := client.NextWorkflow(context.Background(), "v2-req-1"); err != nil {
		t.Fatalf("NextWorkflow: %v", err)
	}
}

// ========================================
// Verify v1 (legacy)
// ========================================

func TestStartV1(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/verify/json" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		want := map[string]string{
			"api_key":         "test-key",
			"api_secret":      "test-secret",
			"number":          "81901234567",
			"brand":           "MyApp",
			"code_length":     "4",
			"lg":              "ja-jp",
			"pin_expiry":      "300",
			"next_event_wait": "90",
			"workflow_id":     "6",
		}
		for k, v := range want {
			if got := r.PostForm.Get(k); got != v {
				t.Errorf("form[%s] = %q, want %q", k, got, v)
			}
		}
		writeJSON(t, w, http.StatusOK, `{"request_id":"v1-req-1","status":"0"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, WithBrand("MyApp"))
	result, err := client.StartV1(context.Background(), "81901234567", &StartOptions{
		CodeLength:     4,
		Locale:         "ja-jp",
		PINExpiry:      300,
		ChannelTimeout: 90,
		WorkflowID:     WorkflowSMS,
	})
	if err != nil {
		t.Fatalf("StartV1: %v", err)
	}
	if result.RequestID != "v1-req-1" || result.Status != "0" || result.Version != 1 {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestStartV1_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusOK, `{"request_id":"","status":"2","error_text":"Your request is incomplete and missing the mandatory parameter: brand"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, WithBrand("MyApp"))
	_, err := client.StartV1(context.Background(), "81901234567", nil)
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %v", err)
	}
	if status, ok := v1ErrorStatus(err); !ok || status != "2" {
		t.Errorf("v1 status = %q (%v), want 2", status, ok)
	}
	if !strings.Contains(apiErr.Detail, "mandatory parameter") {
		t.Errorf("detail = %q, want error_text propagated", apiErr.Detail)
	}
}

func TestCheckV1(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/verify/check/json" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.PostForm.Get("request_id") != "v1-req-1" || r.PostForm.Get("code") != "1234" {
			t.Errorf("unexpected form: %v", r.PostForm)
		}
		if r.PostForm.Get("api_key") != "test-key" {
			t.Errorf("api_key = %q", r.PostForm.Get("api_key"))
		}
		writeJSON(t, w, http.StatusOK,
			`{"request_id":"v1-req-1","status":"0","price":"0.10000000","currency":"EUR","estimated_price_messages_sent":"0.03330000"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	result, err := client.CheckV1(context.Background(), "v1-req-1", "1234")
	if err != nil {
		t.Fatalf("CheckV1: %v", err)
	}
	if !result.Verified || result.Status != "0" || result.Version != 1 {
		t.Errorf("unexpected result: %+v", result)
	}
	if result.Price != "0.10000000" || result.Currency != "EUR" || result.EstimatedPriceMessagesSent != "0.03330000" {
		t.Errorf("billing fields not mapped: %+v", result)
	}
}

func TestCheckV1_WrongCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusOK, `{"request_id":"v1-req-1","status":"16","error_text":"The code inserted does not match the expected value"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)

	// Explicit CheckV1 maps status!="0" to *vonage.Error.
	_, err := client.CheckV1(context.Background(), "v1-req-1", "0000")
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %v", err)
	}
	if status, ok := v1ErrorStatus(err); !ok || status != V1StatusWrongCode {
		t.Errorf("v1 status = %q (%v), want 16", status, ok)
	}

	// Unified CheckVerification is lenient for the wrong-code status.
	client.recordVersion("v1-req-1", 1)
	result, err := client.CheckVerification(context.Background(), "v1-req-1", "0000")
	if err != nil {
		t.Fatalf("CheckVerification: %v", err)
	}
	if result.Verified || result.Status != "16" || result.Version != 1 {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestControlV1(t *testing.T) {
	tests := []struct {
		name     string
		response string
		wantErr  bool
	}{
		{name: "cancel ok", response: `{"status":"0","command":"cancel"}`, wantErr: false},
		{name: "error status", response: `{"status":"6","error_text":"The requestId 'x' does not exist or its no longer active."}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/verify/control/json" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse form: %v", err)
				}
				if r.PostForm.Get("cmd") != CommandCancel {
					t.Errorf("cmd = %q, want cancel", r.PostForm.Get("cmd"))
				}
				writeJSON(t, w, http.StatusOK, tt.response)
			}))
			defer srv.Close()

			client := newTestClient(t, srv.URL)
			resp, err := client.ControlV1(context.Background(), "v1-req-1", CommandCancel)
			if tt.wantErr {
				var apiErr *vonage.Error
				if !errors.As(err, &apiErr) {
					t.Fatalf("expected *vonage.Error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ControlV1: %v", err)
			}
			if resp.Command != "cancel" {
				t.Errorf("command = %q", resp.Command)
			}
		})
	}
}

func TestTriggerNextEventV1(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.PostForm.Get("cmd") != CommandTriggerNextEvent {
			t.Errorf("cmd = %q, want trigger_next_event", r.PostForm.Get("cmd"))
		}
		writeJSON(t, w, http.StatusOK, `{"status":"0","command":"trigger_next_event"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	if err := client.TriggerNextEventV1(context.Background(), "v1-req-1"); err != nil {
		t.Fatalf("TriggerNextEventV1: %v", err)
	}
}

func TestSearchV1(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/verify/search/json" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("request_id") != "v1-req-1" || q.Get("api_key") != "test-key" {
			t.Errorf("unexpected query: %v", q)
		}
		writeJSON(t, w, http.StatusOK,
			`{"request_id":"v1-req-1","status":"SUCCESS","number":"81901234567","checks":[{"date_received":"2026-07-19 10:00:00","code":"1234","status":"VALID","ip_address":""}]}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	resp, err := client.SearchV1(context.Background(), "v1-req-1")
	if err != nil {
		t.Fatalf("SearchV1: %v", err)
	}
	if resp.Status != "SUCCESS" || len(resp.Checks) != 1 || resp.Checks[0].Code != "1234" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

// ========================================
// Unified API: auto version selection
// ========================================

func TestStartVerification_AutoSelection(t *testing.T) {
	tests := []struct {
		name        string
		opts        *StartOptions
		wantPath    string
		wantVersion int
	}{
		{name: "nil opts uses v1", opts: nil, wantPath: "/verify/json", wantVersion: 1},
		{name: "opts without channels uses v1", opts: &StartOptions{CodeLength: 4}, wantPath: "/verify/json", wantVersion: 1},
		{
			name:        "v2 channels use v2",
			opts:        &StartOptions{V2Channels: []V2Channel{V2ChannelSMS}},
			wantPath:    "/v2/verify",
			wantVersion: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				switch r.URL.Path {
				case "/verify/json":
					writeJSON(t, w, http.StatusOK, `{"request_id":"auto-req","status":"0"}`)
				case "/v2/verify":
					writeJSON(t, w, http.StatusAccepted, `{"request_id":"auto-req"}`)
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()

			client := newTestClient(t, srv.URL, WithBrand("MyApp"))
			result, err := client.StartVerification(context.Background(), "81901234567", tt.opts)
			if err != nil {
				t.Fatalf("StartVerification: %v", err)
			}
			if gotPath != tt.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tt.wantPath)
			}
			if result.Version != tt.wantVersion {
				t.Errorf("version = %d, want %d", result.Version, tt.wantVersion)
			}
			// The version must be recorded for later check/cancel routing.
			if got := client.versionOf("auto-req"); got != tt.wantVersion {
				t.Errorf("recorded version = %d, want %d", got, tt.wantVersion)
			}
		})
	}
}

func TestCheckVerification_UsesRecordedVersion(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/verify/json":
			writeJSON(t, w, http.StatusOK, `{"request_id":"v1-req-9","status":"0"}`)
		case "/verify/check/json":
			writeJSON(t, w, http.StatusOK, `{"request_id":"v1-req-9","status":"0"}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, WithBrand("MyApp"))
	result, err := client.StartVerification(context.Background(), "81901234567", nil)
	if err != nil {
		t.Fatalf("StartVerification: %v", err)
	}
	check, err := client.CheckVerification(context.Background(), result.RequestID, "1234")
	if err != nil {
		t.Fatalf("CheckVerification: %v", err)
	}
	if !check.Verified || check.Version != 1 {
		t.Errorf("unexpected check result: %+v", check)
	}
	// A v1-started request must not touch any /v2 endpoint.
	for _, p := range paths {
		if strings.HasPrefix(p, "/v2/") {
			t.Errorf("unexpected v2 call: %s", p)
		}
	}
}

func TestCheckVerification_FallbackV2ToV1(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/v2/verify/unknown-req":
			writeJSON(t, w, http.StatusNotFound,
				`{"type":"https://developer.vonage.com/api-errors#not-found","title":"Not Found","detail":"Request not found"}`)
		case "/verify/check/json":
			writeJSON(t, w, http.StatusOK, `{"request_id":"unknown-req","status":"0"}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	result, err := client.CheckVerification(context.Background(), "unknown-req", "1234")
	if err != nil {
		t.Fatalf("CheckVerification: %v", err)
	}
	if !result.Verified || result.Version != 1 {
		t.Errorf("unexpected result: %+v", result)
	}
	want := []string{"/v2/verify/unknown-req", "/verify/check/json"}
	if len(paths) != 2 || paths[0] != want[0] || paths[1] != want[1] {
		t.Errorf("paths = %v, want %v", paths, want)
	}
}

func TestCancelVerification_Routing(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/verify/control/json":
			writeJSON(t, w, http.StatusOK, `{"status":"0","command":"cancel"}`)
		case "/v2/verify/v2-req-5":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	client.recordVersion("v1-req-5", 1)
	client.recordVersion("v2-req-5", 2)

	if err := client.CancelVerification(context.Background(), "v1-req-5"); err != nil {
		t.Fatalf("CancelVerification v1: %v", err)
	}
	if err := client.CancelVerification(context.Background(), "v2-req-5"); err != nil {
		t.Fatalf("CancelVerification v2: %v", err)
	}
	want := []string{"POST /verify/control/json", "DELETE /v2/verify/v2-req-5"}
	if len(paths) != 2 || paths[0] != want[0] || paths[1] != want[1] {
		t.Errorf("paths = %v, want %v", paths, want)
	}
}

// ========================================
// Templates
// ========================================

func TestTemplateCRUD(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v2/verify/templates", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			q := r.URL.Query()
			if q.Get("page") != "1" || q.Get("page_size") != "10" {
				t.Errorf("unexpected query: %v", q)
			}
			writeJSON(t, w, http.StatusOK,
				`{"page_size":10,"page":1,"total_pages":1,"total_items":1,"_embedded":{"templates":[{"template_id":"tpl-1","name":"my-template","is_default":true}]}}`)
		case http.MethodPost:
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode body: %v", err)
			}
			if body["name"] != "my-template" {
				t.Errorf("name = %q", body["name"])
			}
			writeJSON(t, w, http.StatusCreated, `{"template_id":"tpl-1","name":"my-template","is_default":false}`)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})
	mux.HandleFunc("/v2/verify/templates/tpl-1", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(t, w, http.StatusOK, `{"template_id":"tpl-1","name":"my-template","is_default":false}`)
		case http.MethodPatch:
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode body: %v", err)
			}
			if body["name"] != "renamed" || body["is_default"] != true {
				t.Errorf("unexpected patch body: %v", body)
			}
			writeJSON(t, w, http.StatusOK, `{"template_id":"tpl-1","name":"renamed","is_default":true}`)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	ctx := context.Background()

	created, err := client.CreateTemplate(ctx, "my-template")
	if err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}
	if created.TemplateID != "tpl-1" || created.Name != "my-template" {
		t.Errorf("unexpected created template: %+v", created)
	}

	list, err := client.ListTemplates(ctx, 1, 10)
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if list.TotalItems != 1 || len(list.Embedded.Templates) != 1 || list.Embedded.Templates[0].TemplateID != "tpl-1" {
		t.Errorf("unexpected list: %+v", list)
	}

	got, err := client.GetTemplate(ctx, "tpl-1")
	if err != nil {
		t.Fatalf("GetTemplate: %v", err)
	}
	if got.TemplateID != "tpl-1" {
		t.Errorf("unexpected template: %+v", got)
	}

	isDefault := true
	updated, err := client.UpdateTemplate(ctx, "tpl-1", &TemplateUpdate{Name: "renamed", IsDefault: &isDefault})
	if err != nil {
		t.Fatalf("UpdateTemplate: %v", err)
	}
	if updated.Name != "renamed" || !updated.IsDefault {
		t.Errorf("unexpected updated template: %+v", updated)
	}

	if err := client.DeleteTemplate(ctx, "tpl-1"); err != nil {
		t.Fatalf("DeleteTemplate: %v", err)
	}
}

func TestTemplateFragmentCRUD(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v2/verify/templates/tpl-1/template_fragments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(t, w, http.StatusOK,
				`{"page_size":10,"page":1,"total_pages":1,"total_items":1,"_embedded":{"template_fragments":[{"template_fragment_id":"frag-1","channel":"sms","locale":"ja-jp","text":"code: ${code}"}]}}`)
		case http.MethodPost:
			var body TemplateFragmentRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode body: %v", err)
			}
			if body.Channel != FragmentChannelSMS || body.Locale != "ja-jp" || body.Text != "code: ${code}" {
				t.Errorf("unexpected create body: %+v", body)
			}
			writeJSON(t, w, http.StatusCreated,
				`{"template_fragment_id":"frag-1","channel":"sms","locale":"ja-jp","text":"code: ${code}"}`)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})
	mux.HandleFunc("/v2/verify/templates/tpl-1/template_fragments/frag-1", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(t, w, http.StatusOK,
				`{"template_fragment_id":"frag-1","channel":"sms","locale":"ja-jp","text":"code: ${code}"}`)
		case http.MethodPatch:
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode body: %v", err)
			}
			if body["text"] != "new text ${code}" {
				t.Errorf("text = %q", body["text"])
			}
			writeJSON(t, w, http.StatusOK,
				`{"template_fragment_id":"frag-1","channel":"sms","locale":"ja-jp","text":"new text ${code}"}`)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	ctx := context.Background()

	created, err := client.CreateTemplateFragment(ctx, "tpl-1", &TemplateFragmentRequest{
		Channel: FragmentChannelSMS,
		Locale:  "ja-jp",
		Text:    "code: ${code}",
	})
	if err != nil {
		t.Fatalf("CreateTemplateFragment: %v", err)
	}
	if created.TemplateFragmentID != "frag-1" {
		t.Errorf("unexpected created fragment: %+v", created)
	}

	list, err := client.ListTemplateFragments(ctx, "tpl-1", 0, 0)
	if err != nil {
		t.Fatalf("ListTemplateFragments: %v", err)
	}
	if len(list.Embedded.TemplateFragments) != 1 || list.Embedded.TemplateFragments[0].Channel != FragmentChannelSMS {
		t.Errorf("unexpected list: %+v", list)
	}

	got, err := client.GetTemplateFragment(ctx, "tpl-1", "frag-1")
	if err != nil {
		t.Fatalf("GetTemplateFragment: %v", err)
	}
	if got.Text != "code: ${code}" {
		t.Errorf("unexpected fragment: %+v", got)
	}

	updated, err := client.UpdateTemplateFragment(ctx, "tpl-1", "frag-1", "new text ${code}")
	if err != nil {
		t.Fatalf("UpdateTemplateFragment: %v", err)
	}
	if updated.Text != "new text ${code}" {
		t.Errorf("unexpected updated fragment: %+v", updated)
	}

	if err := client.DeleteTemplateFragment(ctx, "tpl-1", "frag-1"); err != nil {
		t.Fatalf("DeleteTemplateFragment: %v", err)
	}
}

// ========================================
// Error mapping
// ========================================

func TestErrorMapping_RFC7807(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusUnauthorized,
			`{"type":"https://developer.vonage.com/api-errors#unauthorized","title":"Unauthorized","detail":"Invalid credentials supplied","instance":"inst-1"}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, WithBrand("MyApp"))
	_, err := client.StartV2(context.Background(), "81901234567", &StartOptions{V2Channels: []V2Channel{V2ChannelSMS}})
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %v", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", apiErr.StatusCode)
	}
	if apiErr.Title != "Unauthorized" || apiErr.Detail != "Invalid credentials supplied" || apiErr.Instance != "inst-1" {
		t.Errorf("unexpected error fields: %+v", apiErr)
	}
	if !apiErr.IsUnauthorized() {
		t.Error("IsUnauthorized() = false")
	}
}

func TestErrorMapping_V2Gone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusGone,
			`{"type":"https://developer.vonage.com/api-errors/verify#expired","title":"Invalid Code","detail":"An incorrect code has been provided too many times."}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	client.recordVersion("v2-req-gone", 2)
	// A 410 is not a wrong-code condition, so even the lenient
	// CheckVerification must surface it as an error.
	_, err := client.CheckVerification(context.Background(), "v2-req-gone", "0000")
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %v", err)
	}
	if apiErr.StatusCode != http.StatusGone {
		t.Errorf("status = %d, want 410", apiErr.StatusCode)
	}
}
