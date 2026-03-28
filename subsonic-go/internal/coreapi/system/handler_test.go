package system

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/legend/subsonic-go/internal/coreapi/response"
)

const fixtureBasePath = "../../../testdata/contract/rest"

// loadFixture loads a golden fixture file from the testdata directory.
func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join(fixtureBasePath, name+"-response.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to load fixture %s: %v", name, err)
	}
	return data
}

// normalizeXML removes XML declaration and normalizes whitespace for comparison.
func normalizeXML(xmlContent []byte) []byte {
	// Remove XML declaration
	content := strings.TrimSpace(string(xmlContent))
	lines := strings.Split(content, "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "<?xml") && !strings.HasPrefix(trimmed, "<!--") {
			result = append(result, trimmed)
		}
	}
	// Remove comment blocks
	var final []string
	inComment := false
	for _, line := range result {
		if strings.HasPrefix(line, "<!--") {
			inComment = true
		}
		if !inComment && line != "" {
			final = append(final, line)
		}
		if strings.HasSuffix(line, "-->") {
			inComment = false
		}
	}
	return []byte(strings.Join(final, "\n"))
}

func TestNewHandler(t *testing.T) {
	h := NewHandler()
	if h == nil {
		t.Error("expected non-nil handler")
	}
	if h.Email == "" {
		t.Error("expected non-empty email")
	}
}

func TestPing(t *testing.T) {
	h := NewHandler()

	req := httptest.NewRequest("GET", "/rest/ping.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.Ping(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok' in response, got: %s", body)
	}
	if !strings.Contains(body, `version="1.13.0"`) {
		t.Errorf("expected version='1.13.0' in response, got: %s", body)
	}
}

func TestGetLicense(t *testing.T) {
	h := NewHandler()
	h.Email = "test@example.com"

	req := httptest.NewRequest("GET", "/rest/getLicense.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetLicense(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok' in response, got: %s", body)
	}
	if !strings.Contains(body, `<license`) {
		t.Errorf("expected license element in response, got: %s", body)
	}
	if !strings.Contains(body, `valid="true"`) {
		t.Errorf("expected valid='true' in response, got: %s", body)
	}
	if !strings.Contains(body, `email="test@example.com"`) {
		t.Errorf("expected email in response, got: %s", body)
	}
	if !strings.Contains(body, "licenseExpires") {
		t.Errorf("expected licenseExpires in response, got: %s", body)
	}
	if !strings.Contains(body, "trialExpires") {
		t.Errorf("expected trialExpires in response, got: %s", body)
	}
}

func TestLicenseResponse_XMLEncoding(t *testing.T) {
	resp := response.LicenseResponse{
		BaseResponse: response.NewSuccessResponse(),
		License: &response.License{
			Email:          "test@example.com",
			Valid:          true,
			LicenseExpires: "2099-12-31T23:59:59",
			TrialExpires:   "2099-12-31T23:59:59",
		},
	}

	data, err := xml.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	xmlStr := string(data)
	if !strings.Contains(xmlStr, `<subsonic-response`) {
		t.Error("expected subsonic-response element")
	}
	if !strings.Contains(xmlStr, `<license email="test@example.com"`) {
		t.Error("expected license element with email attribute")
	}
	if !strings.Contains(xmlStr, `valid="true"`) {
		t.Error("expected valid attribute")
	}
}

func TestPingResponse_XMLEncoding(t *testing.T) {
	resp := response.NewSuccessResponse()

	data, err := xml.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	xmlStr := string(data)
	if !strings.Contains(xmlStr, `status="ok"`) {
		t.Error("expected status='ok'")
	}
	if !strings.Contains(xmlStr, `version="1.13.0"`) {
		t.Error("expected version='1.13.0'")
	}
	if !strings.Contains(xmlStr, "http://subsonic.org/restapi") {
		t.Error("expected subsonic xmlns")
	}
}

func TestHandler_Interface(t *testing.T) {
	h := &Handler{}

	var _ interface {
		Ping(http.ResponseWriter, *http.Request)
		GetLicense(http.ResponseWriter, *http.Request)
	} = h
}

// Fixture-backed contract tests

func TestPing_ContractAgainstFixture(t *testing.T) {
	fixture := loadFixture(t, "ping")
	expectedNorm := normalizeXML(fixture)

	h := NewHandler()
	req := httptest.NewRequest("GET", "/rest/ping.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.Ping(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	actualNorm := normalizeXML(rec.Body.Bytes())

	var expectedResp, actualResp struct {
		XMLName xml.Name `xml:"subsonic-response"`
		Status  string   `xml:"status,attr"`
		Version string   `xml:"version,attr"`
	}

	if err := xml.Unmarshal(expectedNorm, &expectedResp); err != nil {
		t.Fatalf("failed to parse fixture XML: %v", err)
	}
	if err := xml.Unmarshal(actualNorm, &actualResp); err != nil {
		t.Fatalf("failed to parse response XML: %v", err)
	}

	if actualResp.Status != expectedResp.Status {
		t.Errorf("expected status=%q, got %q", expectedResp.Status, actualResp.Status)
	}
	if actualResp.Version != expectedResp.Version {
		t.Errorf("expected version=%q, got %q", expectedResp.Version, actualResp.Version)
	}
}

func TestGetLicense_ContractAgainstFixture(t *testing.T) {
	fixture := loadFixture(t, "getLicense")
	expectedNorm := normalizeXML(fixture)

	h := NewHandler()
	h.Email = "user@example.com"
	req := httptest.NewRequest("GET", "/rest/getLicense.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetLicense(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	actualNorm := normalizeXML(rec.Body.Bytes())

	var expectedResp, actualResp struct {
		XMLName xml.Name `xml:"subsonic-response"`
		Status  string   `xml:"status,attr"`
		Version string   `xml:"version,attr"`
		License struct {
			Email          string `xml:"email,attr"`
			Valid          bool   `xml:"valid,attr"`
			LicenseExpires string `xml:"licenseExpires,attr"`
			TrialExpires   string `xml:"trialExpires,attr"`
		} `xml:"license"`
	}

	if err := xml.Unmarshal(expectedNorm, &expectedResp); err != nil {
		t.Fatalf("failed to parse fixture XML: %v", err)
	}
	if err := xml.Unmarshal(actualNorm, &actualResp); err != nil {
		t.Fatalf("failed to parse response XML: %v", err)
	}

	if actualResp.Status != expectedResp.Status {
		t.Errorf("expected status=%q, got %q", expectedResp.Status, actualResp.Status)
	}
	if actualResp.Version != expectedResp.Version {
		t.Errorf("expected version=%q, got %q", expectedResp.Version, actualResp.Version)
	}
	if actualResp.License.Email != expectedResp.License.Email {
		t.Errorf("expected license.email=%q, got %q", expectedResp.License.Email, actualResp.License.Email)
	}
	if actualResp.License.Valid != expectedResp.License.Valid {
		t.Errorf("expected license.valid=%v, got %v", expectedResp.License.Valid, actualResp.License.Valid)
	}
}
