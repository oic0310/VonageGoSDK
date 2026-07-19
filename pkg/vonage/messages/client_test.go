package messages

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// capturedRequest records what the test server received.
type capturedRequest struct {
	Method string
	Path   string
	Auth   string
	Body   []byte
}

func newTestClient(t *testing.T, status int, respBody string) (*Client, *capturedRequest, func()) {
	t.Helper()

	captured := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Method = r.Method
		captured.Path = r.URL.Path
		captured.Auth = r.Header.Get("Authorization")
		captured.Body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respBody))
	}))

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}
	jwtGen := vonage.NewJWTGenerator("test-app-id", key)

	client := NewClient(jwtGen,
		WithBaseURL(srv.URL),
		WithHTTPClient(srv.Client()),
		WithPhoneNumber("15550001111"),
	)
	return client, captured, srv.Close
}

func decodeBody(t *testing.T, body []byte) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("failed to decode captured body %q: %v", body, err)
	}
	return m
}

func TestSendWithFailoverTTLAndWebhookFields(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusAccepted, `{"message_uuid":"uuid-123"}`)
	defer done()

	failover := &SendRequest{
		From:        "15550001111",
		To:          "15550002222",
		Channel:     ChannelSMS,
		MessageType: MessageTypeText,
		Text:        "fallback text",
	}

	resp, err := client.NewMessage().
		To("15550002222").
		WhatsApp().
		Text("primary text").
		TTL(600).
		WebhookURL("https://example.com/status").
		WebhookVersion("v1").
		Failover(failover).
		Send(context.Background())
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if resp.MessageUUID != "uuid-123" {
		t.Errorf("MessageUUID = %q, want %q", resp.MessageUUID, "uuid-123")
	}

	if captured.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", captured.Method)
	}
	if captured.Path != "/v1/messages" {
		t.Errorf("path = %s, want /v1/messages", captured.Path)
	}
	if !strings.HasPrefix(captured.Auth, "Bearer ") {
		t.Errorf("Authorization header = %q, want Bearer token", captured.Auth)
	}

	body := decodeBody(t, captured.Body)
	if body["channel"] != "whatsapp" {
		t.Errorf("channel = %v, want whatsapp", body["channel"])
	}
	if body["ttl"] != float64(600) {
		t.Errorf("ttl = %v, want 600", body["ttl"])
	}
	if body["webhook_url"] != "https://example.com/status" {
		t.Errorf("webhook_url = %v", body["webhook_url"])
	}
	if body["webhook_version"] != "v1" {
		t.Errorf("webhook_version = %v, want v1", body["webhook_version"])
	}

	fo, ok := body["failover"].([]interface{})
	if !ok || len(fo) != 1 {
		t.Fatalf("failover = %v, want array of 1", body["failover"])
	}
	entry, ok := fo[0].(map[string]interface{})
	if !ok {
		t.Fatalf("failover[0] is not an object: %v", fo[0])
	}
	if entry["channel"] != "sms" {
		t.Errorf("failover[0].channel = %v, want sms", entry["channel"])
	}
	if entry["message_type"] != "text" {
		t.Errorf("failover[0].message_type = %v, want text", entry["message_type"])
	}
	if entry["text"] != "fallback text" {
		t.Errorf("failover[0].text = %v", entry["text"])
	}
	if _, hasFailover := entry["failover"]; hasFailover {
		t.Error("nested failover should be omitted when empty")
	}
}

func TestBuilderJSONShapes(t *testing.T) {
	tests := []struct {
		name  string
		build func(c *Client) *MessageBuilder
		check func(t *testing.T, body map[string]interface{})
	}{
		{
			name: "rcs custom",
			build: func(c *Client) *MessageBuilder {
				return c.NewMessage().
					To("15550002222").
					RCS().
					Custom(map[string]interface{}{
						"contentMessage": map[string]interface{}{"text": "hi"},
					})
			},
			check: func(t *testing.T, body map[string]interface{}) {
				if body["channel"] != "rcs" {
					t.Errorf("channel = %v, want rcs", body["channel"])
				}
				if body["message_type"] != "custom" {
					t.Errorf("message_type = %v, want custom", body["message_type"])
				}
				custom, ok := body["custom"].(map[string]interface{})
				if !ok {
					t.Fatalf("custom = %v, want object", body["custom"])
				}
				cm, ok := custom["contentMessage"].(map[string]interface{})
				if !ok || cm["text"] != "hi" {
					t.Errorf("custom.contentMessage = %v", custom["contentMessage"])
				}
			},
		},
		{
			name: "messenger text",
			build: func(c *Client) *MessageBuilder {
				return c.NewMessage().
					To("messenger-user-id").
					From("page-id").
					Messenger().
					Text("hello messenger")
			},
			check: func(t *testing.T, body map[string]interface{}) {
				if body["channel"] != "messenger" {
					t.Errorf("channel = %v, want messenger", body["channel"])
				}
				if body["message_type"] != "text" {
					t.Errorf("message_type = %v, want text", body["message_type"])
				}
				if body["text"] != "hello messenger" {
					t.Errorf("text = %v", body["text"])
				}
				if body["from"] != "page-id" {
					t.Errorf("from = %v, want page-id", body["from"])
				}
			},
		},
		{
			name: "whatsapp template",
			build: func(c *Client) *MessageBuilder {
				return c.NewMessage().
					To("15550002222").
					WhatsApp().
					Template("verify_code", "ja", "123456", "5")
			},
			check: func(t *testing.T, body map[string]interface{}) {
				if body["message_type"] != "template" {
					t.Errorf("message_type = %v, want template", body["message_type"])
				}
				tpl, ok := body["template"].(map[string]interface{})
				if !ok {
					t.Fatalf("template = %v, want object", body["template"])
				}
				if tpl["name"] != "verify_code" {
					t.Errorf("template.name = %v", tpl["name"])
				}
				params, ok := tpl["parameters"].([]interface{})
				if !ok || len(params) != 2 || params[0] != "123456" || params[1] != "5" {
					t.Errorf("template.parameters = %v", tpl["parameters"])
				}
				wa, ok := body["whatsapp"].(map[string]interface{})
				if !ok {
					t.Fatalf("whatsapp = %v, want object", body["whatsapp"])
				}
				if wa["policy"] != "deterministic" {
					t.Errorf("whatsapp.policy = %v, want deterministic", wa["policy"])
				}
				if wa["locale"] != "ja" {
					t.Errorf("whatsapp.locale = %v, want ja", wa["locale"])
				}
			},
		},
		{
			name: "whatsapp location",
			build: func(c *Client) *MessageBuilder {
				return c.NewMessage().
					To("15550002222").
					WhatsApp().
					Location(35.6586, 139.7454, "Tokyo Tower", "4 Chome-2-8 Shibakoen")
			},
			check: func(t *testing.T, body map[string]interface{}) {
				if body["message_type"] != "location" {
					t.Errorf("message_type = %v, want location", body["message_type"])
				}
				loc, ok := body["location"].(map[string]interface{})
				if !ok {
					t.Fatalf("location = %v, want object", body["location"])
				}
				if loc["lat"] != 35.6586 {
					t.Errorf("location.lat = %v, want 35.6586", loc["lat"])
				}
				if loc["long"] != 139.7454 {
					t.Errorf("location.long = %v, want 139.7454", loc["long"])
				}
				if loc["name"] != "Tokyo Tower" {
					t.Errorf("location.name = %v", loc["name"])
				}
				if loc["address"] != "4 Chome-2-8 Shibakoen" {
					t.Errorf("location.address = %v", loc["address"])
				}
			},
		},
		{
			name: "vcard",
			build: func(c *Client) *MessageBuilder {
				return c.NewMessage().
					To("15550002222").
					SMS().
					Vcard("https://example.com/contact.vcf")
			},
			check: func(t *testing.T, body map[string]interface{}) {
				if body["message_type"] != "vcard" {
					t.Errorf("message_type = %v, want vcard", body["message_type"])
				}
				vc, ok := body["vcard"].(map[string]interface{})
				if !ok || vc["url"] != "https://example.com/contact.vcf" {
					t.Errorf("vcard = %v", body["vcard"])
				}
			},
		},
		{
			name: "whatsapp sticker",
			build: func(c *Client) *MessageBuilder {
				return c.NewMessage().
					To("15550002222").
					WhatsApp().
					Sticker("https://example.com/sticker.webp")
			},
			check: func(t *testing.T, body map[string]interface{}) {
				if body["message_type"] != "sticker" {
					t.Errorf("message_type = %v, want sticker", body["message_type"])
				}
				st, ok := body["sticker"].(map[string]interface{})
				if !ok || st["url"] != "https://example.com/sticker.webp" {
					t.Errorf("sticker = %v", body["sticker"])
				}
				if _, hasID := st["id"]; hasID {
					t.Error("sticker.id should be omitted when URL is set")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured, done := newTestClient(t, http.StatusAccepted, `{"message_uuid":"uuid-xyz"}`)
			defer done()

			if _, err := tt.build(client).Send(context.Background()); err != nil {
				t.Fatalf("Send returned error: %v", err)
			}
			tt.check(t, decodeBody(t, captured.Body))
		})
	}
}

func TestSendOptionsSerialization(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusAccepted, `{"message_uuid":"uuid-1"}`)
	defer done()

	_, err := client.SendSMS(context.Background(), "15550002222", "hello",
		WithClientRef("ref-1"),
		WithWebhookURL("https://example.com/hooks"),
		WithWebhookVersion("v0.1"),
		WithTTL(90),
		WithFailover(&SendRequest{
			To:          "15550002222",
			Channel:     ChannelViber,
			MessageType: MessageTypeText,
			Text:        "viber fallback",
		}),
	)
	if err != nil {
		t.Fatalf("SendSMS returned error: %v", err)
	}

	body := decodeBody(t, captured.Body)
	if body["client_ref"] != "ref-1" {
		t.Errorf("client_ref = %v", body["client_ref"])
	}
	if body["webhook_version"] != "v0.1" {
		t.Errorf("webhook_version = %v", body["webhook_version"])
	}
	if body["ttl"] != float64(90) {
		t.Errorf("ttl = %v, want 90", body["ttl"])
	}
	if fo, ok := body["failover"].([]interface{}); !ok || len(fo) != 1 {
		t.Errorf("failover = %v, want array of 1", body["failover"])
	}
}

func TestMarkAsRead(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusAccepted, "")
	defer done()

	if err := client.MarkAsRead(context.Background(), "msg-uuid-1"); err != nil {
		t.Fatalf("MarkAsRead returned error: %v", err)
	}

	if captured.Method != http.MethodPatch {
		t.Errorf("method = %s, want PATCH", captured.Method)
	}
	if captured.Path != "/v1/messages/msg-uuid-1" {
		t.Errorf("path = %s, want /v1/messages/msg-uuid-1", captured.Path)
	}
	if !strings.HasPrefix(captured.Auth, "Bearer ") {
		t.Errorf("Authorization header = %q, want Bearer token", captured.Auth)
	}
	body := decodeBody(t, captured.Body)
	if body["status"] != "read" {
		t.Errorf("status = %v, want read", body["status"])
	}
}

func TestRevokeMessage(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusNoContent, "")
	defer done()

	if err := client.RevokeMessage(context.Background(), "msg-uuid-2"); err != nil {
		t.Fatalf("RevokeMessage returned error: %v", err)
	}

	if captured.Method != http.MethodPatch {
		t.Errorf("method = %s, want PATCH", captured.Method)
	}
	if captured.Path != "/v1/messages/msg-uuid-2" {
		t.Errorf("path = %s, want /v1/messages/msg-uuid-2", captured.Path)
	}
	body := decodeBody(t, captured.Body)
	if body["status"] != "revoked" {
		t.Errorf("status = %v, want revoked", body["status"])
	}
}

func TestUpdateMessageStatusError(t *testing.T) {
	client, _, done := newTestClient(t, http.StatusNotFound, `{"title":"Not Found"}`)
	defer done()

	err := client.MarkAsRead(context.Background(), "missing-uuid")
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
}
