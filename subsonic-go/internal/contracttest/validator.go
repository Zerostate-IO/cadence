package contracttest

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ValidationResult contains the outcome of XSD validation
type ValidationResult struct {
	Valid       bool
	Errors      []string
	Warnings    []string
	Endpoint    string
	FixturePath string
}

// Validator provides XSD validation for Subsonic REST API responses
type Validator struct {
	xsdPath string
}

// NewValidator creates a new XSD validator
func NewValidator() *Validator {
	return NewValidatorWithPath(xsdPath)
}

// NewValidatorWithPath creates a validator with a custom XSD path
func NewValidatorWithPath(xsdPath string) *Validator {
	return &Validator{xsdPath: xsdPath}
}

// ValidateFixture validates a fixture file against the XSD schema
func (v *Validator) ValidateFixture(fixturePath string) (*ValidationResult, error) {
	content, err := os.ReadFile(fixturePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read fixture: %w", err)
	}
	return v.ValidateXML(content, fixturePath)
}

// ValidateXML validates XML content against the XSD schema
func (v *Validator) ValidateXML(xmlContent []byte, sourcePath string) (*ValidationResult, error) {
	result := &ValidationResult{
		FixturePath: sourcePath,
		Errors:      []string{},
		Warnings:    []string{},
	}

	// First, check XML well-formedness
	var decoded struct{}
	if err := xml.Unmarshal(xmlContent, &decoded); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("XML parse error: %v", err))
		return result, nil
	}

	// Extract endpoint name from path for reporting
	if sourcePath != "" {
		base := filepath.Base(sourcePath)
		result.Endpoint = strings.TrimSuffix(base, "-response.xml")
	}

	// Try xmllint for XSD validation
	if v.hasXmllint() {
		return v.validateWithXmllint(xmlContent, result)
	}

	// Fallback: only well-formedness check passed
	result.Valid = true
	result.Warnings = append(result.Warnings, "xmllint not available, skipped XSD schema validation")
	return result, nil
}

// hasXmllint checks if xmllint is available on the system
func (v *Validator) hasXmllint() bool {
	_, err := exec.LookPath("xmllint")
	return err == nil
}

// validateWithXmllint uses xmllint for XSD validation
func (v *Validator) validateWithXmllint(xmlContent []byte, result *ValidationResult) (*ValidationResult, error) {
	// Get absolute path to XSD
	absXsdPath, err := filepath.Abs(v.xsdPath)
	if err != nil {
		absXsdPath = v.xsdPath
	}

	// Run xmllint with XSD validation
	cmd := exec.Command("xmllint", "--schema", absXsdPath, "--noout", "-")
	cmd.Stdin = bytes.NewReader(xmlContent)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	// Parse output
	output := stderr.String()
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// xmllint returns "file validates" on success
		if strings.Contains(line, "validates") {
			result.Valid = true
			continue
		}

		// Parse error messages
		if strings.Contains(line, "error:") ||
			strings.Contains(line, "Error:") ||
			strings.Contains(line, "failed to validate") {
			result.Errors = append(result.Errors, line)
		} else if strings.Contains(line, "warning:") || strings.Contains(line, "Warning:") {
			result.Warnings = append(result.Warnings, line)
		}
	}

	// If command failed but we don't have explicit errors, add a generic one
	if err != nil && len(result.Errors) == 0 {
		result.Errors = append(result.Errors, fmt.Sprintf("xmllint failed: %v", err))
	}

	// Valid if no errors
	result.Valid = len(result.Errors) == 0

	return result, nil
}

// ValidateAllFixtures validates all registered fixtures
func (v *Validator) ValidateAllFixtures(registry *FixtureRegistry) (*BatchValidationResult, error) {
	batch := &BatchValidationResult{
		Results:  []*ValidationResult{},
		ByStatus: make(map[bool][]*ValidationResult),
	}

	endpoints := registry.GetAllEndpoints()

	for _, ep := range endpoints {
		if !ep.HasFixture {
			continue
		}

		result, err := v.ValidateFixture(ep.FixturePath)
		if err != nil {
			return nil, fmt.Errorf("failed to validate %s: %w", ep.Name, err)
		}

		batch.Results = append(batch.Results, result)
		batch.ByStatus[result.Valid] = append(batch.ByStatus[result.Valid], result)
	}

	batch.TotalCount = len(batch.Results)
	batch.ValidCount = len(batch.ByStatus[true])
	batch.InvalidCount = len(batch.ByStatus[false])

	return batch, nil
}

// BatchValidationResult contains results for multiple fixtures
type BatchValidationResult struct {
	Results      []*ValidationResult
	ByStatus     map[bool][]*ValidationResult
	TotalCount   int
	ValidCount   int
	InvalidCount int
}

// PrintReport returns a formatted report of batch validation results
func (b *BatchValidationResult) PrintReport() string {
	var sb strings.Builder

	sb.WriteString("=== XSD Validation Report ===\n")
	sb.WriteString(fmt.Sprintf("Total: %d | Valid: %d | Invalid: %d\n\n",
		b.TotalCount, b.ValidCount, b.InvalidCount))

	if len(b.ByStatus[false]) > 0 {
		sb.WriteString("Validation Failures:\n")
		for _, result := range b.ByStatus[false] {
			sb.WriteString(fmt.Sprintf("  [%s] %s\n", result.Endpoint, result.FixturePath))
			for _, err := range result.Errors {
				sb.WriteString(fmt.Sprintf("    - %s\n", err))
			}
		}
		sb.WriteString("\n")
	}

	if warnings := b.getWarnings(); len(warnings) > 0 {
		sb.WriteString("Warnings:\n")
		for _, result := range warnings {
			for _, warn := range result.Warnings {
				sb.WriteString(fmt.Sprintf("  [%s] %s\n", result.Endpoint, warn))
			}
		}
	}

	return sb.String()
}

func (b *BatchValidationResult) getWarnings() []*ValidationResult {
	var withWarnings []*ValidationResult
	for _, r := range b.Results {
		if len(r.Warnings) > 0 {
			withWarnings = append(withWarnings, r)
		}
	}
	return withWarnings
}

// CheckMalformed validates that malformed XML is detected
func (v *Validator) CheckMalformed() error {
	malformed := []struct {
		name    string
		content string
	}{
		{
			name:    "unclosed-tag",
			content: `<subsonic-response xmlns="http://subsonic.org/restapi" status="ok" version="1.13.0"><musicFolders><musicFolder`,
		},
		{
			name:    "invalid-attribute",
			content: `<subsonic-response xmlns="http://subsonic.org/restapi" status=ok version="1.13.0"></subsonic-response>`,
		},
		{
			name:    "invalid-status",
			content: `<subsonic-response xmlns="http://subsonic.org/restapi" status="invalid" version="1.13.0"></subsonic-response>`,
		},
	}

	var failedChecks []string

	for _, tc := range malformed {
		result, err := v.ValidateXML([]byte(tc.content), tc.name)
		if err != nil {
			return fmt.Errorf("malformed check %s errored unexpectedly: %w", tc.name, err)
		}

		if result.Valid {
			failedChecks = append(failedChecks, fmt.Sprintf("%s: expected failure, got valid", tc.name))
		}
	}

	if len(failedChecks) > 0 {
		return fmt.Errorf("malformed XML detection failed:\n%s", strings.Join(failedChecks, "\n"))
	}

	return nil
}
