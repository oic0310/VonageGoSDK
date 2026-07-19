package users

import "net/url"

// Properties holds arbitrary custom data attached to a user.
type Properties struct {
	CustomData map[string]string `json:"custom_data,omitempty"`
}

// PSTNChannel is a PSTN phone channel.
type PSTNChannel struct {
	Number string `json:"number"`
}

// SIPChannel is a SIP endpoint channel.
type SIPChannel struct {
	URI      string `json:"uri"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

// VBCChannel is a Vonage Business Cloud extension channel.
type VBCChannel struct {
	Extension string `json:"extension"`
}

// WebsocketChannel is a websocket endpoint channel.
type WebsocketChannel struct {
	URI         string            `json:"uri"`
	ContentType string            `json:"content-type,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
}

// NumberChannel is a phone-number based channel (sms, mms, whatsapp, viber).
type NumberChannel struct {
	Number string `json:"number"`
}

// MessengerChannel is a Facebook Messenger channel.
type MessengerChannel struct {
	ID string `json:"id"`
}

// Channels groups the communication channels of a user.
type Channels struct {
	PSTN      []PSTNChannel      `json:"pstn,omitempty"`
	SIP       []SIPChannel       `json:"sip,omitempty"`
	VBC       []VBCChannel       `json:"vbc,omitempty"`
	Websocket []WebsocketChannel `json:"websocket,omitempty"`
	SMS       []NumberChannel    `json:"sms,omitempty"`
	MMS       []NumberChannel    `json:"mms,omitempty"`
	WhatsApp  []NumberChannel    `json:"whatsapp,omitempty"`
	Viber     []NumberChannel    `json:"viber,omitempty"`
	Messenger []MessengerChannel `json:"messenger,omitempty"`
}

// User is a Vonage user. The same type is used as the request body for
// Create and Update.
type User struct {
	ID          string      `json:"id,omitempty"`
	Name        string      `json:"name,omitempty"`
	DisplayName string      `json:"display_name,omitempty"`
	ImageURL    string      `json:"image_url,omitempty"`
	Properties  *Properties `json:"properties,omitempty"`
	Channels    *Channels   `json:"channels,omitempty"`
}

// Link is a HAL hyperlink.
type Link struct {
	Href string `json:"href"`
}

// Links holds the paging hyperlinks of a list response.
type Links struct {
	First *Link `json:"first,omitempty"`
	Self  *Link `json:"self,omitempty"`
	Next  *Link `json:"next,omitempty"`
	Prev  *Link `json:"prev,omitempty"`
}

// ListOptions controls user list paging and filtering. Zero values are
// omitted.
type ListOptions struct {
	// PageSize is the number of users per page (max 100).
	PageSize int
	// Order is "asc" or "desc".
	Order string
	// Cursor is the paging cursor from a previous response.
	Cursor string
	// Name filters by user name.
	Name string
}

// ListResponse is a page of users.
type ListResponse struct {
	PageSize int `json:"page_size"`
	Embedded struct {
		Users []User `json:"users"`
	} `json:"_embedded"`
	Links Links `json:"_links"`
}

// Users returns the users of the current page.
func (r *ListResponse) Users() []User {
	return r.Embedded.Users
}

// NextCursor extracts the cursor of the next page from the _links section.
// It returns "" when there is no next page.
func (r *ListResponse) NextCursor() string {
	if r.Links.Next == nil || r.Links.Next.Href == "" {
		return ""
	}
	u, err := url.Parse(r.Links.Next.Href)
	if err != nil {
		return ""
	}
	return u.Query().Get("cursor")
}
