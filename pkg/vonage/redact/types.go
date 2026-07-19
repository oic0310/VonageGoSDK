package redact

// Product identifies the Vonage product the transaction belongs to.
type Product string

const (
	ProductSMS           Product = "sms"
	ProductVoice         Product = "voice"
	ProductNumberInsight Product = "number-insight"
	ProductVerify        Product = "verify"
	ProductVerifySDK     Product = "verify-sdk"
	ProductMessages      Product = "messages"
	ProductWorkflow      Product = "workflow"
)

// Type is the message direction (sms and messages products only).
type Type string

const (
	TypeInbound  Type = "inbound"
	TypeOutbound Type = "outbound"
)

// TransactionOptions holds optional parameters for RedactTransaction.
type TransactionOptions struct {
	// Type is the message direction. Required for the sms and messages
	// products, ignored otherwise.
	Type Type
}

// transactionRequest is the wire format of the redact transaction request.
type transactionRequest struct {
	ID      string  `json:"id"`
	Product Product `json:"product"`
	Type    Type    `json:"type,omitempty"`
}
