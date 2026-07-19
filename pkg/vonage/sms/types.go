package sms

import "fmt"

// MessageType is the SMS message type ("type" form field).
type MessageType string

// Supported message types.
const (
	MessageTypeText    MessageType = "text"
	MessageTypeUnicode MessageType = "unicode"
	MessageTypeBinary  MessageType = "binary"
)

// SendRequest describes an outbound SMS.
type SendRequest struct {
	// From is the sender ID (alphanumeric or phone number). Required.
	From string
	// To is the destination phone number in E.164 format. Required.
	To string
	// Text is the message body (for text/unicode messages).
	Text string
	// Type is the message type. Defaults to "text" server-side.
	Type MessageType
	// StatusReportReq requests a delivery receipt when true.
	StatusReportReq bool
	// ClientRef is an optional client reference (up to 100 characters).
	ClientRef string
	// TTL is the message lifespan in milliseconds.
	TTL int
	// Callback overrides the account delivery-receipt webhook URL.
	Callback string
	// MessageClass is the optional data coding message class (0-3).
	MessageClass *int
	// UDH is the hex encoded user data header (binary messages).
	UDH string
	// Body is the hex encoded binary message body (binary messages).
	Body string
}

// SendOption mutates a SendRequest built by SendSMS.
type SendOption func(*SendRequest)

// WithType sets the message type.
func WithType(t MessageType) SendOption {
	return func(r *SendRequest) { r.Type = t }
}

// WithStatusReport requests (or disables) a delivery receipt.
func WithStatusReport(enabled bool) SendOption {
	return func(r *SendRequest) { r.StatusReportReq = enabled }
}

// WithClientRef sets the client reference.
func WithClientRef(ref string) SendOption {
	return func(r *SendRequest) { r.ClientRef = ref }
}

// WithTTL sets the message lifespan in milliseconds.
func WithTTL(ttl int) SendOption {
	return func(r *SendRequest) { r.TTL = ttl }
}

// WithCallback overrides the delivery-receipt webhook URL.
func WithCallback(url string) SendOption {
	return func(r *SendRequest) { r.Callback = url }
}

// WithMessageClass sets the data coding message class (0-3).
func WithMessageClass(class int) SendOption {
	return func(r *SendRequest) { r.MessageClass = &class }
}

// Response is the /sms/json response body.
type Response struct {
	MessageCount string    `json:"message-count"`
	Messages     []Message `json:"messages"`
}

// Message is a per-part result inside a Response.
type Message struct {
	To               string `json:"to"`
	MessageID        string `json:"message-id"`
	Status           string `json:"status"`
	RemainingBalance string `json:"remaining-balance"`
	MessagePrice     string `json:"message-price"`
	Network          string `json:"network"`
	ClientRef        string `json:"client-ref"`
	AccountRef       string `json:"account-ref"`
	ErrorText        string `json:"error-text"`
}

// StatusOK is the per-message status value indicating success.
const StatusOK = "0"

// IsSuccess reports whether the message part was accepted.
func (m *Message) IsSuccess() bool { return m.Status == StatusOK }

// IsSuccess reports whether every message part was accepted.
func (r *Response) IsSuccess() bool {
	if len(r.Messages) == 0 {
		return false
	}
	for i := range r.Messages {
		if !r.Messages[i].IsSuccess() {
			return false
		}
	}
	return true
}

// statusDescriptions maps legacy SMS API error status codes to descriptions.
var statusDescriptions = map[string]string{
	"1":  "throttled",
	"2":  "missing required parameters",
	"3":  "invalid parameters",
	"4":  "invalid credentials",
	"5":  "internal error",
	"6":  "invalid message",
	"7":  "number barred",
	"8":  "partner account barred",
	"9":  "partner quota violation",
	"10": "too many existing binds",
	"11": "account not enabled for HTTP APIs",
	"12": "message too long",
	"14": "invalid signature",
	"15": "invalid sender address",
	"22": "invalid network code",
	"23": "invalid callback url",
	"29": "non-whitelisted destination",
	"32": "signature and API secret disallowed",
	"33": "number de-activated",
}

// StatusDescription returns a human readable description for a per-message
// error status code, or "unknown error" when the code is not recognised.
func StatusDescription(status string) string {
	if d, ok := statusDescriptions[status]; ok {
		return d
	}
	return "unknown error"
}

// MessageError describes a rejected message part (status != "0").
type MessageError struct {
	// Index is the position of the failed part in Response.Messages.
	Index int
	// To is the destination of the failed part.
	To string
	// Status is the error status code returned by the API.
	Status string
	// ErrorText is the error text returned by the API (may be empty).
	ErrorText string
}

// Error implements the error interface.
func (e *MessageError) Error() string {
	text := e.ErrorText
	if text == "" {
		text = StatusDescription(e.Status)
	}
	return fmt.Sprintf("sms: message %d to %s failed with status %s: %s",
		e.Index, e.To, e.Status, text)
}
