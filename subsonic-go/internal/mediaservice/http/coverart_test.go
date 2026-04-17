package http

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
)

func wrapInternalAuth(handler http.Handler) http.Handler {
	return authctx.RequireAuth(authctx.Middleware(handler))
}

// mockCoverArtLookup implements CoverArtLookup for testing
type mockCoverArtLookup struct {
	mediaInfo    *contracts.MediaInfo
	coverArtInfo *contracts.CoverArtInfo
	mediaErr     error
	coverArtErr  error
}

func (m *mockCoverArtLookup) GetMediaInfo(id int64) (*contracts.MediaInfo, error) {
	if m.mediaErr != nil {
		return nil, m.mediaErr
	}
	return m.mediaInfo, nil
}

func (m *mockCoverArtLookup) GetCoverArtInfo(entityType string, entityID int64) (*contracts.CoverArtInfo, error) {
	if m.coverArtErr != nil {
		return nil, m.coverArtErr
	}
	return m.coverArtInfo, nil
}

// createTestImage creates a minimal valid JPEG file for testing
func createTestImage(t *testing.T) (string, func()) {
	t.Helper()
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "cover.jpg")
	// Minimal JPEG header (1x1 pixel)
	jpegData := []byte{
		0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01,
		0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0xFF, 0xDB, 0x00, 0x43,
		0x00, 0x08, 0x06, 0x06, 0x07, 0x06, 0x05, 0x08, 0x07, 0x07, 0x07, 0x09,
		0x09, 0x08, 0x0A, 0x0C, 0x14, 0x0D, 0x0C, 0x0B, 0x0B, 0x0C, 0x19, 0x12,
		0x13, 0x0F, 0x14, 0x1D, 0x1A, 0x1F, 0x1E, 0x1D, 0x1A, 0x1C, 0x1C, 0x20,
		0x24, 0x2E, 0x27, 0x20, 0x22, 0x2C, 0x23, 0x1C, 0x1C, 0x28, 0x37, 0x29,
		0x2C, 0x30, 0x31, 0x34, 0x34, 0x34, 0x1F, 0x27, 0x39, 0x3D, 0x38, 0x32,
		0x3C, 0x2E, 0x33, 0x34, 0x32, 0xFF, 0xC0, 0x00, 0x0B, 0x08, 0x00, 0x01,
		0x00, 0x01, 0x01, 0x01, 0x11, 0x00, 0xFF, 0xC4, 0x00, 0x1F, 0x00, 0x00,
		0x01, 0x05, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08,
		0x09, 0x0A, 0x0B, 0xFF, 0xC4, 0x00, 0xB5, 0x10, 0x00, 0x02, 0x01, 0x03,
		0x03, 0x02, 0x04, 0x03, 0x05, 0x05, 0x04, 0x04, 0x00, 0x00, 0x01, 0x7D,
		0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12, 0x21, 0x31, 0x41, 0x06,
		0x13, 0x51, 0x61, 0x07, 0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xA1, 0x08,
		0x23, 0x42, 0xB1, 0xC1, 0x15, 0x52, 0xD1, 0xF0, 0x24, 0x33, 0x62, 0x72,
		0x82, 0x09, 0x0A, 0x16, 0x17, 0x18, 0x19, 0x1A, 0x25, 0x26, 0x27, 0x28,
		0x29, 0x2A, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3A, 0x43, 0x44, 0x45,
		0x46, 0x47, 0x48, 0x49, 0x4A, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59,
		0x5A, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6A, 0x73, 0x74, 0x75,
		0x76, 0x77, 0x78, 0x79, 0x7A, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89,
		0x8A, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9A, 0xA2, 0xA3,
		0xA4, 0xA5, 0xA6, 0xA7, 0xA8, 0xA9, 0xAA, 0xB2, 0xB3, 0xB4, 0xB5, 0xB6,
		0xB7, 0xB8, 0xB9, 0xBA, 0xC2, 0xC3, 0xC4, 0xC5, 0xC6, 0xC7, 0xC8, 0xC9,
		0xCA, 0xD2, 0xD3, 0xD4, 0xD5, 0xD6, 0xD7, 0xD8, 0xD9, 0xDA, 0xE1, 0xE2,
		0xE3, 0xE4, 0xE5, 0xE6, 0xE7, 0xE8, 0xE9, 0xEA, 0xF1, 0xF2, 0xF3, 0xF4,
		0xF5, 0xF6, 0xF7, 0xF8, 0xF9, 0xFA, 0xFF, 0xDA, 0x00, 0x08, 0x01, 0x01,
		0x00, 0x00, 0x3F, 0x00, 0xFB, 0xD5, 0xDB, 0x20, 0xB8, 0xE3, 0x9E, 0x76,
		0xEB, 0x1D, 0xFF, 0xD9,
	}
	if err := os.WriteFile(tmpFile, jpegData, 0644); err != nil {
		t.Fatalf("failed to create test image: %v", err)
	}
	return tmpFile, func() {}
}

func TestCoverArtHandler_MissingID(t *testing.T) {
	lookup := &mockCoverArtLookup{}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCoverArtHandler_InvalidID(t *testing.T) {
	lookup := &mockCoverArtLookup{}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=invalid", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCoverArtHandler_MediaNotFound(t *testing.T) {
	lookup := &mockCoverArtLookup{mediaErr: errors.New("not found")}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCoverArtHandler_EntityNotFound(t *testing.T) {
	lookup := &mockCoverArtLookup{coverArtErr: errors.New("not found")}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=123&type=album", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCoverArtHandler_MissingCoverArt_ReturnsPlaceholder(t *testing.T) {
	lookup := &mockCoverArtLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:   123,
			Path: "/nonexistent/file.mp3",
		},
	}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	// Should return placeholder with 200 status
	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Should return SVG content type
	ct := rec.Header().Get("Content-Type")
	if ct != "image/svg+xml" {
		t.Errorf("expected Content-Type image/svg+xml, got %s", ct)
	}

	// Body should be SVG
	body := rec.Body.String()
	if !strings.Contains(body, "svg") {
		t.Errorf("expected SVG placeholder, got: %s", body)
	}
}

func TestCoverArtHandler_EntityMissingCoverArt_ReturnsPlaceholder(t *testing.T) {
	lookup := &mockCoverArtLookup{
		coverArtInfo: &contracts.CoverArtInfo{
			ID:           456,
			CoverArtPath: "", // Empty path = no cover art
		},
	}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=456&type=album", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	// Should return placeholder with 200 status
	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Should return SVG content type
	ct := rec.Header().Get("Content-Type")
	if ct != "image/svg+xml" {
		t.Errorf("expected Content-Type image/svg+xml, got %s", ct)
	}
}

func TestCoverArtHandler_CoverArtFileNotFound_ReturnsPlaceholder(t *testing.T) {
	lookup := &mockCoverArtLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:           123,
			CoverArtPath: "/nonexistent/cover.jpg",
		},
	}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	// Should return placeholder with 200 status
	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "image/svg+xml" {
		t.Errorf("expected Content-Type image/svg+xml, got %s", ct)
	}
}

func TestCoverArtHandler_ExistingCoverArt(t *testing.T) {
	coverPath, cleanup := createTestImage(t)
	defer cleanup()

	lookup := &mockCoverArtLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:           123,
			CoverArtPath: coverPath,
		},
	}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Should return JPEG content type
	ct := rec.Header().Get("Content-Type")
	if ct != "image/jpeg" {
		t.Errorf("expected Content-Type image/jpeg, got %s", ct)
	}

	// Cache-Control should be set
	cc := rec.Header().Get("Cache-Control")
	if !strings.Contains(cc, "max-age") {
		t.Errorf("expected Cache-Control with max-age, got %s", cc)
	}
}

func TestCoverArtHandler_HeadRequest(t *testing.T) {
	coverPath, cleanup := createTestImage(t)
	defer cleanup()

	lookup := &mockCoverArtLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:           123,
			CoverArtPath: coverPath,
		},
	}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodHead, "/internal/coverArt?id=123", nil)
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

	// Content-Type should still be set
	ct := rec.Header().Get("Content-Type")
	if ct != "image/jpeg" {
		t.Errorf("expected Content-Type image/jpeg, got %s", ct)
	}
}

func TestCoverArtHandler_HeadRequest_MissingCoverArt(t *testing.T) {
	lookup := &mockCoverArtLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:   123,
			Path: "/nonexistent.mp3",
		},
	}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodHead, "/internal/coverArt?id=123", nil)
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

	// Should return SVG content type for placeholder
	ct := rec.Header().Get("Content-Type")
	if ct != "image/svg+xml" {
		t.Errorf("expected Content-Type image/svg+xml, got %s", ct)
	}
}

func TestCoverArtHandler_WithSize(t *testing.T) {
	coverPath, cleanup := createTestImage(t)
	defer cleanup()

	lookup := &mockCoverArtLookup{
		mediaInfo: &contracts.MediaInfo{
			ID:           123,
			CoverArtPath: coverPath,
		},
	}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=123&size=100", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Resized image should still be JPEG
	ct := rec.Header().Get("Content-Type")
	if ct != "image/jpeg" {
		t.Errorf("expected Content-Type image/jpeg, got %s", ct)
	}
}

func TestCoverArtHandler_MethodNotAllowed(t *testing.T) {
	lookup := &mockCoverArtLookup{}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodPost, "/internal/coverArt?id=123", nil)
	req.Header.Set(authCtxHeaders["username"], "testuser")
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestCoverArtHandler_RequiresInternalAuth(t *testing.T) {
	lookup := &mockCoverArtLookup{}
	handler := NewCoverArtHandler(lookup)

	req := httptest.NewRequest(http.MethodGet, "/internal/coverArt?id=123", nil)
	rec := httptest.NewRecorder()

	wrapInternalAuth(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	body, _ := io.ReadAll(rec.Body)
	if !strings.Contains(string(body), "missing internal auth context") {
		t.Fatalf("expected missing auth error, got: %s", string(body))
	}
}
