package vonage

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAPIClientAuthBasic(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	creds, _ := NewCredentials(WithAPIKey("key", "secret"))
	c := NewAPIClient(creds)

	var out struct {
		OK bool `json:"ok"`
	}
	err := c.Do(context.Background(), &RequestSpec{
		Method: "GET", URL: srv.URL + "/test", Auth: AuthBasic, Out: &out,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("key:secret"))
	if gotAuth != want {
		t.Errorf("auth header = %q, want %q", gotAuth, want)
	}
	if !out.OK {
		t.Error("response not decoded")
	}
}

func TestAPIClientAuthKeyParamsQuery(t *testing.T) {
	var gotQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	creds, _ := NewCredentials(WithAPIKey("key", "secret"))
	c := NewAPIClient(creds)
	err := c.Do(context.Background(), &RequestSpec{
		Method: "GET", URL: srv.URL + "/test", Auth: AuthKeyParams,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotQuery.Get("api_key") != "key" || gotQuery.Get("api_secret") != "secret" {
		t.Errorf("api_key/api_secret not in query: %v", gotQuery)
	}
}

func TestAPIClientAuthKeyParamsForm(t *testing.T) {
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		gotForm = r.PostForm
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	creds, _ := NewCredentials(WithAPIKey("key", "secret"))
	c := NewAPIClient(creds)
	form := url.Values{"to": {"819012345678"}}
	err := c.Do(context.Background(), &RequestSpec{
		Method: "POST", URL: srv.URL + "/sms/json", Auth: AuthKeyParams, FormBody: form,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotForm.Get("api_key") != "key" || gotForm.Get("api_secret") != "secret" || gotForm.Get("to") != "819012345678" {
		t.Errorf("form fields missing: %v", gotForm)
	}
}

func TestAPIClientErrorParsing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"type":"https://developer.vonage.com/errors#unauthorized","title":"Unauthorized","detail":"Invalid credentials"}`))
	}))
	defer srv.Close()

	c := NewAPIClient(nil)
	err := c.Do(context.Background(), &RequestSpec{Method: "GET", URL: srv.URL, Auth: AuthNone})
	apiErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T: %v", err, err)
	}
	if !apiErr.IsUnauthorized() || apiErr.Title != "Unauthorized" || apiErr.Detail != "Invalid credentials" {
		t.Errorf("error not parsed: %+v", apiErr)
	}
	if !strings.Contains(apiErr.Error(), "Invalid credentials") {
		t.Errorf("Error() missing detail: %s", apiErr.Error())
	}
}

func TestParseAPIErrorNonJSON(t *testing.T) {
	e := ParseAPIError(500, []byte("Internal Server Error"))
	if e.StatusCode != 500 || e.Raw != "Internal Server Error" {
		t.Errorf("unexpected: %+v", e)
	}
}
