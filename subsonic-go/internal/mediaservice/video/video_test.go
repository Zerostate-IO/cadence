package video

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
	"github.com/legend/subsonic-go/internal/mediaservice/transcode"
)

type mockVideoLookup struct {
	media *contracts.MediaInfo
	err   error
}

func (m *mockVideoLookup) GetMediaInfo(id int64) (*contracts.MediaInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.media, nil
}

func TestStreamHandler_MissingID(t *testing.T) {
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewStreamHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/video/stream", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestStreamHandler_InvalidID(t *testing.T) {
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewStreamHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/video/stream?id=invalid", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestStreamHandler_MediaNotFound(t *testing.T) {
	lookup := &mockVideoLookup{err: errors.New("not found")}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewStreamHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/video/stream?id=123", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestStreamHandler_NotAVideo(t *testing.T) {
	lookup := &mockVideoLookup{
		media: &contracts.MediaInfo{
			ID:      123,
			IsVideo: false,
		},
	}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewStreamHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/video/stream?id=123", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestStreamHandler_MethodNotAllowed(t *testing.T) {
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewStreamHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodPost, "/internal/video/stream?id=123", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestTranscodeHandler_MissingID(t *testing.T) {
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewTranscodeHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/transcode", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestTranscodeHandler_InvalidID(t *testing.T) {
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewTranscodeHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/transcode?id=invalid", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestTranscodeHandler_MediaNotFound(t *testing.T) {
	lookup := &mockVideoLookup{err: errors.New("not found")}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewTranscodeHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/transcode?id=123&format=mp3", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestTranscodeHandler_UnsupportedFormat(t *testing.T) {
	lookup := &mockVideoLookup{
		media: &contracts.MediaInfo{
			ID:     123,
			Format: "flac",
		},
	}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewTranscodeHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodGet, "/internal/transcode?id=123&format=invalid_format", nil)
	req = req.WithContext(context.WithValue(req.Context(), authctx.UsernameKey, "test"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestTranscodeHandler_MethodNotAllowed(t *testing.T) {
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewTranscodeHandler(lookup, orchestrator)

	req := httptest.NewRequest(http.MethodPost, "/internal/transcode?id=123", nil)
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

func TestIsTranscoderNotFoundError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"nil error", nil, false},
		{"transcoder not found", &transcode.TranscoderNotFoundError{Transcoder: "ffmpeg"}, true},
		{"other error", errors.New("some error"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isTranscoderNotFoundError(tt.err)
			if result != tt.expected {
				t.Errorf("isTranscoderNotFoundError(%v) = %v, want %v", tt.err, result, tt.expected)
			}
		})
	}
}

func TestIsFormatSupported(t *testing.T) {
	tests := []struct {
		name     string
		formats  []string
		format   string
		expected bool
	}{
		{"supported", []string{"flac", "m4a", "ogg"}, "flac", true},
		{"not supported", []string{"flac", "m4a", "ogg"}, "wav", false},
		{"case insensitive", []string{"FLAC", "M4A"}, "flac", true},
		{"empty list", []string{}, "flac", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isFormatSupported(tt.formats, tt.format)
			if result != tt.expected {
				t.Errorf("isFormatSupported(%v, %q) = %v, want %v", tt.formats, tt.format, result, tt.expected)
			}
		})
	}
}

func TestGetMimeType(t *testing.T) {
	tests := []struct {
		format   string
		expected string
	}{
		{"mp3", "audio/mpeg"},
		{"flac", "audio/flac"},
		{"ogg", "audio/ogg"},
		{"m4a", "audio/mp4"},
		{"aac", "audio/aac"},
		{"wav", "audio/wav"},
		{"opus", "audio/opus"},
		{"ts", "video/MP2T"},
		{"mp4", "video/mp4"},
		{"mkv", "video/x-matroska"},
		{"webm", "video/webm"},
		{"unknown", "application/octet-stream"},
		{"MP3", "audio/mpeg"},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			result := getMimeType(tt.format)
			if result != tt.expected {
				t.Errorf("getMimeType(%q) = %q, want %q", tt.format, result, tt.expected)
			}
		})
	}
}

func TestNewStreamHandler(t *testing.T) {
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewStreamHandler(lookup, orchestrator)

	if handler == nil {
		t.Fatal("NewStreamHandler returned nil")
	}
	if handler.mediaLookup != lookup {
		t.Error("mediaLookup not set correctly")
	}
	if handler.orchestrator != orchestrator {
		t.Error("orchestrator not set correctly")
	}
}

func TestNewTranscodeHandler(t *testing.T) {
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())
	handler := NewTranscodeHandler(lookup, orchestrator)

	if handler == nil {
		t.Fatal("NewTranscodeHandler returned nil")
	}
	if handler.mediaLookup != lookup {
		t.Error("mediaLookup not set correctly")
	}
	if handler.orchestrator != orchestrator {
		t.Error("orchestrator not set correctly")
	}
	if handler.profiles == nil {
		t.Error("profiles map should be initialized")
	}
	if _, ok := handler.profiles["mp3"]; !ok {
		t.Error("mp3 profile should exist")
	}
	if _, ok := handler.profiles["raw"]; !ok {
		t.Error("raw profile should exist")
	}
}

func TestRegisterVideoHandlers(t *testing.T) {
	mux := http.NewServeMux()
	lookup := &mockVideoLookup{}
	orchestrator := transcode.NewOrchestrator(transcode.DefaultConfig())

	RegisterVideoHandlers(mux, lookup, orchestrator)

	patterns := []string{
		"/internal/video/stream",
		"/internal/transcode",
	}

	for _, pattern := range patterns {
		req := httptest.NewRequest(http.MethodGet, pattern, nil)
		_, pattern := mux.Handler(req)
		if pattern == "" {
			t.Errorf("pattern %s not registered", pattern)
		}
	}
}
