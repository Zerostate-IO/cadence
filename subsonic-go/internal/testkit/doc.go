// Package testkit provides testing utilities for the Subsonic Go services.
//
// This package contains shared testing infrastructure including:
//   - Test database setup/teardown
//   - Fixture loaders for contract tests
//   - HTTP test servers and mock clients
//   - Assertion helpers for Subsonic XML responses
//   - Golden file comparison utilities
//
// The testkit is used across all packages for unit and integration tests.
// Contract tests use the golden fixtures from the Java reference implementation
// located at subsonic-main/src/test/resources/contract-fixtures/rest/.
package testkit

import (
	"testing"
)

// TestDB provides a test database instance.
// Will be implemented in task 5 when the schema is defined.
type TestDB struct {
	// Fields will be added in task 5
}

// NewTestDB creates a new test database.
// Will be implemented in task 5.
func NewTestDB(t *testing.T) *TestDB {
	t.Helper()
	// TODO: Implement in task 5
	return &TestDB{}
}

// Close cleans up the test database.
func (db *TestDB) Close() {
	// TODO: Implement in task 5
}

// LoadFixture loads a golden fixture file for contract testing.
func LoadFixture(t *testing.T, name string) []byte {
	t.Helper()
	// TODO: Implement in task 7
	return nil
}

// AssertXMLEquivalent compares two XML documents for semantic equivalence.
func AssertXMLEquivalent(t *testing.T, expected, actual []byte) {
	t.Helper()
	// TODO: Implement in task 7
}
