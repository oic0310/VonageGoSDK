package application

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

func checkBasicAuth(t *testing.T, r *http.Request) {
	t.Helper()
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("test-key:test-secret"))
	if got := r.Header.Get("Authorization"); got != want {
		t.Errorf("Authorization = %q, want %q", got, want)
	}
}

const appJSON = `{
	"id": "app-1",
	"name": "My App",
	"keys": {"public_key": "-----BEGIN PUBLIC KEY-----..."},
	"privacy": {"improve_ai": false},
	"capabilities": {
		"voice": {
			"webhooks": {
				"answer_url": {"address": "https://example.com/answer", "http_method": "GET"},
				"event_url": {"address": "https://example.com/event", "http_method": "POST"}
			},
			"signed_callbacks": true
		},
		"messages": {
			"webhooks": {
				"inbound_url": {"address": "https://example.com/inbound", "http_method": "POST"},
				"status_url": {"address": "https://example.com/status", "http_method": "POST"}
			},
			"version": "v1"
		},
		"rtc": {"webhooks": {"event_url": {"address": "https://example.com/rtc", "http_method": "POST"}}},
		"video": {},
		"vbc": {}
	}
}`

func TestList(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBasicAuth(t, r)
		if r.URL.Path != "/v2/applications" || r.Method != http.MethodGet {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("page_size") != "10" || q.Get("page") != "2" {
			t.Errorf("unexpected query: %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"page_size":10,"page":2,"total_items":11,"total_pages":2,"_embedded":{"applications":[` + appJSON + `]}}`))
	}))

	resp, err := c.List(context.Background(), &ListOptions{PageSize: 10, Page: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if resp.TotalItems != 11 || len(resp.Applications()) != 1 {
		t.Fatalf("unexpected response %+v", resp)
	}
	app := resp.Applications()[0]
	if app.ID != "app-1" || app.Capabilities == nil || app.Capabilities.Voice == nil {
		t.Errorf("unexpected application %+v", app)
	}
	if app.Capabilities.Voice.Webhooks.AnswerURL.Address != "https://example.com/answer" {
		t.Errorf("unexpected answer_url %+v", app.Capabilities.Voice.Webhooks.AnswerURL)
	}
	if app.Capabilities.Voice.SignedCallbacks == nil || !*app.Capabilities.Voice.SignedCallbacks {
		t.Error("signed_callbacks not decoded")
	}
}

func TestCreate(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBasicAuth(t, r)
		if r.URL.Path != "/v2/applications" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["name"] != "My App" {
			t.Errorf("name = %v", body["name"])
		}
		if _, ok := body["capabilities"].(map[string]interface{})["messages"]; !ok {
			t.Errorf("missing messages capability in body: %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(appJSON))
	}))

	created, err := c.Create(context.Background(), &Application{
		Name: "My App",
		Capabilities: &Capabilities{
			Messages: &MessagesCapability{
				Webhooks: &MessagesWebhooks{
					InboundURL: &Webhook{Address: "https://example.com/inbound", HTTPMethod: "POST"},
				},
				Version: "v1",
			},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != "app-1" {
		t.Errorf("created.ID = %q", created.ID)
	}
}

func TestGetUpdateDelete(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBasicAuth(t, r)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/applications/app-1":
			w.Write([]byte(appJSON))
		case r.Method == http.MethodPut && r.URL.Path == "/v2/applications/app-1":
			var body Application
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Name != "Renamed" {
				t.Errorf("name = %q", body.Name)
			}
			w.Write([]byte(`{"id":"app-1","name":"Renamed"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v2/applications/app-1":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	ctx := context.Background()

	app, err := c.Get(ctx, "app-1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if app.Name != "My App" {
		t.Errorf("app.Name = %q", app.Name)
	}

	updated, err := c.Update(ctx, "app-1", &Application{Name: "Renamed"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Renamed" {
		t.Errorf("updated.Name = %q", updated.Name)
	}

	if err := c.Delete(ctx, "app-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestGetErrorMapping(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"type":"https://developer.nexmo.com/api-errors#not-found","title":"Not Found","detail":"Application app-x was not found"}`))
	}))

	_, err := c.Get(context.Background(), "app-x")
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %T", err)
	}
	if !apiErr.IsNotFound() || apiErr.Detail != "Application app-x was not found" {
		t.Errorf("unexpected error %+v", apiErr)
	}
}

func TestNewClientFromCredentialsRequiresAPIKey(t *testing.T) {
	creds, _ := vonage.NewCredentials()
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Fatal("expected error for missing API key")
	}
}
