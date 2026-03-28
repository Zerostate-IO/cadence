package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockUserLookup struct {
	password string
	valid    bool
	err      error
}

func (m *mockUserLookup) GetUserPassword(username string) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.password, nil
}

func (m *mockUserLookup) ValidatePassword(username, password string) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return m.valid, nil
}

func TestExtractEndpoint(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"/rest/ping.view", "ping"},
		{"/rest/ping", "ping"},
		{"/rest/getMusicFolders.view", "getMusicFolders"},
		{"/rest/getMusicFolders", "getMusicFolders"},
		{"/rest/getIndexes.view", "getIndexes"},
		{"/rest/stream.view", "stream"},
		{"/other/path", "/other/path"},
		{"/rest/", ""},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			got := extractEndpoint(req)
			if got != tt.expected {
				t.Errorf("extractEndpoint(%q) = %q, want %q", tt.path, got, tt.expected)
			}
		})
	}
}

func TestMiddleware_SkipAuthEndpoints(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{},
		SkipAuth: map[string]bool{
			"ping": true,
		},
	}

	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest("GET", "/rest/ping.view", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("ping endpoint should skip auth, got status %d", rec.Code)
	}
}

func TestMiddleware_MissingParameters(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "test", valid: true},
	}

	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for missing params")
	}))

	tests := []struct {
		name   string
		path   string
		params string
	}{
		{"missing all params", "/rest/getMusicFolders.view", ""},
		{"missing password", "/rest/getMusicFolders.view", "?u=test&v=1.13.0&c=testclient"},
		{"missing username", "/rest/getMusicFolders.view", "?p=pass&v=1.13.0&c=testclient"},
		{"missing version", "/rest/getMusicFolders.view", "?u=test&p=pass&c=testclient"},
		{"missing client", "/rest/getMusicFolders.view", "?u=test&p=pass&v=1.13.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path+tt.params, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("expected 200 OK with error response, got %d", rec.Code)
			}

			body := rec.Body.String()
			if body == "" {
				t.Error("expected error response body")
			}
			if !contains(body, "10") {
				t.Errorf("expected error code 10 (missing parameter), got: %s", body)
			}
		})
	}
}

func TestMiddleware_VersionMismatch(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "test", valid: true},
	}

	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for version mismatch")
	}))

	tests := []struct {
		name         string
		version      string
		expectedCode string
	}{
		{"server too old - newer major", "2.0.0", "30"},
		{"server too old - same major newer minor", "1.15.0", "30"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/rest/getMusicFolders.view?u=test&p=pass&v=" + tt.version + "&c=testclient"
			req := httptest.NewRequest("GET", path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			body := rec.Body.String()
			if !contains(body, tt.expectedCode) {
				t.Errorf("expected error code %s, got: %s", tt.expectedCode, body)
			}
		})
	}
}

func TestMiddleware_ClientTooOld(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "test", valid: true},
	}

	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for version mismatch")
	}))

	path := "/rest/getMusicFolders.view?u=test&p=pass&v=0.5.0&c=testclient"
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !contains(body, "20") {
		t.Errorf("expected error code 20 (client too old), got: %s", body)
	}
}

func TestMiddleware_VersionCompatible(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "testpass", valid: true},
	}

	var called bool
	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	tests := []string{
		"1.0.0",
		"1.12.0",
		"1.13.0",
	}

	for _, version := range tests {
		t.Run("version_"+version, func(t *testing.T) {
			called = false
			path := "/rest/getMusicFolders.view?u=test&p=testpass&v=" + version + "&c=testclient"
			req := httptest.NewRequest("GET", path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if !called {
				t.Errorf("version %s should be compatible with server 1.13.0", version)
			}
		})
	}
}

func TestMiddleware_AuthFailure(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "test", valid: false},
	}

	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for auth failure")
	}))

	req := httptest.NewRequest("GET", "/rest/getMusicFolders.view?u=test&p=wrong&v=1.13.0&c=testclient", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !contains(body, "40") {
		t.Errorf("expected error code 40 (not authenticated), got: %s", body)
	}
}

func TestMiddleware_SuccessfulAuth(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "testpass", valid: true},
	}

	var capturedUsername string
	var capturedClient string

	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedUsername = GetUsername(r.Context())
		capturedClient = GetClient(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/rest/getMusicFolders.view?u=testuser&p=testpass&v=1.13.0&c=myclient", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rec.Code)
	}
	if capturedUsername != "testuser" {
		t.Errorf("expected username 'testuser', got %q", capturedUsername)
	}
	if capturedClient != "myclient" {
		t.Errorf("expected client 'myclient', got %q", capturedClient)
	}
}

func TestMiddleware_TokenAuth(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "testpass", valid: true},
	}

	var capturedUsername string
	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedUsername = GetUsername(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	token := ComputeToken("testpass", "mysalt")
	path := "/rest/getMusicFolders.view?u=testuser&t=" + token + "&s=mysalt&v=1.13.0&c=myclient"
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rec.Code)
	}
	if capturedUsername != "testuser" {
		t.Errorf("expected username 'testuser', got %q", capturedUsername)
	}
}

func TestMiddleware_TokenAuthFailure(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "testpass", valid: true},
	}

	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for bad token")
	}))

	path := "/rest/getMusicFolders.view?u=testuser&t=badtoken&s=mysalt&v=1.13.0&c=myclient"
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !contains(body, "40") {
		t.Errorf("expected error code 40 (not authenticated), got: %s", body)
	}
}

func TestMiddleware_EncodedPassword(t *testing.T) {
	cfg := MiddlewareConfig{
		UserLookup: &mockUserLookup{password: "testpass", valid: true},
	}

	var capturedUsername string
	handler := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedUsername = GetUsername(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	// "enc:" + hex("testpass") = "enc:7465737470617373"
	path := "/rest/getMusicFolders.view?u=testuser&p=enc:7465737470617373&v=1.13.0&c=myclient"
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rec.Code)
	}
	if capturedUsername != "testuser" {
		t.Errorf("expected username 'testuser', got %q", capturedUsername)
	}
}

func TestGetUsername_EmptyContext(t *testing.T) {
	ctx := context.Background()
	username := GetUsername(ctx)
	if username != "" {
		t.Errorf("expected empty username, got %q", username)
	}
}

func TestGetClient_EmptyContext(t *testing.T) {
	ctx := context.Background()
	client := GetClient(ctx)
	if client != "" {
		t.Errorf("expected empty client, got %q", client)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
