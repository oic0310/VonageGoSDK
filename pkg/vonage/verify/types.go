package verify

// WorkflowID identifies a Verify v1 workflow (the sequence of SMS/TTS
// delivery attempts).
type WorkflowID int

// Verify v1 workflow IDs.
const (
	// WorkflowSMSTTSTTS is SMS -> TTS -> TTS (the API default).
	WorkflowSMSTTSTTS WorkflowID = 1
	// WorkflowSMSSMSTTS is SMS -> SMS -> TTS.
	WorkflowSMSSMSTTS WorkflowID = 2
	// WorkflowTTSTTSTTS is TTS -> TTS -> TTS.
	WorkflowTTSTTSTTS WorkflowID = 3
	// WorkflowSMSSMS is SMS -> SMS.
	WorkflowSMSSMS WorkflowID = 4
	// WorkflowSMSTTS is SMS -> TTS.
	WorkflowSMSTTS WorkflowID = 5
	// WorkflowSMS is a single SMS.
	WorkflowSMS WorkflowID = 6
	// WorkflowTTS is a single TTS call.
	WorkflowTTS WorkflowID = 7
)

// V2Channel is a delivery channel for a Verify v2 workflow step.
type V2Channel string

// Verify v2 workflow channels.
const (
	V2ChannelSMS        V2Channel = "sms"
	V2ChannelWhatsApp   V2Channel = "whatsapp"
	V2ChannelVoice      V2Channel = "voice"
	V2ChannelEmail      V2Channel = "email"
	V2ChannelSilentAuth V2Channel = "silent_auth"
)

// Verify v1 control commands.
const (
	CommandCancel           = "cancel"
	CommandTriggerNextEvent = "trigger_next_event"
)

// Selected Verify v1 status codes ("0" means success).
const (
	V1StatusSuccess   = "0"
	V1StatusWrongCode = "16"
)

// StartOptions customises a verification start request. All fields are
// optional; zero values fall back to client-level defaults (WithBrand,
// WithLocale, WithCodeLength) or API defaults.
type StartOptions struct {
	// Brand is the name shown to the user in the verification message.
	// Overrides the client-level WithBrand default.
	Brand string
	// CodeLength is the number of digits in the verification code (4-10).
	CodeLength int
	// Locale selects the message language (e.g. "ja-jp").
	Locale string
	// PINExpiry is the code validity in seconds (v1 only).
	PINExpiry int
	// WorkflowID selects the v1 delivery workflow (v1 only).
	WorkflowID WorkflowID
	// V2Channels lists the v2 fallback channels in order. When non-empty,
	// StartVerification uses Verify v2.
	V2Channels []V2Channel
	// ChannelTimeout is the number of seconds before moving to the next
	// channel/event (v2 channel_timeout, v1 next_event_wait).
	ChannelTimeout int
	// ClientRef is an arbitrary reference echoed in callbacks (v2 only).
	ClientRef string
	// From is the sender ID/number used for sms, whatsapp and email
	// workflow steps (v2 only).
	From string
}

// StartResult is the unified result of starting a verification.
type StartResult struct {
	// RequestID identifies the verification request for later check/cancel.
	RequestID string
	// Status is the raw API status ("0" for v1 success, "pending" for v2).
	Status string
	// Channel is the first delivery channel (v2 only).
	Channel string
	// CheckURL is the silent-auth check URL, when returned (v2 only).
	CheckURL string
	// Version is the Verify API version used (1 or 2).
	Version int
}

// CheckResult is the unified result of checking a verification code.
type CheckResult struct {
	// Verified reports whether the code was accepted.
	Verified bool
	// Status is the raw API status ("0" for v1, "completed"/"failed" for v2).
	Status string
	// Version is the Verify API version used (1 or 2).
	Version int
	// Price, Currency and EstimatedPriceMessagesSent are v1-only billing
	// details.
	Price                      string
	Currency                   string
	EstimatedPriceMessagesSent string
}

// ========================================
// Verify v2 wire types
// ========================================

// V2WorkflowStep is a single step in a Verify v2 workflow.
type V2WorkflowStep struct {
	Channel     V2Channel `json:"channel"`
	To          string    `json:"to"`
	From        string    `json:"from,omitempty"`
	EntityID    string    `json:"entity_id,omitempty"`
	ContentID   string    `json:"content_id,omitempty"`
	RedirectURL string    `json:"redirect_url,omitempty"`
	Sandbox     bool      `json:"sandbox,omitempty"`
}

// StartV2Request is the POST /v2/verify request body.
type StartV2Request struct {
	Brand          string           `json:"brand"`
	Workflow       []V2WorkflowStep `json:"workflow"`
	Locale         string           `json:"locale,omitempty"`
	ChannelTimeout int              `json:"channel_timeout,omitempty"`
	ClientRef      string           `json:"client_ref,omitempty"`
	CodeLength     int              `json:"code_length,omitempty"`
	Code           string           `json:"code,omitempty"`
}

// StartV2Response is the POST /v2/verify response body.
type StartV2Response struct {
	RequestID string `json:"request_id"`
	CheckURL  string `json:"check_url,omitempty"`
}

// CheckV2Response is the POST /v2/verify/{request_id} response body.
type CheckV2Response struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
}

// ========================================
// Verify v1 (legacy) wire types
// ========================================

// StartV1Response is the POST /verify/json response body.
type StartV1Response struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
	ErrorText string `json:"error_text,omitempty"`
}

// CheckV1Response is the POST /verify/check/json response body.
type CheckV1Response struct {
	RequestID                  string `json:"request_id"`
	Status                     string `json:"status"`
	ErrorText                  string `json:"error_text,omitempty"`
	Price                      string `json:"price,omitempty"`
	Currency                   string `json:"currency,omitempty"`
	EstimatedPriceMessagesSent string `json:"estimated_price_messages_sent,omitempty"`
}

// ControlV1Response is the POST /verify/control/json response body.
type ControlV1Response struct {
	Status    string `json:"status"`
	Command   string `json:"command"`
	ErrorText string `json:"error_text,omitempty"`
}

// SearchV1Check is a single code check attempt in a v1 search result.
type SearchV1Check struct {
	DateReceived string `json:"date_received"`
	Code         string `json:"code"`
	Status       string `json:"status"`
	IPAddress    string `json:"ip_address"`
}

// SearchV1Response is the GET /verify/search/json response body.
type SearchV1Response struct {
	RequestID      string          `json:"request_id"`
	AccountID      string          `json:"account_id"`
	Status         string          `json:"status"`
	Number         string          `json:"number"`
	Price          string          `json:"price"`
	Currency       string          `json:"currency"`
	SenderID       string          `json:"sender_id"`
	DateSubmitted  string          `json:"date_submitted"`
	DateFinalized  string          `json:"date_finalized"`
	FirstEventDate string          `json:"first_event_date"`
	LastEventDate  string          `json:"last_event_date"`
	Checks         []SearchV1Check `json:"checks"`
	ErrorText      string          `json:"error_text,omitempty"`
}

// ========================================
// Verify v2 template types
// ========================================

// FragmentChannel is the delivery channel of a template fragment.
type FragmentChannel string

// Template fragment channels.
const (
	FragmentChannelSMS   FragmentChannel = "sms"
	FragmentChannelVoice FragmentChannel = "voice"
)

// Template is a Verify v2 message template.
type Template struct {
	TemplateID string `json:"template_id"`
	Name       string `json:"name"`
	IsDefault  bool   `json:"is_default"`
}

// TemplateUpdate is the PATCH /v2/verify/templates/{template_id} body.
// Nil/zero fields are omitted.
type TemplateUpdate struct {
	Name      string `json:"name,omitempty"`
	IsDefault *bool  `json:"is_default,omitempty"`
}

// TemplateList is a paginated list of templates.
type TemplateList struct {
	PageSize   int `json:"page_size"`
	Page       int `json:"page"`
	TotalPages int `json:"total_pages"`
	TotalItems int `json:"total_items"`
	Embedded   struct {
		Templates []Template `json:"templates"`
	} `json:"_embedded"`
}

// TemplateFragment is a channel/locale-specific text of a template.
type TemplateFragment struct {
	TemplateFragmentID string          `json:"template_fragment_id"`
	Channel            FragmentChannel `json:"channel"`
	Locale             string          `json:"locale"`
	Text               string          `json:"text"`
}

// TemplateFragmentRequest is the body for creating a template fragment.
type TemplateFragmentRequest struct {
	Channel FragmentChannel `json:"channel"`
	Locale  string          `json:"locale"`
	Text    string          `json:"text"`
}

// TemplateFragmentList is a paginated list of template fragments.
type TemplateFragmentList struct {
	PageSize   int `json:"page_size"`
	Page       int `json:"page"`
	TotalPages int `json:"total_pages"`
	TotalItems int `json:"total_items"`
	Embedded   struct {
		TemplateFragments []TemplateFragment `json:"template_fragments"`
	} `json:"_embedded"`
}
