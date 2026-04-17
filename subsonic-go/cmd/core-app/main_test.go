package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/coreapi/system"
)

type testUserLookup struct{}

func (testUserLookup) GetUserPassword(username string) (string, error) {
	if username == "admin" {
		return "admin", nil
	}
	return "", nil
}

func (testUserLookup) ValidatePassword(username, password string) (bool, error) {
	return username == "admin" && password == "admin", nil
}

func TestRegisterSystemRoutes_RegistersLicenseCompatibilityEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	handler := system.NewHandler()
	handler.Email = "opensource@subsonic.org"

	registerSystemRoutes(mux, handler)
	restAuth := auth.Middleware(auth.MiddlewareConfig{UserLookup: testUserLookup{}})
	routed := restAuth(mux)

	tests := []struct {
		name string
		path string
	}{
		{name: "getLicense", path: "/rest/getLicense?u=admin&p=admin&v=1.13.0&c=test&f=json"},
		{name: "getLicense.view", path: "/rest/getLicense.view?u=admin&p=admin&v=1.13.0&c=test&f=json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)

			routed.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", rec.Code)
			}

			body := rec.Body.String()
			if !strings.Contains(body, `"license"`) {
				t.Fatalf("expected license payload, got: %s", body)
			}
			if !strings.Contains(body, `"valid":true`) {
				t.Fatalf("expected always-enabled compatibility license, got: %s", body)
			}
		})
	}
}
