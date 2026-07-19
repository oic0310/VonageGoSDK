package account

// Balance is the response of the get-balance endpoint.
type Balance struct {
	// Value is the account balance in EUR.
	Value float64 `json:"value"`
	// AutoReload indicates whether auto-reload is enabled.
	AutoReload bool `json:"autoReload"`
}

// SettingsRequest holds the writable account settings. Empty fields are left
// unchanged.
type SettingsRequest struct {
	// MOCallbackURL is the default webhook URL for inbound SMS.
	MOCallbackURL string
	// DRCallbackURL is the default webhook URL for delivery receipts.
	DRCallbackURL string
}

// Settings is the response of the settings endpoint.
type Settings struct {
	MOCallbackURL      string `json:"mo-callback-url"`
	DRCallbackURL      string `json:"dr-callback-url"`
	MaxOutboundRequest int    `json:"max-outbound-request"`
	MaxInboundRequest  int    `json:"max-inbound-request"`
	MaxCallsPerSecond  int    `json:"max-calls-per-second"`
}

// Secret is an API secret attached to the account.
type Secret struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
}

// secretsListResponse is the wire format of the list-secrets endpoint.
type secretsListResponse struct {
	Embedded struct {
		Secrets []Secret `json:"secrets"`
	} `json:"_embedded"`
}
