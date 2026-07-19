package pricing

// Type identifies the service whose pricing is requested.
type Type string

const (
	// TypeSMS is outbound SMS pricing.
	TypeSMS Type = "sms"
	// TypeSMSTransit is outbound SMS transit pricing.
	TypeSMSTransit Type = "sms-transit"
	// TypeVoice is outbound voice pricing.
	TypeVoice Type = "voice"
)

// Network holds pricing information for a single network within a country.
type Network struct {
	Type        string `json:"type"`
	Price       string `json:"price"`
	Currency    string `json:"currency"`
	MCC         string `json:"mcc"`
	MNC         string `json:"mnc"`
	NetworkCode string `json:"networkCode"`
	NetworkName string `json:"networkName"`
}

// CountryPricing holds pricing information for a single country.
type CountryPricing struct {
	CountryCode   string    `json:"countryCode"`
	CountryName   string    `json:"countryName"`
	Currency      string    `json:"currency"`
	DefaultPrice  string    `json:"defaultPrice"`
	DialingPrefix string    `json:"dialingPrefix"`
	Networks      []Network `json:"networks"`
}

// PricingList is the response of the prefix and full pricing endpoints.
type PricingList struct {
	Count     int              `json:"count"`
	Countries []CountryPricing `json:"countries"`
}
