package video

import "time"

// Session represents a Vonage Video session
type Session struct {
	SessionID string    `json:"sessionId"`
	SpotID    string    `json:"spotId,omitempty"`
	ProjectID string    `json:"projectId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
	IsMock    bool      `json:"isMock,omitempty"`
}

// IsExpired returns true if the session has expired
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsValid returns true if the session is valid and not expired
func (s *Session) IsValid() bool {
	return s.SessionID != "" && !s.IsExpired()
}

// Token represents a video session token
type Token struct {
	Token     string `json:"token"`
	SessionID string `json:"sessionId"`
	APIKey    string `json:"apiKey"`
	ExpiresAt int64  `json:"expiresAt"`
}

// Role represents the role of a participant in a video session
type Role string

const (
	// RolePublisher can publish and subscribe to streams
	RolePublisher Role = "publisher"
	// RoleSubscriber can only subscribe to streams
	RoleSubscriber Role = "subscriber"
	// RoleModerator has full control over the session
	RoleModerator Role = "moderator"
)

// MediaMode represents the media mode for a session
type MediaMode string

const (
	// MediaModeRelayed uses peer-to-peer connections
	MediaModeRelayed MediaMode = "relayed"
	// MediaModeRouted uses Vonage's media servers
	MediaModeRouted MediaMode = "routed"
)

// ArchiveMode represents the archive mode for a session
type ArchiveMode string

const (
	// ArchiveModeManual requires manual archive start
	ArchiveModeManual ArchiveMode = "manual"
	// ArchiveModeAlways automatically archives all streams
	ArchiveModeAlways ArchiveMode = "always"
)

// CreateSessionOptions contains options for creating a session
type CreateSessionOptions struct {
	// Location is a preferred location for the session (IP address or geographic location)
	Location string
	// MediaMode determines how streams are routed
	MediaMode MediaMode
	// ArchiveMode determines how streams are archived
	ArchiveMode ArchiveMode
	// P2PPreference is deprecated, use MediaMode instead
	P2PPreference string
}

// CreateSessionResponse represents the Vonage API response for session creation
type CreateSessionResponse struct {
	SessionID      string `json:"session_id"`
	ProjectID      string `json:"project_id"`
	CreateDt       string `json:"create_dt"`
	MediaServerURL string `json:"media_server_url"`
}

// TokenOptions contains options for generating a token
type TokenOptions struct {
	// Role determines the participant's capabilities
	Role Role
	// ExpireTime is when the token expires (default: 24 hours)
	ExpireTime time.Time
	// Data is custom data to include in the token (max 1000 chars)
	Data string
	// InitialLayoutClassList is a list of layout classes for the stream
	InitialLayoutClassList []string
}

// DefaultTokenOptions returns the default token options
func DefaultTokenOptions() TokenOptions {
	return TokenOptions{
		Role:       RolePublisher,
		ExpireTime: time.Now().Add(24 * time.Hour),
	}
}

// ========================================
// Archives (Recordings)
// ========================================

// OutputMode represents the archive output mode
type OutputMode string

const (
	// OutputModeComposed composes all streams into a single file
	OutputModeComposed OutputMode = "composed"
	// OutputModeIndividual records each stream into its own file
	OutputModeIndividual OutputMode = "individual"
)

// StreamMode represents how streams are included in an archive/broadcast
type StreamMode string

const (
	// StreamModeAuto includes all streams automatically
	StreamModeAuto StreamMode = "auto"
	// StreamModeManual requires streams to be added explicitly
	StreamModeManual StreamMode = "manual"
)

// Layout describes the layout of a composed archive or broadcast
type Layout struct {
	Type            string `json:"type,omitempty"`
	Stylesheet      string `json:"stylesheet,omitempty"`
	ScreenshareType string `json:"screenshareType,omitempty"`
}

// Archive represents a Vonage Video archive (recording)
type Archive struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	Name          string     `json:"name,omitempty"`
	SessionID     string     `json:"sessionId"`
	ApplicationID string     `json:"applicationId,omitempty"`
	CreatedAt     int64      `json:"createdAt,omitempty"`
	Size          int64      `json:"size,omitempty"`
	Duration      int64      `json:"duration,omitempty"`
	HasAudio      bool       `json:"hasAudio,omitempty"`
	HasVideo      bool       `json:"hasVideo,omitempty"`
	OutputMode    OutputMode `json:"outputMode,omitempty"`
	Resolution    string     `json:"resolution,omitempty"`
	StreamMode    StreamMode `json:"streamMode,omitempty"`
	URL           string     `json:"url,omitempty"`
	Reason        string     `json:"reason,omitempty"`
}

// ArchiveOptions contains options for starting an archive
type ArchiveOptions struct {
	Name       string
	HasAudio   *bool
	HasVideo   *bool
	OutputMode OutputMode
	Resolution string
	StreamMode StreamMode
	Layout     *Layout
}

// ArchiveList is the response for listing archives
type ArchiveList struct {
	Count int       `json:"count"`
	Items []Archive `json:"items"`
}

// ListArchiveOptions contains filters for listing archives
type ListArchiveOptions struct {
	Offset    int
	Count     int
	SessionID string
}

// ========================================
// Broadcasts
// ========================================

// HLSConfig configures HLS broadcast output
type HLSConfig struct {
	LowLatency bool `json:"lowLatency,omitempty"`
	DVR        bool `json:"dvr,omitempty"`
}

// RTMPConfig configures an RTMP broadcast output
type RTMPConfig struct {
	ID         string `json:"id,omitempty"`
	ServerURL  string `json:"serverUrl"`
	StreamName string `json:"streamName"`
}

// BroadcastOutputs configures broadcast outputs (HLS and/or RTMP)
type BroadcastOutputs struct {
	HLS  *HLSConfig   `json:"hls,omitempty"`
	RTMP []RTMPConfig `json:"rtmp,omitempty"`
}

// BroadcastOptions contains options for starting a broadcast
type BroadcastOptions struct {
	Layout      *Layout
	MaxDuration int
	Outputs     BroadcastOutputs
	Resolution  string
	StreamMode  StreamMode
}

// BroadcastURLs contains the URLs where a broadcast is available
type BroadcastURLs struct {
	HLS  string       `json:"hls,omitempty"`
	RTMP []RTMPConfig `json:"rtmp,omitempty"`
}

// Broadcast represents a Vonage Video broadcast
type Broadcast struct {
	ID            string         `json:"id"`
	SessionID     string         `json:"sessionId"`
	ApplicationID string         `json:"applicationId,omitempty"`
	CreatedAt     int64          `json:"createdAt,omitempty"`
	UpdatedAt     int64          `json:"updatedAt,omitempty"`
	Status        string         `json:"status"`
	MaxDuration   int            `json:"maxDuration,omitempty"`
	Resolution    string         `json:"resolution,omitempty"`
	StreamMode    StreamMode     `json:"streamMode,omitempty"`
	BroadcastURLs *BroadcastURLs `json:"broadcastUrls,omitempty"`
}

// BroadcastList is the response for listing broadcasts
type BroadcastList struct {
	Count int         `json:"count"`
	Items []Broadcast `json:"items"`
}

// ListBroadcastOptions contains filters for listing broadcasts
type ListBroadcastOptions struct {
	Offset    int
	Count     int
	SessionID string
}

// ========================================
// Streams
// ========================================

// Stream represents a stream within a session
type Stream struct {
	ID              string   `json:"id"`
	VideoType       string   `json:"videoType,omitempty"`
	Name            string   `json:"name,omitempty"`
	LayoutClassList []string `json:"layoutClassList,omitempty"`
}

// StreamList is the response for listing streams
type StreamList struct {
	Count int      `json:"count"`
	Items []Stream `json:"items"`
}

// ========================================
// SIP Dial
// ========================================

// SIPAuth holds SIP authentication credentials
type SIPAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// SIPOptions configures the SIP leg of a DialSIP request
type SIPOptions struct {
	URI              string            `json:"uri"`
	From             string            `json:"from,omitempty"`
	Headers          map[string]string `json:"headers,omitempty"`
	Auth             *SIPAuth          `json:"auth,omitempty"`
	Secure           *bool             `json:"secure,omitempty"`
	Video            *bool             `json:"video,omitempty"`
	ObserveForceMute *bool             `json:"observeForceMute,omitempty"`
}

// SIPDialOptions contains all parameters for a SIP dial request
type SIPDialOptions struct {
	SessionID string     `json:"sessionId"`
	Token     string     `json:"token"`
	SIP       SIPOptions `json:"sip"`
}

// SIPDialResponse is the response from a SIP dial request
type SIPDialResponse struct {
	ID           string `json:"id"`
	ConnectionID string `json:"connectionId"`
	StreamID     string `json:"streamId"`
}
