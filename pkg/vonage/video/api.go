package video

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

// ========================================
// Shared REST helper
// ========================================

// doJSON performs an authenticated JSON request against the Video API.
// path must start with "/". out may be nil for empty responses.
func (c *Client) doJSON(ctx context.Context, method, path string, body interface{}, out interface{}) error {
	if c.jwtGenerator == nil {
		return vonage.ErrNotConfigured
	}
	token, err := c.jwtGenerator.GenerateAPIJWT()
	if err != nil {
		return fmt.Errorf("failed to generate API JWT: %w", err)
	}

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent:
	default:
		return vonage.ParseAPIError(resp.StatusCode, respBody)
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}
	return nil
}

func (c *Client) projectPath(format string, args ...interface{}) string {
	return fmt.Sprintf("/v2/project/%s", url.PathEscape(c.appID)) + fmt.Sprintf(format, args...)
}

// ========================================
// Archives (Recordings)
// ========================================

// StartArchive starts recording a session.
// POST /v2/project/{appId}/archive
func (c *Client) StartArchive(ctx context.Context, sessionID string, opts *ArchiveOptions) (*Archive, error) {
	body := map[string]interface{}{
		"sessionId": sessionID,
	}
	if opts != nil {
		if opts.Name != "" {
			body["name"] = opts.Name
		}
		if opts.HasAudio != nil {
			body["hasAudio"] = *opts.HasAudio
		}
		if opts.HasVideo != nil {
			body["hasVideo"] = *opts.HasVideo
		}
		if opts.OutputMode != "" {
			body["outputMode"] = opts.OutputMode
		}
		if opts.Resolution != "" {
			body["resolution"] = opts.Resolution
		}
		if opts.StreamMode != "" {
			body["streamMode"] = opts.StreamMode
		}
		if opts.Layout != nil {
			body["layout"] = opts.Layout
		}
	}

	var archive Archive
	if err := c.doJSON(ctx, http.MethodPost, c.projectPath("/archive"), body, &archive); err != nil {
		return nil, err
	}
	return &archive, nil
}

// StopArchive stops a running archive.
// POST /v2/project/{appId}/archive/{archiveId}/stop
func (c *Client) StopArchive(ctx context.Context, archiveID string) (*Archive, error) {
	var archive Archive
	path := c.projectPath("/archive/%s/stop", url.PathEscape(archiveID))
	if err := c.doJSON(ctx, http.MethodPost, path, nil, &archive); err != nil {
		return nil, err
	}
	return &archive, nil
}

// ListArchives lists archives for the application, optionally filtered.
// GET /v2/project/{appId}/archive
func (c *Client) ListArchives(ctx context.Context, opts *ListArchiveOptions) (*ArchiveList, error) {
	query := url.Values{}
	if opts != nil {
		if opts.Offset > 0 {
			query.Set("offset", strconv.Itoa(opts.Offset))
		}
		if opts.Count > 0 {
			query.Set("count", strconv.Itoa(opts.Count))
		}
		if opts.SessionID != "" {
			query.Set("sessionId", opts.SessionID)
		}
	}
	path := c.projectPath("/archive")
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var list ArchiveList
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

// GetArchive retrieves a single archive by ID.
// GET /v2/project/{appId}/archive/{archiveId}
func (c *Client) GetArchive(ctx context.Context, archiveID string) (*Archive, error) {
	var archive Archive
	path := c.projectPath("/archive/%s", url.PathEscape(archiveID))
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &archive); err != nil {
		return nil, err
	}
	return &archive, nil
}

// DeleteArchive deletes an archive by ID.
// DELETE /v2/project/{appId}/archive/{archiveId}
func (c *Client) DeleteArchive(ctx context.Context, archiveID string) error {
	path := c.projectPath("/archive/%s", url.PathEscape(archiveID))
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil)
}

// StartRecording is a README-compatible alias for StartArchive.
func (c *Client) StartRecording(ctx context.Context, sessionID string, opts *ArchiveOptions) (*Archive, error) {
	return c.StartArchive(ctx, sessionID, opts)
}

// StopRecording is a README-compatible alias for StopArchive.
func (c *Client) StopRecording(ctx context.Context, archiveID string) (*Archive, error) {
	return c.StopArchive(ctx, archiveID)
}

// ListRecordings is a README-compatible helper listing archives for a session.
func (c *Client) ListRecordings(ctx context.Context, sessionID string) ([]Archive, error) {
	list, err := c.ListArchives(ctx, &ListArchiveOptions{SessionID: sessionID})
	if err != nil {
		return nil, err
	}
	return list.Items, nil
}

// ========================================
// Broadcasts
// ========================================

// StartBroadcast starts a live streaming broadcast of a session.
// POST /v2/project/{appId}/broadcast
func (c *Client) StartBroadcast(ctx context.Context, sessionID string, opts *BroadcastOptions) (*Broadcast, error) {
	body := map[string]interface{}{
		"sessionId": sessionID,
	}
	if opts != nil {
		body["outputs"] = opts.Outputs
		if opts.Layout != nil {
			body["layout"] = opts.Layout
		}
		if opts.MaxDuration > 0 {
			body["maxDuration"] = opts.MaxDuration
		}
		if opts.Resolution != "" {
			body["resolution"] = opts.Resolution
		}
		if opts.StreamMode != "" {
			body["streamMode"] = opts.StreamMode
		}
	}

	var broadcast Broadcast
	if err := c.doJSON(ctx, http.MethodPost, c.projectPath("/broadcast"), body, &broadcast); err != nil {
		return nil, err
	}
	return &broadcast, nil
}

// StopBroadcast stops a running broadcast.
// POST /v2/project/{appId}/broadcast/{broadcastId}/stop
func (c *Client) StopBroadcast(ctx context.Context, broadcastID string) (*Broadcast, error) {
	var broadcast Broadcast
	path := c.projectPath("/broadcast/%s/stop", url.PathEscape(broadcastID))
	if err := c.doJSON(ctx, http.MethodPost, path, nil, &broadcast); err != nil {
		return nil, err
	}
	return &broadcast, nil
}

// ListBroadcasts lists broadcasts for the application, optionally filtered.
// GET /v2/project/{appId}/broadcast
func (c *Client) ListBroadcasts(ctx context.Context, opts *ListBroadcastOptions) (*BroadcastList, error) {
	query := url.Values{}
	if opts != nil {
		if opts.Offset > 0 {
			query.Set("offset", strconv.Itoa(opts.Offset))
		}
		if opts.Count > 0 {
			query.Set("count", strconv.Itoa(opts.Count))
		}
		if opts.SessionID != "" {
			query.Set("sessionId", opts.SessionID)
		}
	}
	path := c.projectPath("/broadcast")
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var list BroadcastList
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

// GetBroadcast retrieves a single broadcast by ID.
// GET /v2/project/{appId}/broadcast/{broadcastId}
func (c *Client) GetBroadcast(ctx context.Context, broadcastID string) (*Broadcast, error) {
	var broadcast Broadcast
	path := c.projectPath("/broadcast/%s", url.PathEscape(broadcastID))
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &broadcast); err != nil {
		return nil, err
	}
	return &broadcast, nil
}

// ========================================
// Signaling
// ========================================

// Signal sends a signal to every connection in a session.
// POST /v2/project/{appId}/session/{sessionId}/signal
func (c *Client) Signal(ctx context.Context, sessionID, signalType, data string) error {
	body := map[string]string{"type": signalType, "data": data}
	path := c.projectPath("/session/%s/signal", url.PathEscape(sessionID))
	return c.doJSON(ctx, http.MethodPost, path, body, nil)
}

// SignalConnection sends a signal to a single connection in a session.
// POST /v2/project/{appId}/session/{sessionId}/connection/{connectionId}/signal
func (c *Client) SignalConnection(ctx context.Context, sessionID, connectionID, signalType, data string) error {
	body := map[string]string{"type": signalType, "data": data}
	path := c.projectPath("/session/%s/connection/%s/signal",
		url.PathEscape(sessionID), url.PathEscape(connectionID))
	return c.doJSON(ctx, http.MethodPost, path, body, nil)
}

// ========================================
// Moderation
// ========================================

// ForceDisconnect disconnects a client from a session.
// DELETE /v2/project/{appId}/session/{sessionId}/connection/{connectionId}
func (c *Client) ForceDisconnect(ctx context.Context, sessionID, connectionID string) error {
	path := c.projectPath("/session/%s/connection/%s",
		url.PathEscape(sessionID), url.PathEscape(connectionID))
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil)
}

// MuteStream mutes a single stream in a session.
// POST /v2/project/{appId}/session/{sessionId}/stream/{streamId}/mute
func (c *Client) MuteStream(ctx context.Context, sessionID, streamID string) error {
	path := c.projectPath("/session/%s/stream/%s/mute",
		url.PathEscape(sessionID), url.PathEscape(streamID))
	return c.doJSON(ctx, http.MethodPost, path, nil, nil)
}

// MuteAll mutes all streams in a session (force mute), excluding the given
// stream IDs. New streams joining the session are muted as well.
// POST /v2/project/{appId}/session/{sessionId}/mute
func (c *Client) MuteAll(ctx context.Context, sessionID string, excludedStreamIDs []string) error {
	body := map[string]interface{}{"active": true}
	if len(excludedStreamIDs) > 0 {
		body["excludedStreamIds"] = excludedStreamIDs
	}
	path := c.projectPath("/session/%s/mute", url.PathEscape(sessionID))
	return c.doJSON(ctx, http.MethodPost, path, body, nil)
}

// DisableForceMute disables the force mute state of a session.
// POST /v2/project/{appId}/session/{sessionId}/mute with {"active": false}
func (c *Client) DisableForceMute(ctx context.Context, sessionID string) error {
	body := map[string]interface{}{"active": false}
	path := c.projectPath("/session/%s/mute", url.PathEscape(sessionID))
	return c.doJSON(ctx, http.MethodPost, path, body, nil)
}

// ========================================
// Streams
// ========================================

// ListStreams lists the streams in a session.
// GET /v2/project/{appId}/session/{sessionId}/stream
func (c *Client) ListStreams(ctx context.Context, sessionID string) (*StreamList, error) {
	var list StreamList
	path := c.projectPath("/session/%s/stream", url.PathEscape(sessionID))
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

// GetStream retrieves a single stream in a session.
// GET /v2/project/{appId}/session/{sessionId}/stream/{streamId}
func (c *Client) GetStream(ctx context.Context, sessionID, streamID string) (*Stream, error) {
	var stream Stream
	path := c.projectPath("/session/%s/stream/%s",
		url.PathEscape(sessionID), url.PathEscape(streamID))
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &stream); err != nil {
		return nil, err
	}
	return &stream, nil
}

// ========================================
// SIP Dial
// ========================================

// DialSIP connects a SIP endpoint into a session.
// POST /v2/project/{appId}/dial
func (c *Client) DialSIP(ctx context.Context, opts *SIPDialOptions) (*SIPDialResponse, error) {
	if opts == nil {
		return nil, fmt.Errorf("video: SIP dial options are required")
	}
	var resp SIPDialResponse
	if err := c.doJSON(ctx, http.MethodPost, c.projectPath("/dial"), opts, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
