package users

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

func testCreds(t *testing.T) *vonage.Credentials {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	creds, err := vonage.NewCredentials(
		vonage.WithApplication("app-id", ""),
		vonage.WithPrivateKey(key),
	)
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

func checkBearer(t *testing.T, r *http.Request) {
	t.Helper()
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") || len(auth) < 20 {
		t.Errorf("expected Bearer JWT, got %q", auth)
	}
}

const userJSON = `{
	"id": "USR-1",
	"name": "alice",
	"display_name": "Alice",
	"image_url": "https://example.com/alice.png",
	"properties": {"custom_data": {"role": "admin"}},
	"channels": {
		"pstn": [{"number": "819012345678"}],
		"sip": [{"uri": "sip:alice@example.com", "username": "alice", "password": "pw"}],
		"websocket": [{"uri": "wss://example.com/ws", "content-type": "audio/l16;rate=16000", "headers": {"x-token": "abc"}}],
		"sms": [{"number": "819012345678"}],
		"messenger": [{"id": "12345"}]
	}
}`

func TestList(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBearer(t, r)
		if r.URL.Path != "/v1/users" || r.Method != http.MethodGet {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("page_size") != "10" || q.Get("order") != "asc" || q.Get("name") != "alice" {
			t.Errorf("unexpected query: %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"page_size":10,"_embedded":{"users":[` + userJSON + `]},"_links":{"self":{"href":"https://api.nexmo.com/v1/users?page_size=10"}}}`))
	}))

	resp, err := c.List(context.Background(), &ListOptions{PageSize: 10, Order: "asc", Name: "alice"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(resp.Users()) != 1 {
		t.Fatalf("unexpected users %+v", resp.Users())
	}
	u := resp.Users()[0]
	if u.ID != "USR-1" || u.DisplayName != "Alice" {
		t.Errorf("unexpected user %+v", u)
	}
	if u.Channels == nil || len(u.Channels.SIP) != 1 || u.Channels.SIP[0].URI != "sip:alice@example.com" {
		t.Errorf("unexpected channels %+v", u.Channels)
	}
	if u.Properties == nil || u.Properties.CustomData["role"] != "admin" {
		t.Errorf("unexpected properties %+v", u.Properties)
	}
	if got := resp.NextCursor(); got != "" {
		t.Errorf("NextCursor = %q, want empty", got)
	}
}

func TestListAllFollowsCursors(t *testing.T) {
	var srv *httptest.Server
	pageCalls := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBearer(t, r)
		pageCalls++
		cursor := r.URL.Query().Get("cursor")
		w.Header().Set("Content-Type", "application/json")
		switch cursor {
		case "":
			fmt.Fprintf(w, `{"page_size":1,"_embedded":{"users":[{"id":"USR-1","name":"u1"}]},"_links":{"next":{"href":"%s/v1/users?page_size=1&cursor=c2"}}}`, srv.URL)
		case "c2":
			fmt.Fprintf(w, `{"page_size":1,"_embedded":{"users":[{"id":"USR-2","name":"u2"}]},"_links":{"next":{"href":"%s/v1/users?page_size=1&cursor=c3"}}}`, srv.URL)
		case "c3":
			fmt.Fprint(w, `{"page_size":1,"_embedded":{"users":[{"id":"USR-3","name":"u3"}]},"_links":{"self":{"href":"x"}}}`)
		default:
			t.Errorf("unexpected cursor %q", cursor)
		}
	})
	c, s := newTestClient(t, handler)
	srv = s

	users, err := c.ListAll(context.Background(), &ListOptions{PageSize: 1})
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if pageCalls != 3 || len(users) != 3 {
		t.Fatalf("pageCalls = %d, len(users) = %d", pageCalls, len(users))
	}
	if users[0].ID != "USR-1" || users[2].ID != "USR-3" {
		t.Errorf("unexpected users %+v", users)
	}
}

func TestCreateGetUpdateDelete(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBearer(t, r)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/users":
			var body User
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Name != "alice" || body.Channels == nil || len(body.Channels.PSTN) != 1 {
				t.Errorf("unexpected body %+v", body)
			}
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(userJSON))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/USR-1":
			w.Write([]byte(userJSON))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/users/USR-1":
			var body User
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.DisplayName != "Alice B" {
				t.Errorf("display_name = %q", body.DisplayName)
			}
			w.Write([]byte(`{"id":"USR-1","name":"alice","display_name":"Alice B"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/users/USR-1":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	ctx := context.Background()

	created, err := c.Create(ctx, &User{
		Name: "alice",
		Channels: &Channels{
			PSTN: []PSTNChannel{{Number: "819012345678"}},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != "USR-1" {
		t.Errorf("created.ID = %q", created.ID)
	}

	got, err := c.Get(ctx, "USR-1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Name != "alice" {
		t.Errorf("got.Name = %q", got.Name)
	}

	updated, err := c.Update(ctx, "USR-1", &User{DisplayName: "Alice B"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.DisplayName != "Alice B" {
		t.Errorf("updated.DisplayName = %q", updated.DisplayName)
	}

	if err := c.Delete(ctx, "USR-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestGetErrorMapping(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"type":"https://developer.vonage.com/api-errors#not-found","title":"Not found.","detail":"User does not exist"}`))
	}))

	_, err := c.Get(context.Background(), "USR-missing")
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %T", err)
	}
	if !apiErr.IsNotFound() || apiErr.Detail != "User does not exist" {
		t.Errorf("unexpected error %+v", apiErr)
	}
}

func TestNewClientFromCredentialsRequiresApplication(t *testing.T) {
	creds, _ := vonage.NewCredentials(vonage.WithAPIKey("k", "s"))
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Fatal("expected error for missing application credentials")
	}
}
