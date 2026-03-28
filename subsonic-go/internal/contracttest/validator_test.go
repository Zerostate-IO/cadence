package contracttest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidator_ValidateXML_WellFormed(t *testing.T) {
	v := NewValidator()

	validXML := `<subsonic-response xmlns="http://subsonic.org/restapi" status="ok" version="1.13.0">
		<musicFolders>
			<musicFolder id="0" name="Music"/>
		</musicFolders>
	</subsonic-response>`

	result, err := v.ValidateXML([]byte(validXML), "test")
	if err != nil {
		t.Fatalf("ValidateXML returned error: %v", err)
	}

	if !result.Valid {
		t.Errorf("Expected valid XML to pass, got errors: %v", result.Errors)
	}
}

func TestValidator_ValidateXML_Malformed(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name    string
		xml     string
		wantErr bool
	}{
		{
			name:    "unclosed tag",
			xml:     `<subsonic-response xmlns="http://subsonic.org/restapi" status="ok" version="1.13.0"><musicFolders>`,
			wantErr: true,
		},
		{
			name:    "invalid attribute syntax",
			xml:     `<subsonic-response xmlns="http://subsonic.org/restapi" status=ok version="1.13.0"></subsonic-response>`,
			wantErr: true,
		},
		{
			name:    "empty document",
			xml:     ``,
			wantErr: true,
		},
		{
			name:    "invalid root element",
			xml:     `<invalid></invalid>`,
			wantErr: false, // Well-formed, just not schema-valid
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := v.ValidateXML([]byte(tt.xml), tt.name)
			if err != nil {
				t.Fatalf("ValidateXML returned error: %v", err)
			}

			// For malformed XML, we expect the result to be invalid
			// (either due to well-formedness or XSD schema validation failure)
			if tt.wantErr && result.Valid {
				t.Errorf("Expected invalid result for %s, got valid", tt.name)
			}
		})
	}
}

func TestValidator_CheckMalformed(t *testing.T) {
	v := NewValidator()

	err := v.CheckMalformed()
	if err != nil {
		t.Errorf("CheckMalformed failed: %v", err)
	}
}

func TestValidator_ValidateFixture_Existing(t *testing.T) {
	// Find the project root
	cwd, _ := os.Getwd()
	// Navigate from internal/contracttest to project root
	projectRoot := filepath.Join(cwd, "..", "..")
	fixturePath := filepath.Join(projectRoot, "testdata", "contract", "rest", "ping-response.xml")

	// Skip if fixture doesn't exist
	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		t.Skip("ping fixture not found")
	}

	// Change working directory for the test to find the XSD
	oldDir, _ := os.Getwd()
	os.Chdir(filepath.Join(projectRoot, "internal", "contracttest"))
	defer os.Chdir(oldDir)

	v := NewValidator()
	result, err := v.ValidateFixture(fixturePath)
	if err != nil {
		t.Fatalf("ValidateFixture returned error: %v", err)
	}

	if !result.Valid {
		t.Errorf("Expected ping fixture to be valid, got errors: %v", result.Errors)
	}
}

func TestValidator_ValidateAllFixtures(t *testing.T) {
	// Find the project root
	cwd, _ := os.Getwd()
	projectRoot := filepath.Join(cwd, "..", "..")

	// Change working directory for the test to find the XSD
	oldDir, _ := os.Getwd()
	os.Chdir(filepath.Join(projectRoot, "internal", "contracttest"))
	defer os.Chdir(oldDir)

	v := NewValidator()
	registry := NewFixtureRegistryWithBase(filepath.Join(projectRoot, "internal", "contracttest"))

	batch, err := v.ValidateAllFixtures(registry)
	if err != nil {
		t.Fatalf("ValidateAllFixtures returned error: %v", err)
	}

	// Just ensure it runs without error
	t.Logf("Validated %d fixtures: %d valid, %d invalid",
		batch.TotalCount, batch.ValidCount, batch.InvalidCount)
}

func TestBatchValidationResult_PrintReport(t *testing.T) {
	batch := &BatchValidationResult{
		Results: []*ValidationResult{
			{
				Valid:    true,
				Endpoint: "ping",
				Errors:   []string{},
			},
			{
				Valid:    false,
				Endpoint: "bad",
				Errors:   []string{"Element 'invalid': This element is not expected."},
			},
		},
		ByStatus: map[bool][]*ValidationResult{
			true:  {{Valid: true, Endpoint: "ping"}},
			false: {{Valid: false, Endpoint: "bad", Errors: []string{"Element 'invalid': This element is not expected."}}},
		},
		TotalCount:   2,
		ValidCount:   1,
		InvalidCount: 1,
	}

	report := batch.PrintReport()

	if !contains(report, "Total: 2") {
		t.Error("Report should contain total count")
	}
	if !contains(report, "Valid: 1") {
		t.Error("Report should contain valid count")
	}
	if !contains(report, "Invalid: 1") {
		t.Error("Report should contain invalid count")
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
