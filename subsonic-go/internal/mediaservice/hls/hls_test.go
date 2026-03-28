package hls

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
	"github.com/legend/subsonic-go/internal/mediaservice/transcode"
)

type mockMediaLookup struct {
	media *contracts.MediaInfo
	err   error
}

func (m *mockMediaLookup) GetMediaInfo(id int64) (*contracts.MediaInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.media, nil
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.SegmentURLTemplate == "" {
		t.Error("SegmentURLTemplate should not be empty")
	}
	if !strings.Contains(cfg.SegmentURLTemplate, "{id}") {
		t.Error("SegmentURLTemplate should contain {id} placeholder")
	}
	if !strings.Contains(cfg.SegmentURLTemplate, "{offset}") {
		t.Error("SegmentURLTemplate should contain {offset} placeholder")
	}
}

func TestParseBitRate(t *testing.T) {
	tests := []struct {
		input    string
		expected BitRateSpec
	}{
		{"1200", BitRateSpec{Kbps: 1200, Width: 0, Height: 0}},
		{"800", BitRateSpec{Kbps: 800, Width: 0, Height: 0}},
		{"1200@640x360", BitRateSpec{Kbps: 1200, Width: 640, Height: 360}},
		{"400@320x180", BitRateSpec{Kbps: 400, Width: 320, Height: 180}},
		{"", BitRateSpec{}},
		{"invalid", BitRateSpec{}},
		{"1200@invalid", BitRateSpec{Kbps: 1200, Width: 0, Height: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseBitRate(tt.input)
			if result != tt.expected {
				t.Errorf("parseBitRate(%q) = %+v, want %+v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParseBitRates(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []BitRateSpec
	}{
		{
			name:     "empty",
			input:    []string{},
			expected: nil,
		},
		{
			name:     "single bitrate",
			input:    []string{"1200"},
			expected: []BitRateSpec{{Kbps: 1200}},
		},
		{
			name:     "multiple bitrates",
			input:    []string{"1200", "800", "400"},
			expected: []BitRateSpec{{Kbps: 1200}, {Kbps: 800}, {Kbps: 400}},
		},
		{
			name:  "with dimensions",
			input: []string{"1200@640x360", "800@480x270"},
			expected: []BitRateSpec{
				{Kbps: 1200, Width: 640, Height: 360},
				{Kbps: 800, Width: 480, Height: 270},
			},
		},
		{
			name:     "skips invalid",
			input:    []string{"1200", "invalid", "800"},
			expected: []BitRateSpec{{Kbps: 1200}, {Kbps: 800}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseBitRates(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("parseBitRates length mismatch: got %d, want %d", len(result), len(tt.expected))
				return
			}
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("parseBitRates[%d] = %+v, want %+v", i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestPlaylistHandler_MissingID(t *testing.T) {
	lookup := &mockMediaLookup{}
	handler := NewPlaylistHandler(lookup, DefaultConfig())

	req := httptest.NewRequest(http.MethodGet, "/internal/hls/playlist", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestPlaylistHandler_InvalidID(t *testing.T) {
	lookup := &mockMediaLookup{}
	handler := NewPlaylistHandler(lookup, DefaultConfig())

	req := httptest.NewRequest(http.MethodGet, "/internal/hls/playlist?id=invalid", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestPlaylistHandler_MediaNotFound(t *testing.T) {
	lookup := &mockMediaLookup{err: errors.New("not found")}
	handler := NewPlaylistHandler(lookup, DefaultConfig())

	req := httptest.NewRequest(http.MethodGet, "/internal/hls/playlist?id=123", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestPlaylistHandler_ZeroDuration(t *testing.T) {
	lookup := &mockMediaLookup{
		media: &contracts.MediaInfo{
			ID:              123,
			DurationSeconds: 0,
		},
	}
	handler := NewPlaylistHandler(lookup, DefaultConfig())

	req := httptest.NewRequest(http.MethodGet, "/internal/hls/playlist?id=123", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestPlaylistHandler_SingleBitrate(t *testing.T) {
	lookup := &mockMediaLookup{
		media: &contracts.MediaInfo{
			ID:              123,
			DurationSeconds: 25,
		},
	}
	handler := NewPlaylistHandler(lookup, DefaultConfig())

	req := httptest.NewRequest(http.MethodGet, "/internal/hls/playlist?id=123&bitRate=1200", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "#EXTM3U") {
		t.Error("playlist should contain #EXTM3U")
	}
	if !strings.Contains(body, "#EXT-X-TARGETDURATION:10") {
		t.Error("playlist should contain target duration")
	}
	if !strings.Contains(body, "#EXT-X-ENDLIST") {
		t.Error("playlist should contain #EXT-X-ENDLIST")
	}

	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/vnd.apple.mpegurl" {
		t.Errorf("expected Content-Type application/vnd.apple.mpegurl, got %s", contentType)
	}
}

func TestPlaylistHandler_VariantPlaylist(t *testing.T) {
	lookup := &mockMediaLookup{
		media: &contracts.MediaInfo{
			ID:              123,
			DurationSeconds: 60,
		},
	}
	handler := NewPlaylistHandler(lookup, DefaultConfig())

	req := httptest.NewRequest(http.MethodGet, "/internal/hls/playlist?id=123&bitRate=1200&bitRate=800&bitRate=400", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "#EXTM3U") {
		t.Error("playlist should contain #EXTM3U")
	}
	if !strings.Contains(body, "#EXT-X-STREAM-INF") {
		t.Error("variant playlist should contain #EXT-X-STREAM-INF")
	}
	if !strings.Contains(body, "BANDWIDTH=1200000") {
		t.Error("variant playlist should contain bandwidth 1200kbps")
	}
}

func TestPlaylistHandler_MethodNotAllowed(t *testing.T) {
	lookup := &mockMediaLookup{}
	handler := NewPlaylistHandler(lookup, DefaultConfig())

	req := httptest.NewRequest(http.MethodPost, "/internal/hls/playlist?id=123", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestGeneratePlaylist_SingleBitrate(t *testing.T) {
	cfg := DefaultConfig()
	playlist := GeneratePlaylist(123, 25, []BitRateSpec{{Kbps: 1200}}, cfg)

	if !strings.Contains(playlist, "#EXTM3U") {
		t.Error("playlist should contain #EXTM3U")
	}
	if !strings.Contains(playlist, "#EXT-X-TARGETDURATION:10") {
		t.Error("playlist should contain target duration")
	}
	if !strings.Contains(playlist, "#EXTINF:") {
		t.Error("playlist should contain segment info")
	}
	if !strings.Contains(playlist, "#EXT-X-ENDLIST") {
		t.Error("playlist should contain end list marker")
	}
	if !strings.Contains(playlist, "id=123") {
		t.Error("playlist URLs should contain media id")
	}
}

func TestGeneratePlaylist_Variant(t *testing.T) {
	cfg := DefaultConfig()
	playlist := GeneratePlaylist(123, 60, []BitRateSpec{
		{Kbps: 1200},
		{Kbps: 800},
	}, cfg)

	if !strings.Contains(playlist, "#EXTM3U") {
		t.Error("playlist should contain #EXTM3U")
	}
	if !strings.Contains(playlist, "#EXT-X-STREAM-INF") {
		t.Error("variant playlist should contain stream info")
	}
	if strings.Contains(playlist, "#EXT-X-TARGETDURATION") {
		t.Error("variant playlist should NOT contain target duration (that's in child playlists)")
	}
}

func TestEstimatedSegmentCount(t *testing.T) {
	tests := []struct {
		duration int
		expected int
	}{
		{0, 0},
		{1, 1},
		{10, 1},
		{11, 2},
		{20, 2},
		{25, 3},
		{100, 10},
		{101, 11},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := EstimatedSegmentCount(tt.duration)
			if result != tt.expected {
				t.Errorf("EstimatedSegmentCount(%d) = %d, want %d", tt.duration, result, tt.expected)
			}
		})
	}
}

func TestGenerateSegmentList(t *testing.T) {
	segments := GenerateSegmentList(25, "/segment?id=123")

	if len(segments) != 3 {
		t.Errorf("expected 3 segments for 25 seconds, got %d", len(segments))
	}

	expectedOffsets := []int{0, 10, 20}
	expectedDurations := []int{10, 10, 5}

	for i, seg := range segments {
		if seg.Offset != expectedOffsets[i] {
			t.Errorf("segment[%d].Offset = %d, want %d", i, seg.Offset, expectedOffsets[i])
		}
		if seg.Duration != expectedDurations[i] {
			t.Errorf("segment[%d].Duration = %d, want %d", i, seg.Duration, expectedDurations[i])
		}
		if seg.URL == "" {
			t.Errorf("segment[%d].URL should not be empty", i)
		}
	}
}

func TestSegmentHandler_MissingID(t *testing.T) {
	lookup := &mockMediaLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewSegmentHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/hls/segment", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestSegmentHandler_MediaNotFound(t *testing.T) {
	lookup := &mockMediaLookup{err: errors.New("not found")}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewSegmentHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/hls/segment?id=123&offset=0&duration=10", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestSegmentHandler_MethodNotAllowed(t *testing.T) {
	lookup := &mockMediaLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewSegmentHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodPost, "/internal/hls/segment?id=123", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestParseIntParam(t *testing.T) {
	tests := []struct {
		input    string
		default_ int
		expected int
	}{
		{"", 10, 10},
		{"0", 10, 0},
		{"5", 10, 5},
		{"invalid", 10, 10},
		{"123", 0, 123},
	}

	for _, tt := range tests {
		result := parseIntParam(tt.input, tt.default_)
		if result != tt.expected {
			t.Errorf("parseIntParam(%q, %d) = %d, want %d", tt.input, tt.default_, result, tt.expected)
		}
	}
}

func TestBuildSegmentURL(t *testing.T) {
	cfg := Config{SegmentURLTemplate: "/seg?id={id}&offset={offset}&duration={duration}&bitrate={bitrate}"}
	handler := NewPlaylistHandler(nil, cfg)

	url := handler.buildSegmentURL(123, 10, 5, BitRateSpec{Kbps: 1200, Width: 640, Height: 360})

	if !strings.Contains(url, "id=123") {
		t.Error("URL should contain id=123")
	}
	if !strings.Contains(url, "offset=10") {
		t.Error("URL should contain offset=10")
	}
	if !strings.Contains(url, "duration=5") {
		t.Error("URL should contain duration=5")
	}
	if !strings.Contains(url, "bitrate=1200") {
		t.Error("URL should contain bitrate=1200")
	}
	if !strings.Contains(url, "size=640x360") {
		t.Error("URL should contain size=640x360")
	}
}

func TestBuildSegmentURL_NoDimensions(t *testing.T) {
	cfg := Config{SegmentURLTemplate: "/seg?id={id}"}
	handler := NewPlaylistHandler(nil, cfg)

	url := handler.buildSegmentURL(123, 0, 10, BitRateSpec{Kbps: 800})

	if strings.Contains(url, "size=") {
		t.Error("URL should NOT contain size parameter when dimensions are 0")
	}
}

func TestContextWithTimeout(t *testing.T) {
	parent := context.Background()
	ctx, cancel := ContextWithTimeout(parent)
	defer cancel()

	if ctx == nil {
		t.Error("ContextWithTimeout should return non-nil context")
	}

	deadline, ok := ctx.Deadline()
	if !ok {
		t.Error("context should have deadline")
	}
	if deadline.IsZero() {
		t.Error("deadline should not be zero")
	}
}
