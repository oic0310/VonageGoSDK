package numbers

import "fmt"

// SearchPattern controls how the pattern parameter is matched.
type SearchPattern int

const (
	// SearchPatternStartsWith matches numbers starting with the pattern.
	SearchPatternStartsWith SearchPattern = 0
	// SearchPatternAnywhere matches the pattern anywhere in the number.
	SearchPatternAnywhere SearchPattern = 1
	// SearchPatternEndsWith matches numbers ending with the pattern.
	SearchPatternEndsWith SearchPattern = 2
)

// Number types accepted by the search endpoint.
const (
	TypeLandline         = "landline"
	TypeMobileLVN        = "mobile-lvn"
	TypeLandlineTollFree = "landline-toll-free"
)

// OwnedNumber is a number owned by the account.
type OwnedNumber struct {
	Country            string   `json:"country"`
	MSISDN             string   `json:"msisdn"`
	MOHTTPURL          string   `json:"moHttpUrl"`
	Type               string   `json:"type"`
	Features           []string `json:"features"`
	VoiceCallbackType  string   `json:"voiceCallbackType"`
	VoiceCallbackValue string   `json:"voiceCallbackValue"`
	AppID              string   `json:"app_id"`
}

// OwnedNumbersResponse is the response of the owned-numbers listing.
type OwnedNumbersResponse struct {
	Count   int           `json:"count"`
	Numbers []OwnedNumber `json:"numbers"`
}

// AvailableNumber is a number available for purchase.
type AvailableNumber struct {
	Country  string   `json:"country"`
	MSISDN   string   `json:"msisdn"`
	Type     string   `json:"type"`
	Cost     string   `json:"cost"`
	Features []string `json:"features"`
}

// SearchResponse is the response of the number search endpoint.
type SearchResponse struct {
	Count   int               `json:"count"`
	Numbers []AvailableNumber `json:"numbers"`
}

// ListOptions filters the owned-numbers listing. Zero values are omitted.
type ListOptions struct {
	// ApplicationID filters by linked application ID.
	ApplicationID string
	// HasApplication filters numbers with (true) or without (false) an
	// application attached.
	HasApplication *bool
	// Country is a two-letter country code filter.
	Country string
	// Pattern is a number pattern to search for.
	Pattern string
	// SearchPattern selects how Pattern is matched.
	SearchPattern *SearchPattern
	// Size is the page size (default 10, max 100).
	Size int
	// Index is the 1-based page index.
	Index int
}

// SearchOptions filters the available-numbers search. Zero values are
// omitted.
type SearchOptions struct {
	// Type is the number type (see Type* constants).
	Type string
	// Pattern is a number pattern to search for.
	Pattern string
	// SearchPattern selects how Pattern is matched.
	SearchPattern *SearchPattern
	// Features filters by capabilities, e.g. "SMS", "VOICE", "SMS,VOICE".
	Features string
	// Size is the page size (default 10, max 100).
	Size int
	// Index is the 1-based page index.
	Index int
}

// UpdateOptions holds the mutable attributes of an owned number. Empty
// fields are omitted.
type UpdateOptions struct {
	AppID               string
	MOHTTPURL           string
	MOSMPPSysType       string
	VoiceCallbackType   string // "sip", "tel" or "app"
	VoiceCallbackValue  string
	VoiceStatusCallback string
}

// actionResponse is the wire format of buy/cancel/update responses.
type actionResponse struct {
	ErrorCode      string `json:"error-code"`
	ErrorCodeLabel string `json:"error-code-label"`
}

// Error is returned when a buy/cancel/update call reports an error-code
// other than "200".
type Error struct {
	// Code is the "error-code" field of the response.
	Code string
	// Label is the "error-code-label" field of the response.
	Label string
}

func (e *Error) Error() string {
	return fmt.Sprintf("numbers: error-code %s: %s", e.Code, e.Label)
}
