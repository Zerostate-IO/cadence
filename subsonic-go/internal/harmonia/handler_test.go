package harmonia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/legend/subsonic-go/internal/config"
	"github.com/legend/subsonic-go/internal/websession"
)

func withSession(r *http.Request, username string) *http.Request {
	session := &websession.Session{
		ID:       "test-session",
		UserID:   1,
		Username: username,
	}
	ctx := websession.SetSessionContext(r.Context(), session)
	return r.WithContext(ctx)
}

func testServiceAndHandler(harmoniaHandler http.HandlerFunc) (*Service, *Handler, *httptest.Server) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/integration/v1/health" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok", Version: "1.0.0"})
			return
		}
		if harmoniaHandler != nil {
			harmoniaHandler(w, r)
		}
	}))

	cfg := config.HarmoniaConfig{
		Enabled:             true,
		BaseURL:             server.URL,
		IntegrationToken:    "test-token",
		HTTPTimeout:         5 * time.Second,
		ConnectTimeout:      2 * time.Second,
		RetryCount:          0,
		HealthCheckInterval: 1 * time.Hour,
	}

	svc := NewService(cfg)
	svc.checkHealth(context.Background())
	handler := NewHandler(svc)

	return svc, handler, server
}

func TestHandler_Search_ForwardsCursor(t *testing.T) {
	receivedCursor := ""

	_, handler, server := testServiceAndHandler(func(w http.ResponseWriter, r *http.Request) {
		receivedCursor = r.URL.Query().Get("cursor")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SearchResponse{
			Items:   []SearchItem{},
			Total:   0,
			Cursor:  "next_page_token",
			HasMore: false,
		})
	})
	defer server.Close()

	req := httptest.NewRequest("GET", "/api/harmonia/search?q=pink+floyd&cursor=eyJvZmZzZXQiOjJ9", nil)
	req = withSession(req, "family_dad")
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if receivedCursor != "eyJvZmZzZXQiOjJ9" {
		t.Errorf("expected cursor=eyJvZmZzZXQiOjJ9 to be forwarded, got %q", receivedCursor)
	}

	var resp SearchResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.Cursor != "next_page_token" {
		t.Errorf("expected response cursor=next_page_token, got %q", resp.Cursor)
	}
}

func TestHandler_Search_NoCursor(t *testing.T) {
	receivedCursor := "SENTINEL_UNSET"

	_, handler, server := testServiceAndHandler(func(w http.ResponseWriter, r *http.Request) {
		receivedCursor = r.URL.Query().Get("cursor")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SearchResponse{
			Items:   []SearchItem{{ProviderID: "mbid_1", Title: "Test"}},
			Total:   1,
			HasMore: false,
		})
	})
	defer server.Close()

	req := httptest.NewRequest("GET", "/api/harmonia/search?q=test&type=album&limit=10", nil)
	req = withSession(req, "family_dad")
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if receivedCursor != "" {
		t.Errorf("expected empty cursor when not provided, got %q", receivedCursor)
	}
}

func TestHandler_Search_RequiresAuth(t *testing.T) {
	_, handler, server := testServiceAndHandler(nil)
	defer server.Close()

	req := httptest.NewRequest("GET", "/api/harmonia/search?q=test", nil)
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 without session, got %d", rec.Code)
	}
}

func TestHandler_Search_ShortQuery(t *testing.T) {
	_, handler, server := testServiceAndHandler(nil)
	defer server.Close()

	req := httptest.NewRequest("GET", "/api/harmonia/search?q=a", nil)
	req = withSession(req, "family_dad")
	rec := httptest.NewRecorder()

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for short query, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "at least 2 characters") {
		t.Errorf("expected query length error message, got: %s", rec.Body.String())
	}
}
