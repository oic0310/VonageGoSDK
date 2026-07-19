package numberinsight

import "fmt"

// Options holds optional parameters shared by all lookup levels.
type Options struct {
	// Country is a two-letter country code used when the number is not in
	// international format.
	Country string
}

// Carrier describes a mobile carrier.
type Carrier struct {
	NetworkCode string `json:"network_code"`
	Name        string `json:"name"`
	Country     string `json:"country"`
	NetworkType string `json:"network_type"`
}

// CallerIdentity describes the owner of a number (US only).
type CallerIdentity struct {
	CallerName string `json:"caller_name"`
	CallerType string `json:"caller_type"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
}

// Roaming describes the roaming status of a number.
type Roaming struct {
	Status             string `json:"status"`
	RoamingCountryCode string `json:"roaming_country_code"`
	RoamingNetworkCode string `json:"roaming_network_code"`
	RoamingNetworkName string `json:"roaming_network_name"`
}

// BasicResult is the response of the basic lookup.
type BasicResult struct {
	Status                    int    `json:"status"`
	StatusMessage             string `json:"status_message"`
	RequestID                 string `json:"request_id"`
	InternationalFormatNumber string `json:"international_format_number"`
	NationalFormatNumber      string `json:"national_format_number"`
	CountryCode               string `json:"country_code"`
	CountryCodeISO3           string `json:"country_code_iso3"`
	CountryName               string `json:"country_name"`
	CountryPrefix             string `json:"country_prefix"`
}

// StandardResult is the response of the standard lookup.
type StandardResult struct {
	BasicResult
	CurrentCarrier  *Carrier        `json:"current_carrier"`
	OriginalCarrier *Carrier        `json:"original_carrier"`
	Ported          string          `json:"ported"`
	CallerIdentity  *CallerIdentity `json:"caller_identity"`
}

// AdvancedResult is the response of the advanced lookup.
type AdvancedResult struct {
	StandardResult
	ValidNumber          string   `json:"valid_number"`
	Reachable            string   `json:"reachable"`
	Roaming              *Roaming `json:"roaming"`
	LookupOutcome        int      `json:"lookup_outcome"`
	LookupOutcomeMessage string   `json:"lookup_outcome_message"`
}

// AsyncResult is the acknowledgement of an advanced asynchronous lookup.
// The full insight is delivered to the callback URL.
type AsyncResult struct {
	RequestID        string `json:"request_id"`
	Number           string `json:"number"`
	RemainingBalance string `json:"remaining_balance"`
	RequestPrice     string `json:"request_price"`
	Status           int    `json:"status"`
	StatusMessage    string `json:"status_message"`
	ErrorText        string `json:"error_text"`
}

// Error is returned when the API reports a non-zero status.
type Error struct {
	// Status is the non-zero status code of the response.
	Status int
	// Message is the status_message (or error_text) of the response.
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("numberinsight: status %d: %s", e.Status, e.Message)
}
