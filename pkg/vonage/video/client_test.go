package video

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

const testAppID = "app-123"

type capturedRequest struct {
	Method string
	Path   string
	Query  string
	Auth   string
	Body   []byte
}

func newTestClient(t *testing.T, status int, respBody string) (*Client, *capturedRequest, func()) {
	t.Helper()

	captured := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Method = r.Method
		captured.Path = r.URL.Path
		captured.Query = r.URL.RawQuery
		captured.Auth = r.Header.Get("Authorization")
		captured.Body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respBody))
	}))

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}
	jwtGen := vonage.NewJWTGenerator(testAppID, key)

	client := NewClient(testAppID, jwtGen,
		WithBaseURL(srv.URL),
		WithHTTPClient(srv.Client()),
	)
	return client, captured, srv.Close
}

func decodeBody(t *testing.T, body []byte) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("failed to decode captured body %q: %v", body, err)
	}
	return m
}

func assertBearer(t *testing.T, captured *capturedRequest) {
	t.Helper()
	if !strings.HasPrefix(captured.Auth, "Bearer ") {
		t.Errorf("Authorization header = %q, want Bearer token", captured.Auth)
	}
}

func TestStartArchive(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"id":"arch-1","status":"started","sessionId":"sess-1","name":"rec","resolution":"1280x720","outputMode":"composed"}`)
	defer done()

	hasAudio := true
	archive, err := client.StartArchive(context.Background(), "sess-1", &ArchiveOptions{
		Name:       "rec",
		HasAudio:   &hasAudio,
		OutputMode: OutputModeComposed,
		Resolution: "1280x720",
		Layout:     &Layout{Type: "bestFit"},
	})
	if err != nil {
		t.Fatalf("StartArchive returned error: %v", err)
	}

	if captured.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", captured.Method)
	}
	if want := "/v2/project/app-123/archive"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)

	body := decodeBody(t, captured.Body)
	if body["sessionId"] != "sess-1" {
		t.Errorf("sessionId = %v, want sess-1", body["sessionId"])
	}
	if body["name"] != "rec" {
		t.Errorf("name = %v, want rec", body["name"])
	}
	if body["hasAudio"] != true {
		t.Errorf("hasAudio = %v, want true", body["hasAudio"])
	}
	if body["outputMode"] != "composed" {
		t.Errorf("outputMode = %v, want composed", body["outputMode"])
	}
	if layout, ok := body["layout"].(map[string]interface{}); !ok || layout["type"] != "bestFit" {
		t.Errorf("layout = %v, want {type: bestFit}", body["layout"])
	}

	if archive.ID != "arch-1" || archive.Status != "started" || archive.SessionID != "sess-1" {
		t.Errorf("decoded archive = %+v", archive)
	}
}

func TestStopArchive(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"id":"arch-1","status":"stopped","sessionId":"sess-1"}`)
	defer done()

	archive, err := client.StopArchive(context.Background(), "arch-1")
	if err != nil {
		t.Fatalf("StopArchive returned error: %v", err)
	}

	if captured.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", captured.Method)
	}
	if want := "/v2/project/app-123/archive/arch-1/stop"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)
	if archive.Status != "stopped" {
		t.Errorf("status = %s, want stopped", archive.Status)
	}
}

func TestListArchives(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"count":2,"items":[{"id":"a1","status":"available"},{"id":"a2","status":"stopped"}]}`)
	defer done()

	list, err := client.ListArchives(context.Background(), &ListArchiveOptions{
		Offset:    5,
		Count:     10,
		SessionID: "sess-1",
	})
	if err != nil {
		t.Fatalf("ListArchives returned error: %v", err)
	}

	if captured.Method != http.MethodGet {
		t.Errorf("method = %s, want GET", captured.Method)
	}
	if want := "/v2/project/app-123/archive"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)
	for _, param := range []string{"offset=5", "count=10", "sessionId=sess-1"} {
		if !strings.Contains(captured.Query, param) {
			t.Errorf("query %q missing %q", captured.Query, param)
		}
	}

	if list.Count != 2 || len(list.Items) != 2 || list.Items[0].ID != "a1" {
		t.Errorf("decoded list = %+v", list)
	}
}

func TestRecordingAliases(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"count":1,"items":[{"id":"a1","status":"available","sessionId":"sess-9"}]}`)
	defer done()

	recordings, err := client.ListRecordings(context.Background(), "sess-9")
	if err != nil {
		t.Fatalf("ListRecordings returned error: %v", err)
	}
	if !strings.Contains(captured.Query, "sessionId=sess-9") {
		t.Errorf("query = %q, want sessionId filter", captured.Query)
	}
	if len(recordings) != 1 || recordings[0].ID != "a1" {
		t.Errorf("recordings = %+v", recordings)
	}
}

func TestGetAndDeleteArchive(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK, `{"id":"arch-7","status":"available"}`)
	archive, err := client.GetArchive(context.Background(), "arch-7")
	if err != nil {
		t.Fatalf("GetArchive returned error: %v", err)
	}
	if captured.Method != http.MethodGet || captured.Path != "/v2/project/app-123/archive/arch-7" {
		t.Errorf("request = %s %s", captured.Method, captured.Path)
	}
	if archive.ID != "arch-7" {
		t.Errorf("archive.ID = %s", archive.ID)
	}
	done()

	client, captured, done = newTestClient(t, http.StatusNoContent, "")
	defer done()
	if err := client.DeleteArchive(context.Background(), "arch-7"); err != nil {
		t.Fatalf("DeleteArchive returned error: %v", err)
	}
	if captured.Method != http.MethodDelete || captured.Path != "/v2/project/app-123/archive/arch-7" {
		t.Errorf("request = %s %s", captured.Method, captured.Path)
	}
}

func TestStartBroadcast(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"id":"bc-1","sessionId":"sess-1","status":"started","broadcastUrls":{"hls":"https://cdn.example.com/live.m3u8"}}`)
	defer done()

	broadcast, err := client.StartBroadcast(context.Background(), "sess-1", &BroadcastOptions{
		Outputs: BroadcastOutputs{
			HLS:  &HLSConfig{LowLatency: true},
			RTMP: []RTMPConfig{{ID: "r1", ServerURL: "rtmp://example.com/live", StreamName: "stream1"}},
		},
		MaxDuration: 3600,
		Resolution:  "1280x720",
	})
	if err != nil {
		t.Fatalf("StartBroadcast returned error: %v", err)
	}

	if captured.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", captured.Method)
	}
	if want := "/v2/project/app-123/broadcast"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)

	body := decodeBody(t, captured.Body)
	if body["sessionId"] != "sess-1" {
		t.Errorf("sessionId = %v", body["sessionId"])
	}
	if body["maxDuration"] != float64(3600) {
		t.Errorf("maxDuration = %v, want 3600", body["maxDuration"])
	}
	outputs, ok := body["outputs"].(map[string]interface{})
	if !ok {
		t.Fatalf("outputs = %v, want object", body["outputs"])
	}
	hls, ok := outputs["hls"].(map[string]interface{})
	if !ok || hls["lowLatency"] != true {
		t.Errorf("outputs.hls = %v", outputs["hls"])
	}
	rtmp, ok := outputs["rtmp"].([]interface{})
	if !ok || len(rtmp) != 1 {
		t.Fatalf("outputs.rtmp = %v", outputs["rtmp"])
	}
	rtmp0 := rtmp[0].(map[string]interface{})
	if rtmp0["serverUrl"] != "rtmp://example.com/live" || rtmp0["streamName"] != "stream1" {
		t.Errorf("outputs.rtmp[0] = %v", rtmp0)
	}

	if broadcast.ID != "bc-1" || broadcast.BroadcastURLs == nil ||
		broadcast.BroadcastURLs.HLS != "https://cdn.example.com/live.m3u8" {
		t.Errorf("decoded broadcast = %+v", broadcast)
	}
}

func TestStopBroadcast(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"id":"bc-1","sessionId":"sess-1","status":"stopped"}`)
	defer done()

	broadcast, err := client.StopBroadcast(context.Background(), "bc-1")
	if err != nil {
		t.Fatalf("StopBroadcast returned error: %v", err)
	}
	if captured.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", captured.Method)
	}
	if want := "/v2/project/app-123/broadcast/bc-1/stop"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)
	if broadcast.Status != "stopped" {
		t.Errorf("status = %s, want stopped", broadcast.Status)
	}
}

func TestSignal(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusNoContent, "")
	defer done()

	if err := client.Signal(context.Background(), "sess-1", "chat", "hello"); err != nil {
		t.Fatalf("Signal returned error: %v", err)
	}
	if captured.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", captured.Method)
	}
	if want := "/v2/project/app-123/session/sess-1/signal"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)
	body := decodeBody(t, captured.Body)
	if body["type"] != "chat" || body["data"] != "hello" {
		t.Errorf("body = %v", body)
	}
}

func TestSignalConnection(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusNoContent, "")
	defer done()

	if err := client.SignalConnection(context.Background(), "sess-1", "conn-1", "chat", "hi"); err != nil {
		t.Fatalf("SignalConnection returned error: %v", err)
	}
	if want := "/v2/project/app-123/session/sess-1/connection/conn-1/signal"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	body := decodeBody(t, captured.Body)
	if body["type"] != "chat" || body["data"] != "hi" {
		t.Errorf("body = %v", body)
	}
}

func TestForceDisconnect(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusNoContent, "")
	defer done()

	if err := client.ForceDisconnect(context.Background(), "sess-1", "conn-9"); err != nil {
		t.Fatalf("ForceDisconnect returned error: %v", err)
	}
	if captured.Method != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", captured.Method)
	}
	if want := "/v2/project/app-123/session/sess-1/connection/conn-9"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)
}

func TestMuteStream(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK, "{}")
	defer done()

	if err := client.MuteStream(context.Background(), "sess-1", "stream-5"); err != nil {
		t.Fatalf("MuteStream returned error: %v", err)
	}
	if captured.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", captured.Method)
	}
	if want := "/v2/project/app-123/session/sess-1/stream/stream-5/mute"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)
}

func TestMuteAllAndDisableForceMute(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK, "{}")
	if err := client.MuteAll(context.Background(), "sess-1", []string{"s1", "s2"}); err != nil {
		t.Fatalf("MuteAll returned error: %v", err)
	}
	if want := "/v2/project/app-123/session/sess-1/mute"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	body := decodeBody(t, captured.Body)
	if body["active"] != true {
		t.Errorf("active = %v, want true", body["active"])
	}
	excluded, ok := body["excludedStreamIds"].([]interface{})
	if !ok || len(excluded) != 2 || excluded[0] != "s1" {
		t.Errorf("excludedStreamIds = %v", body["excludedStreamIds"])
	}
	done()

	client, captured, done = newTestClient(t, http.StatusOK, "{}")
	defer done()
	if err := client.DisableForceMute(context.Background(), "sess-1"); err != nil {
		t.Fatalf("DisableForceMute returned error: %v", err)
	}
	body = decodeBody(t, captured.Body)
	if body["active"] != false {
		t.Errorf("active = %v, want false", body["active"])
	}
}

func TestListStreams(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"count":1,"items":[{"id":"stream-1","videoType":"camera","name":"cam","layoutClassList":["full"]}]}`)
	defer done()

	list, err := client.ListStreams(context.Background(), "sess-1")
	if err != nil {
		t.Fatalf("ListStreams returned error: %v", err)
	}
	if captured.Method != http.MethodGet {
		t.Errorf("method = %s, want GET", captured.Method)
	}
	if want := "/v2/project/app-123/session/sess-1/stream"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)
	if list.Count != 1 || len(list.Items) != 1 {
		t.Fatalf("list = %+v", list)
	}
	stream := list.Items[0]
	if stream.ID != "stream-1" || stream.VideoType != "camera" ||
		len(stream.LayoutClassList) != 1 || stream.LayoutClassList[0] != "full" {
		t.Errorf("stream = %+v", stream)
	}
}

func TestGetStream(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"id":"stream-2","videoType":"screen"}`)
	defer done()

	stream, err := client.GetStream(context.Background(), "sess-1", "stream-2")
	if err != nil {
		t.Fatalf("GetStream returned error: %v", err)
	}
	if want := "/v2/project/app-123/session/sess-1/stream/stream-2"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	if stream.ID != "stream-2" || stream.VideoType != "screen" {
		t.Errorf("stream = %+v", stream)
	}
}

func TestDialSIP(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`{"id":"call-1","connectionId":"conn-1","streamId":"stream-1"}`)
	defer done()

	secure := true
	resp, err := client.DialSIP(context.Background(), &SIPDialOptions{
		SessionID: "sess-1",
		Token:     "tok-abc",
		SIP: SIPOptions{
			URI:     "sip:user@sip.example.com",
			From:    "app@example.com",
			Headers: map[string]string{"X-Custom": "1"},
			Auth:    &SIPAuth{Username: "u", Password: "p"},
			Secure:  &secure,
		},
	})
	if err != nil {
		t.Fatalf("DialSIP returned error: %v", err)
	}

	if captured.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", captured.Method)
	}
	if want := "/v2/project/app-123/dial"; captured.Path != want {
		t.Errorf("path = %s, want %s", captured.Path, want)
	}
	assertBearer(t, captured)

	body := decodeBody(t, captured.Body)
	if body["sessionId"] != "sess-1" || body["token"] != "tok-abc" {
		t.Errorf("body = %v", body)
	}
	sip, ok := body["sip"].(map[string]interface{})
	if !ok {
		t.Fatalf("sip = %v, want object", body["sip"])
	}
	if sip["uri"] != "sip:user@sip.example.com" || sip["from"] != "app@example.com" {
		t.Errorf("sip = %v", sip)
	}
	if sip["secure"] != true {
		t.Errorf("sip.secure = %v, want true", sip["secure"])
	}
	auth, ok := sip["auth"].(map[string]interface{})
	if !ok || auth["username"] != "u" || auth["password"] != "p" {
		t.Errorf("sip.auth = %v", sip["auth"])
	}

	if resp.ID != "call-1" || resp.ConnectionID != "conn-1" || resp.StreamID != "stream-1" {
		t.Errorf("decoded response = %+v", resp)
	}
}

func TestAPIErrorHandling(t *testing.T) {
	client, _, done := newTestClient(t, http.StatusNotFound,
		`{"title":"Not Found","detail":"archive not found"}`)
	defer done()

	_, err := client.GetArchive(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
	apiErr, ok := err.(*vonage.Error)
	if !ok {
		t.Fatalf("expected *vonage.Error, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
	if apiErr.Detail != "archive not found" {
		t.Errorf("Detail = %q", apiErr.Detail)
	}
}

func TestCreateSessionWithBaseURL(t *testing.T) {
	client, captured, done := newTestClient(t, http.StatusOK,
		`[{"session_id":"sess-created","project_id":"app-123"}]`)
	defer done()

	session, err := client.CreateSession(&CreateSessionOptions{MediaMode: MediaModeRouted})
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}
	if captured.Path != "/session/create" {
		t.Errorf("path = %s, want /session/create", captured.Path)
	}
	assertBearer(t, captured)
	if session.SessionID != "sess-created" {
		t.Errorf("SessionID = %s, want sess-created", session.SessionID)
	}
	if session.IsMock {
		t.Error("session should not be a mock when API succeeds")
	}
}
