package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
)

// mockMediaLookup implements MediaLookup for testing
type mockMediaLookup struct {
	mediaInfo *contracts.MediaInfo
	err       error
}

func (m *mockMediaLookup) GetMediaInfo(id int64) (*contracts.MediaInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.mediaInfo, nil
}

// createTestFile creates a temporary test file with the given content
func createTestFile(t *testing.T, content []byte) (string, func()) {
	t.Helper()
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.mp3")
	if err := os.WriteFile(tmpFile, content, 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	return tmpFile, func() {}
}

func TestStreamHandler_MissingID(t *testing.T) {
	lookup := &mockMediaLookup{}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/stream", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	// Wrap with auth middleware
	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestStreamHandler_InvalidID(t *testing.T) {
	lookup := &mockMediaLookup{}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/stream?id=invalid", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestStreamHandler_MediaNotFound(t *testing.T) {
	lookup := &mockMediaLookup{err: errors.New("not found")}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/stream?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestStreamHandler_MediaFileNotFound(t *testing.T) {
	lookup := &mockMediaLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:     123,
			Path:   "/nonexistent/path/file.mp3",
			Format: "mp3",
		},
	}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/stream?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestStreamHandler_FullFile(t *testing.T) {
	// Create a test file
	content := make([]byte, 10000)
	for i := range content {
		content[i] = byte(i % 256)
	}
	tmpFile, cleanup := createTestFile(t, content)
	defer cleanup()

	lookup := &mockMediaLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:              123,
			Path:            tmpFile,
			Format:          "mp3",
			DurationSeconds: 300,
		},
	}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/stream?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Check headers
	if ct := rec.Header().Get("Content-Type"); ct != "audio/mpeg" {
		t.Errorf("expected Content-Type audio/mpeg, got %s", ct)
	}
	if ar := rec.Header().Get("Accept-Ranges"); ar != "bytes" {
		t.Errorf("expected Accept-Ranges bytes, got %s", ar)
	}
	if cl := rec.Header().Get("Content-Length"); cl != "10000" {
		t.Errorf("expected Content-Length 10000, got %s", cl)
	}
	if len(rec.Body.Bytes()) != 10000 {
		t.Errorf("expected body length 10000, got %d", len(rec.Body.Bytes()))
	}
}

func TestStreamHandler_RangeRequest(t *testing.T) {
	// Create a test file
	content := make([]byte, 10000)
	for i := range content {
		content[i] = byte(i % 256)
	}
	tmpFile, cleanup := createTestFile(t, content)
	defer cleanup()

	lookup := &mockMediaLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:     123,
			Path:   tmpFile,
			Format: "mp3",
		},
	}
	handler := NewStreamHandler(lookup)

	// Request bytes 0-1023
	req := httptest.NewRequest(http.MethodGet, "/internal/stream?id=123", nil)
	req.Header.Set("Range", "bytes=0-1023")
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusPartialContent {
		t.Errorf("expected status %d (Partial Content), got %d", http.StatusPartialContent, rec.Code)
	}

	// Check Content-Range header
	cr := rec.Header().Get("Content-Range")
	expectedCR := "bytes 0-1023/10000"
	if cr != expectedCR {
		t.Errorf("expected Content-Range %q, got %q", expectedCR, cr)
	}

	// Check Content-Length
	cl := rec.Header().Get("Content-Length")
	if cl != "1024" {
		t.Errorf("expected Content-Length 1024, got %s", cl)
	}

	// Verify body length
	if len(rec.Body.Bytes()) != 1024 {
		t.Errorf("expected body length 1024, got %d", len(rec.Body.Bytes()))
	}
}

func TestStreamHandler_RangeRequest_OpenEnded(t *testing.T) {
	content := make([]byte, 10000)
	for i := range content {
		content[i] = byte(i % 256)
	}
	tmpFile, cleanup := createTestFile(t, content)
	defer cleanup()

	lookup := &mockMediaLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:     123,
			Path:   tmpFile,
			Format: "mp3",
		},
	}
	handler := NewStreamHandler(lookup)

	// Request bytes 5000- (from 5000 to end)
	req := httptest.NewRequest(http.MethodGet, "/internal/stream?id=123", nil)
	req.Header.Set("Range", "bytes=5000-")
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusPartialContent {
		t.Errorf("expected status %d (Partial Content), got %d", http.StatusPartialContent, rec.Code)
	}

	// Check Content-Range header
	cr := rec.Header().Get("Content-Range")
	expectedCR := "bytes 5000-9999/10000"
	if cr != expectedCR {
		t.Errorf("expected Content-Range %q, got %q", expectedCR, cr)
	}

	// Verify body length (should be 5000 bytes: 10000 - 5000)
	if len(rec.Body.Bytes()) != 5000 {
		t.Errorf("expected body length 5000, got %d", len(rec.Body.Bytes()))
	}
}

func TestStreamHandler_RangeRequest_Suffix(t *testing.T) {
	content := make([]byte, 10000)
	for i := range content {
		content[i] = byte(i % 256)
	}
	tmpFile, cleanup := createTestFile(t, content)
	defer cleanup()

	lookup := &mockMediaLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:     123,
			Path:   tmpFile,
			Format: "mp3",
		},
	}
	handler := NewStreamHandler(lookup)

	// Request last 1024 bytes
	req := httptest.NewRequest(http.MethodGet, "/internal/stream?id=123", nil)
	req.Header.Set("Range", "bytes=-1024")
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusPartialContent {
		t.Errorf("expected status %d (Partial Content), got %d", http.StatusPartialContent, rec.Code)
	}

	// Check Content-Range header
	cr := rec.Header().Get("Content-Range")
	expectedCR := "bytes 8976-9999/10000"
	if cr != expectedCR {
		t.Errorf("expected Content-Range %q, got %q", expectedCR, cr)
	}

	// Verify body length
	if len(rec.Body.Bytes()) != 1024 {
		t.Errorf("expected body length 1024, got %d", len(rec.Body.Bytes()))
	}
}

func TestStreamHandler_HeadRequest(t *testing.T) {
	content := make([]byte, 10000)
	tmpFile, cleanup := createTestFile(t, content)
	defer cleanup()

	lookup := &mockMediaLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:              123,
			Path:            tmpFile,
			Format:          "mp3",
			DurationSeconds: 300,
		},
	}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodHead, "/internal/stream?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Body should be empty for HEAD
	if rec.Body.Len() != 0 {
		t.Errorf("expected empty body for HEAD request, got %d bytes", rec.Body.Len())
	}

	// Content-Length should still be set
	if cl := rec.Header().Get("Content-Length"); cl != "10000" {
		t.Errorf("expected Content-Length 10000, got %s", cl)
	}
}

func TestStreamHandler_HeadRequest_WithRange(t *testing.T) {
	content := make([]byte, 10000)
	tmpFile, cleanup := createTestFile(t, content)
	defer cleanup()

	lookup := &mockMediaLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:     123,
			Path:   tmpFile,
			Format: "mp3",
		},
	}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodHead, "/internal/stream?id=123", nil)
	req.Header.Set("Range", "bytes=0-1023")
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusPartialContent {
		t.Errorf("expected status %d (Partial Content), got %d", http.StatusPartialContent, rec.Code)
	}

	// Body should be empty for HEAD
	if rec.Body.Len() != 0 {
		t.Errorf("expected empty body for HEAD request, got %d bytes", rec.Body.Len())
	}

	// Content-Range should be set
	cr := rec.Header().Get("Content-Range")
	expectedCR := "bytes 0-1023/10000"
	if cr != expectedCR {
		t.Errorf("expected Content-Range %q, got %q", expectedCR, cr)
	}
}

func TestStreamHandler_MethodNotAllowed(t *testing.T) {
	lookup := &mockMediaLookup{}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodPost, "/internal/stream?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestDownloadHandler_FullFile(t *testing.T) {
	content := make([]byte, 5000)
	for i := range content {
		content[i] = byte(i % 256)
	}
	tmpFile, cleanup := createTestFile(t, content)
	defer cleanup()

	lookup := &mockMediaLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:     123,
			Path:   tmpFile,
			Format: "flac",
			Title:  "Test Song",
		},
	}
	handler := NewDownloadHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/download?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Check Content-Disposition
	cd := rec.Header().Get("Content-Disposition")
	expectedCD := `attachment; filename="Test Song.flac"`
	if cd != expectedCD {
		t.Errorf("expected Content-Disposition %q, got %q", expectedCD, cd)
	}

	// Verify body length
	if len(rec.Body.Bytes()) != 5000 {
		t.Errorf("expected body length 5000, got %d", len(rec.Body.Bytes()))
	}
}

func TestDownloadHandler_MediaNotFound(t *testing.T) {
	lookup := &mockMediaLookup{err: errors.New("not found")}
	handler := NewDownloadHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/download?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestStreamHandler_RequiresInternalAuth(t *testing.T) {
	lookup := &mockMediaLookup{}
	handler := NewStreamHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/stream?id=123", nil)
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestDownloadHandler_RequiresInternalAuth(t *testing.T) {
	lookup := &mockMediaLookup{}
	handler := NewDownloadHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/download?id=123", nil)
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

// Helper map for auth headers
var authCtxHeaders = map[string]string{
	"username": "X-Subsonic-Username",
	"client":   "X-Subsonic-Client",
	"request":  "X-Request-ID",
}

// Override context helper for tests that need to inject auth context directly
func contextWithAuth(r *http.Request) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, authctx.UsernameKey, "testuser")
	ctx = context.WithValue(ctx, authctx.ClientIDKey, "testclient")
	return r.WithContext(ctx)
}
