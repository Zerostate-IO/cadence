package auth

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteError_XML(t *testing.T) {
	req := httptest.NewRequest("GET", "/rest/ping.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, ErrNotAuthenticated)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/xml") {
		t.Errorf("expected XML content type, got %s", ct)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Errorf("expected failed status in response, got: %s", body)
	}
	if !strings.Contains(body, `code="40"`) {
		t.Errorf("expected error code 40 in response, got: %s", body)
	}
	if !strings.Contains(strings.ToLower(body), "wrong username or password") {
		t.Errorf("expected error message in response, got: %s", body)
	}
}

func TestWriteError_JSON(t *testing.T) {
	req := httptest.NewRequest("GET", "/rest/ping.view?u=test&p=pass&v=1.13.0&c=test&f=json", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, ErrMissingParameter)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		t.Errorf("expected JSON content type, got %s", ct)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `"status":"failed"`) {
		t.Errorf("expected failed status in JSON response, got: %s", body)
	}
	if !strings.Contains(body, `"code":10`) {
		t.Errorf("expected error code 10 in JSON response, got: %s", body)
	}
}

func TestWriteError_JSONP(t *testing.T) {
	req := httptest.NewRequest("GET", "/rest/ping.view?u=test&p=pass&v=1.13.0&c=test&f=jsonp&callback=myCallback", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, ErrClientTooOld)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/javascript") {
		t.Errorf("expected JavaScript content type for JSONP, got %s", ct)
	}

	body := rec.Body.String()
	if !strings.HasPrefix(body, "myCallback(") {
		t.Errorf("expected JSONP callback wrapper, got: %s", body)
	}
	if !strings.HasSuffix(body, ");") {
		t.Errorf("expected JSONP callback ending, got: %s", body)
	}
	if !strings.Contains(body, `"code":20`) {
		t.Errorf("expected error code 20 in JSONP response, got: %s", body)
	}
}

func TestWriteSuccessResponse_XML(t *testing.T) {
	req := httptest.NewRequest("GET", "/rest/ping.view?v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	WriteSuccessResponse(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected ok status in response, got: %s", body)
	}
	if !strings.Contains(body, `version="1.13.0"`) {
		t.Errorf("expected version in response, got: %s", body)
	}
}

func TestWriteSuccessResponse_JSON(t *testing.T) {
	req := httptest.NewRequest("GET", "/rest/ping.view?v=1.13.0&c=test&f=json", nil)
	rec := httptest.NewRecorder()

	WriteSuccessResponse(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `"status":"ok"`) {
		t.Errorf("expected ok status in JSON response, got: %s", body)
	}
}

func TestWriteXMLResponse_ContainsXMLHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "/rest/ping.view", nil)
	rec := httptest.NewRecorder()

	response := Response{
		Xmlns:   xmlns,
		Status:  "ok",
		Version: APIVersion,
	}

	WriteXMLResponse(rec, req, response)

	body := rec.Body.String()
	if !strings.Contains(body, `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Errorf("expected XML header in response, got: %s", body)
	}
}

func TestWriteXMLResponse_ValidXML(t *testing.T) {
	req := httptest.NewRequest("GET", "/rest/ping.view", nil)
	rec := httptest.NewRecorder()

	response := Response{
		Xmlns:   xmlns,
		Status:  "failed",
		Version: APIVersion,
		Error: &Error{
			Code:    40,
			Message: "Test error",
		},
	}

	WriteXMLResponse(rec, req, response)

	var parsed Response
	if err := xml.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Errorf("response is not valid XML: %v\nBody: %s", err, rec.Body.String())
	}

	if parsed.Status != "failed" {
		t.Errorf("expected status 'failed', got %q", parsed.Status)
	}
	if parsed.Error == nil {
		t.Fatal("expected error element")
	}
	if parsed.Error.Code != 40 {
		t.Errorf("expected error code 40, got %d", parsed.Error.Code)
	}
}

func TestWriteJSONResponse_ValidJSON(t *testing.T) {
	rec := httptest.NewRecorder()

	response := Response{
		Xmlns:   xmlns,
		Status:  "failed",
		Version: APIVersion,
		Error: &Error{
			Code:    10,
			Message: "Missing parameter",
		},
	}

	req := httptest.NewRequest("GET", "/rest/ping.view?f=json", nil)
	WriteXMLResponse(rec, req, response)

	body := rec.Body.String()
	if !strings.Contains(body, `"subsonic-response"`) {
		t.Errorf("expected subsonic-response root in JSON, got: %s", body)
	}
	if !strings.Contains(body, `"error"`) {
		t.Errorf("expected error element in JSON, got: %s", body)
	}
}

func TestErrorToCode_AllCodes(t *testing.T) {
	tests := []struct {
		err      error
		expected ErrorCode
	}{
		{ErrMissingParameter, CodeMissingParameter},
		{ErrClientTooOld, CodeClientTooOld},
		{ErrServerTooOld, CodeServerTooOld},
		{ErrNotAuthenticated, CodeNotAuthenticated},
		{ErrNotAuthorized, CodeNotAuthorized},
		{ErrNotLicensed, CodeNotLicensed},
		{ErrNotFound, CodeNotFound},
		{nil, CodeGeneric},
	}

	for _, tt := range tests {
		code := ErrorToCode(tt.err)
		if code != tt.expected {
			t.Errorf("ErrorToCode(%v) = %d, want %d", tt.err, code, tt.expected)
		}
	}
}

func TestErrorCode_ErrorMessage(t *testing.T) {
	tests := []struct {
		code     ErrorCode
		contains string
	}{
		{CodeMissingParameter, "missing"},
		{CodeClientTooOld, "upgrade"},
		{CodeServerTooOld, "upgrade"},
		{CodeNotAuthenticated, "username or password"},
		{CodeNotAuthorized, "not authorized"},
		{CodeNotLicensed, "trial"},
		{CodeNotFound, "not found"},
		{CodeGeneric, "generic"},
	}

	for _, tt := range tests {
		msg := tt.code.ErrorMessage()
		if !strings.Contains(strings.ToLower(msg), tt.contains) {
			t.Errorf("ErrorMessage(%d) = %q, should contain %q", tt.code, msg, tt.contains)
		}
	}
}
