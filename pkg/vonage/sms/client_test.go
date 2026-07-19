package sms

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

func testCredentials(t *testing.T) *vonage.Credentials {
	t.Helper()
	creds, err := vonage.NewCredentials(vonage.WithAPIKey("test-key", "test-secret"))
	if err != nil {
		t.Fatalf("NewCredentials: %v", err)
	}
	return creds
}

func TestSendSMSSuccess(t *testing.T) {
	var gotForm url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/sms/json" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("unexpected content type: %s", ct)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message-count": "1",
			"messages": []map[string]string{{
				"to":                "819012345678",
				"message-id":        "0A0000000123ABCD1",
				"status":            "0",
				"remaining-balance": "3.14159265",
				"message-price":     "0.03330000",
				"network":           "44000",
			}},
		})
	}))
	defer server.Close()

	client, err := NewClientFromCredentials(testCredentials(t), WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("NewClientFromCredentials: %v", err)
	}

	resp, err := client.SendSMS(context.Background(), "Acme", "819012345678", "hello world",
		WithType(MessageTypeUnicode), WithClientRef("ref-1"), WithTTL(90000))
	if err != nil {
		t.Fatalf("SendSMS: %v", err)
	}
	if !resp.IsSuccess() {
		t.Errorf("expected success response, got %+v", resp)
	}
	if resp.Messages[0].MessageID != "0A0000000123ABCD1" {
		t.Errorf("unexpected message id: %s", resp.Messages[0].MessageID)
	}

	want := map[string]string{
		"from":       "Acme",
		"to":         "819012345678",
		"text":       "hello world",
		"type":       "unicode",
		"client-ref": "ref-1",
		"ttl":        "90000",
		"api_key":    "test-key",
		"api_secret": "test-secret",
	}
	for k, v := range want {
		if got := gotForm.Get(k); got != v {
			t.Errorf("form[%q] = %q, want %q", k, got, v)
		}
	}
}

func TestSendSMSErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message-count": "1",
			"messages": []map[string]string{{
				"to":         "819012345678",
				"status":     "4",
				"error-text": "Bad Credentials",
			}},
		})
	}))
	defer server.Close()

	client, err := NewClientFromCredentials(testCredentials(t), WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("NewClientFromCredentials: %v", err)
	}

	resp, err := client.SendSMS(context.Background(), "Acme", "819012345678", "hello")
	if err == nil {
		t.Fatal("expected error for status 4")
	}
	var msgErr *MessageError
	if !errors.As(err, &msgErr) {
		t.Fatalf("expected *MessageError, got %T: %v", err, err)
	}
	if msgErr.Status != "4" || msgErr.ErrorText != "Bad Credentials" {
		t.Errorf("unexpected error fields: %+v", msgErr)
	}
	if !strings.Contains(msgErr.Error(), "Bad Credentials") {
		t.Errorf("error string missing text: %s", msgErr.Error())
	}
	if resp == nil || resp.IsSuccess() {
		t.Errorf("expected non-success response alongside error, got %+v", resp)
	}
}

func TestSendSMSSigned(t *testing.T) {
	const secret = "sig-secret"
	var gotForm url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message-count": "1",
			"messages":      []map[string]string{{"to": "819012345678", "status": "0"}},
		})
	}))
	defer server.Close()

	client, err := NewClientFromCredentials(testCredentials(t),
		WithBaseURL(server.URL),
		WithSignatureSecret(secret, SignatureHMACSHA256))
	if err != nil {
		t.Fatalf("NewClientFromCredentials: %v", err)
	}

	if _, err := client.SendSMS(context.Background(), "Acme", "819012345678", "hi"); err != nil {
		t.Fatalf("SendSMS: %v", err)
	}

	if gotForm.Get("api_secret") != "" {
		t.Error("api_secret must not be sent for signed requests")
	}
	if gotForm.Get("api_key") != "test-key" {
		t.Errorf("api_key = %q", gotForm.Get("api_key"))
	}
	if gotForm.Get("timestamp") == "" {
		t.Error("timestamp missing from signed request")
	}
	if gotForm.Get("sig") == "" {
		t.Fatal("sig missing from signed request")
	}
	if !VerifySignature(gotForm, secret, SignatureHMACSHA256) {
		t.Error("server-side signature verification failed")
	}
}

// TestGenerateSignatureKnownAnswers computes the expected digests
// independently in the test and compares them with GenerateSignature.
func TestGenerateSignatureKnownAnswers(t *testing.T) {
	params := url.Values{}
	params.Set("api_key", "test-key")
	params.Set("from", "Acme")
	params.Set("to", "819012345678")
	params.Set("text", "hello world")
	params.Set("timestamp", "1461605396")
	params.Set("sig", "should-be-ignored")

	// Sorted concatenation excluding "sig".
	base := "&api_key=test-key&from=Acme&text=hello world&timestamp=1461605396&to=819012345678"
	const secret = "my-secret"

	md5hashSum := md5.Sum([]byte(base + secret))
	wantMD5Hash := hex.EncodeToString(md5hashSum[:])

	hm := hmac.New(md5.New, []byte(secret))
	hm.Write([]byte(base))
	wantHMACMD5 := strings.ToUpper(hex.EncodeToString(hm.Sum(nil)))

	h256 := hmac.New(sha256.New, []byte(secret))
	h256.Write([]byte(base))
	wantHMACSHA256 := strings.ToUpper(hex.EncodeToString(h256.Sum(nil)))

	h512 := hmac.New(sha512.New, []byte(secret))
	h512.Write([]byte(base))
	wantHMACSHA512 := strings.ToUpper(hex.EncodeToString(h512.Sum(nil)))

	tests := []struct {
		method SignatureMethod
		want   string
	}{
		{SignatureMD5Hash, wantMD5Hash},
		{SignatureHMACMD5, wantHMACMD5},
		{SignatureHMACSHA256, wantHMACSHA256},
		{SignatureHMACSHA512, wantHMACSHA512},
	}
	for _, tt := range tests {
		if got := GenerateSignature(params, secret, tt.method); got != tt.want {
			t.Errorf("GenerateSignature(%s) = %s, want %s", tt.method, got, tt.want)
		}
	}
}

func TestGenerateSignatureEscapesDelimiters(t *testing.T) {
	params := url.Values{}
	params.Set("text", "a&b=c")
	params.Set("api_key", "k")

	base := "&api_key=k&text=a_b_c"
	const secret = "s3cret"
	sum := md5.Sum([]byte(base + secret))
	want := hex.EncodeToString(sum[:])
	if got := GenerateSignature(params, secret, SignatureMD5Hash); got != want {
		t.Errorf("GenerateSignature = %s, want %s", got, want)
	}
}

func TestVerifySignature(t *testing.T) {
	const secret = "verify-secret"
	params := url.Values{}
	params.Set("api_key", "k")
	params.Set("to", "819012345678")
	params.Set("timestamp", "1700000000")

	for _, method := range []SignatureMethod{
		SignatureMD5Hash, SignatureHMACMD5, SignatureHMACSHA1,
		SignatureHMACSHA256, SignatureHMACSHA512,
	} {
		p := url.Values{}
		for k, v := range params {
			p[k] = append([]string(nil), v...)
		}
		p.Set("sig", GenerateSignature(p, secret, method))
		if !VerifySignature(p, secret, method) {
			t.Errorf("%s: valid signature rejected", method)
		}

		// Case-insensitive comparison.
		p.Set("sig", strings.ToLower(p.Get("sig")))
		if !VerifySignature(p, secret, method) {
			t.Errorf("%s: lowercase signature rejected", method)
		}

		p.Set("sig", "deadbeef")
		if VerifySignature(p, secret, method) {
			t.Errorf("%s: invalid signature accepted", method)
		}

		p.Del("sig")
		if VerifySignature(p, secret, method) {
			t.Errorf("%s: missing signature accepted", method)
		}
	}

	// Wrong secret must fail.
	p := url.Values{}
	p.Set("api_key", "k")
	p.Set("sig", GenerateSignature(p, secret, SignatureMD5Hash))
	if VerifySignature(p, "other-secret", SignatureMD5Hash) {
		t.Error("signature accepted with wrong secret")
	}
}

func TestNewClientFromCredentialsValidation(t *testing.T) {
	if _, err := NewClientFromCredentials(nil); err == nil {
		t.Error("expected error for nil credentials")
	}

	creds, _ := vonage.NewCredentials()
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Error("expected error for missing api key")
	}

	// API key without secret is fine when a signature secret is configured.
	keyOnly, _ := vonage.NewCredentials(vonage.WithAPIKey("k", ""))
	if _, err := NewClientFromCredentials(keyOnly, WithSignatureSecret("s", SignatureMD5Hash)); err != nil {
		t.Errorf("unexpected error with signature secret: %v", err)
	}
	if _, err := NewClientFromCredentials(keyOnly); err == nil {
		t.Error("expected error for missing api secret without signature secret")
	}
}
