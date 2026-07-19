package application

// Webhook is a webhook endpoint definition.
type Webhook struct {
	Address    string `json:"address"`
	HTTPMethod string `json:"http_method,omitempty"`
}

// VoiceWebhooks holds the voice capability webhooks.
type VoiceWebhooks struct {
	AnswerURL         *Webhook `json:"answer_url,omitempty"`
	FallbackAnswerURL *Webhook `json:"fallback_answer_url,omitempty"`
	EventURL          *Webhook `json:"event_url,omitempty"`
}

// VoiceCapability configures the voice capability.
type VoiceCapability struct {
	Webhooks        *VoiceWebhooks `json:"webhooks,omitempty"`
	SignedCallbacks *bool          `json:"signed_callbacks,omitempty"`
	PaymentEnabled  *bool          `json:"payment_enabled,omitempty"`
}

// MessagesWebhooks holds the messages capability webhooks.
type MessagesWebhooks struct {
	InboundURL *Webhook `json:"inbound_url,omitempty"`
	StatusURL  *Webhook `json:"status_url,omitempty"`
}

// MessagesCapability configures the messages capability.
type MessagesCapability struct {
	Webhooks *MessagesWebhooks `json:"webhooks,omitempty"`
	Version  string            `json:"version,omitempty"`
}

// RTCWebhooks holds the rtc capability webhooks.
type RTCWebhooks struct {
	EventURL *Webhook `json:"event_url,omitempty"`
}

// RTCCapability configures the rtc capability.
type RTCCapability struct {
	Webhooks *RTCWebhooks `json:"webhooks,omitempty"`
}

// VerifyWebhooks holds the verify capability webhooks.
type VerifyWebhooks struct {
	StatusURL *Webhook `json:"status_url,omitempty"`
}

// VerifyCapability configures the verify capability.
type VerifyCapability struct {
	Webhooks *VerifyWebhooks `json:"webhooks,omitempty"`
}

// VideoCapability configures the video capability.
type VideoCapability struct{}

// VBCCapability configures the vbc capability.
type VBCCapability struct{}

// Capabilities groups the capabilities of an application.
type Capabilities struct {
	Voice    *VoiceCapability    `json:"voice,omitempty"`
	Messages *MessagesCapability `json:"messages,omitempty"`
	RTC      *RTCCapability      `json:"rtc,omitempty"`
	Verify   *VerifyCapability   `json:"verify,omitempty"`
	Video    *VideoCapability    `json:"video,omitempty"`
	VBC      *VBCCapability      `json:"vbc,omitempty"`
}

// Keys holds the application key pair. PrivateKey is only returned on
// creation (or when a public key is uploaded).
type Keys struct {
	PublicKey  string `json:"public_key,omitempty"`
	PrivateKey string `json:"private_key,omitempty"`
}

// Privacy holds the application privacy settings.
type Privacy struct {
	ImproveAI bool `json:"improve_ai"`
}

// Application is a Vonage application. The same type is used as the request
// body for Create and Update.
type Application struct {
	ID           string        `json:"id,omitempty"`
	Name         string        `json:"name"`
	Keys         *Keys         `json:"keys,omitempty"`
	Privacy      *Privacy      `json:"privacy,omitempty"`
	Capabilities *Capabilities `json:"capabilities,omitempty"`
}

// ListOptions controls application list paging.
type ListOptions struct {
	// PageSize is the number of applications per page (default 100).
	PageSize int
	// Page is the 1-based page to return.
	Page int
}

// ListResponse is the response of the application listing endpoint.
type ListResponse struct {
	PageSize   int `json:"page_size"`
	Page       int `json:"page"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
	Embedded   struct {
		Applications []Application `json:"applications"`
	} `json:"_embedded"`
}

// Applications returns the applications of the current page.
func (r *ListResponse) Applications() []Application {
	return r.Embedded.Applications
}
