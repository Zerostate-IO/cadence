package jobs

import (
	"testing"
	"time"
)

// TestJobStatus tests job status constants.
func TestJobStatus(t *testing.T) {
	statuses := map[Status]string{
		StatusPending:   "pending",
		StatusRunning:   "running",
		StatusComplete:  "complete",
		StatusFailed:    "failed",
		StatusCancelled: "cancelled",
	}

	for status, expected := range statuses {
		if string(status) != expected {
			t.Errorf("Status %s = %s, want %s", status, status, expected)
		}
	}
}

// TestJobType tests job type constants.
func TestJobType(t *testing.T) {
	types := map[Type]string{
		TypeFullScan:        "full_scan",
		TypeIncrementalScan: "incremental_scan",
		TypeCleanup:         "cleanup",
		TypeExpire:          "expire",
	}

	for jobType, expected := range types {
		if string(jobType) != expected {
			t.Errorf("Type %s = %s, want %s", jobType, jobType, expected)
		}
	}
}

// TestJobStruct tests that Job struct has expected fields.
func TestJobStruct(t *testing.T) {
	now := time.Now()
	folderID := int64(1)

	job := Job{
		ID:            1,
		MediaFolderID: &folderID,
		Status:        StatusComplete,
		Type:          TypeFullScan,
		FilesScanned:  100,
		FilesAdded:    50,
		FilesUpdated:  25,
		FilesDeleted:  5,
		StartedAt:     &now,
		CompletedAt:   &now,
		CreatedAt:     now,
	}

	if job.ID != 1 {
		t.Errorf("Job.ID = %d, want 1", job.ID)
	}
	if job.Status != StatusComplete {
		t.Errorf("Job.Status = %s, want complete", job.Status)
	}
	if job.FilesScanned != 100 {
		t.Errorf("Job.FilesScanned = %d, want 100", job.FilesScanned)
	}
}

// TestJobWithError tests that Job can have an error message.
func TestJobWithError(t *testing.T) {
	errMsg := "scan failed: database connection lost"
	job := Job{
		ID:           1,
		Status:       StatusFailed,
		ErrorMessage: &errMsg,
	}

	if job.ErrorMessage == nil {
		t.Error("Job.ErrorMessage should not be nil")
	}
	if *job.ErrorMessage != errMsg {
		t.Errorf("Job.ErrorMessage = %s, want %s", *job.ErrorMessage, errMsg)
	}
}

// TestManagerCreation tests that Manager is created correctly.
func TestManagerCreation(t *testing.T) {
	// Manager requires a valid database pool
	// This test just verifies the struct exists
	manager := &Manager{pool: nil}
	if manager == nil {
		t.Error("expected manager to be created")
	}
}

// TestNewManager tests the NewManager constructor.
func TestNewManager(t *testing.T) {
	// NewManager with nil pool should still create a manager
	// (useful for testing)
	manager := NewManager(nil)
	if manager == nil {
		t.Error("expected manager to be created")
	}
}
