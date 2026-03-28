// Package jobs provides background job state management for the worker.
//
// This package handles:
//   - Tracking scan job progress in PostgreSQL
//   - Querying job status for other services
//   - Managing scheduled job execution
//   - Job cancellation and cleanup
//
// Job State Visibility:
// The jobs package exposes job state through the scan_jobs table, which
// allows core-app and other services to query scan progress without
// direct coupling to the worker implementation.
package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Status represents the status of a job.
type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusComplete  Status = "complete"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

// Type represents the type of job.
type Type string

const (
	TypeFullScan        Type = "full_scan"
	TypeIncrementalScan Type = "incremental_scan"
	TypeCleanup         Type = "cleanup"
	TypeExpire          Type = "expire"
)

// Job represents a background job.
type Job struct {
	ID            int64
	MediaFolderID *int64
	Status        Status
	Type          Type
	FilesScanned  int
	FilesAdded    int
	FilesUpdated  int
	FilesDeleted  int
	ErrorMessage  *string
	StartedAt     *time.Time
	CompletedAt   *time.Time
	CreatedAt     time.Time
}

// Manager handles background job state management.
type Manager struct {
	pool *pgxpool.Pool
}

// NewManager creates a new job Manager instance.
func NewManager(pool *pgxpool.Pool) *Manager {
	return &Manager{pool: pool}
}

// GetCurrentScan returns the current running scan job, if any.
func (m *Manager) GetCurrentScan(ctx context.Context) (*Job, error) {
	job := &Job{}
	var status string
	var startedAt, completedAt *time.Time
	var errorMessage *string

	err := m.pool.QueryRow(ctx, `
		SELECT id, media_folder_id, status, files_scanned, files_added, files_updated, files_deleted,
		       error_message, started_at, completed_at, created_at
		FROM scan_jobs
		WHERE status = 'running'
		ORDER BY created_at DESC
		LIMIT 1
	`).Scan(&job.ID, &job.MediaFolderID, &status, &job.FilesScanned, &job.FilesAdded,
		&job.FilesUpdated, &job.FilesDeleted, &errorMessage, &startedAt, &completedAt, &job.CreatedAt)

	if err != nil {
		return nil, err
	}

	job.Status = Status(status)
	job.ErrorMessage = errorMessage
	job.StartedAt = startedAt
	job.CompletedAt = completedAt
	return job, nil
}

// GetScanStatus returns whether a scan is currently running and the files scanned count.
func (m *Manager) GetScanStatus(ctx context.Context) (isScanning bool, count int, err error) {
	err = m.pool.QueryRow(ctx, `
		SELECT 
			EXISTS(SELECT 1 FROM scan_jobs WHERE status = 'running'),
			COALESCE((SELECT files_scanned FROM scan_jobs WHERE status = 'running' ORDER BY created_at DESC LIMIT 1), 0)
	`).Scan(&isScanning, &count)
	return
}

// GetRecentScans returns the most recent completed scans.
func (m *Manager) GetRecentScans(ctx context.Context, limit int) ([]Job, error) {
	if limit <= 0 {
		limit = 10
	}

	rows, err := m.pool.Query(ctx, `
		SELECT id, media_folder_id, status, files_scanned, files_added, files_updated, files_deleted,
		       error_message, started_at, completed_at, created_at
		FROM scan_jobs
		WHERE status IN ('complete', 'failed', 'cancelled')
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		job := Job{}
		var status string
		var startedAt, completedAt *time.Time
		var errorMessage *string

		if err := rows.Scan(&job.ID, &job.MediaFolderID, &status, &job.FilesScanned,
			&job.FilesAdded, &job.FilesUpdated, &job.FilesDeleted, &errorMessage,
			&startedAt, &completedAt, &job.CreatedAt); err != nil {
			return nil, err
		}

		job.Status = Status(status)
		job.ErrorMessage = errorMessage
		job.StartedAt = startedAt
		job.CompletedAt = completedAt
		jobs = append(jobs, job)
	}

	return jobs, nil
}

// GetLastCompletedScan returns the most recently completed scan.
func (m *Manager) GetLastCompletedScan(ctx context.Context) (*Job, error) {
	job := &Job{}
	var status string
	var startedAt, completedAt *time.Time
	var errorMessage *string

	err := m.pool.QueryRow(ctx, `
		SELECT id, media_folder_id, status, files_scanned, files_added, files_updated, files_deleted,
		       error_message, started_at, completed_at, created_at
		FROM scan_jobs
		WHERE status = 'complete'
		ORDER BY completed_at DESC
		LIMIT 1
	`).Scan(&job.ID, &job.MediaFolderID, &status, &job.FilesScanned, &job.FilesAdded,
		&job.FilesUpdated, &job.FilesDeleted, &errorMessage, &startedAt, &completedAt, &job.CreatedAt)

	if err != nil {
		return nil, err
	}

	job.Status = Status(status)
	job.ErrorMessage = errorMessage
	job.StartedAt = startedAt
	job.CompletedAt = completedAt
	return job, nil
}

// GetLastScanTime returns the completion time of the last successful scan.
func (m *Manager) GetLastScanTime(ctx context.Context) time.Time {
	var lastScan time.Time
	err := m.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(completed_at), '1970-01-01'::timestamp)
		FROM scan_jobs
		WHERE status = 'complete'
	`).Scan(&lastScan)
	if err != nil {
		return time.Time{}
	}
	return lastScan
}

// CleanupIncompleteScans marks any incomplete scans as cancelled.
// Call this before starting a fresh scan if you don't want to resume.
func (m *Manager) CleanupIncompleteScans(ctx context.Context) error {
	_, err := m.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'cancelled', completed_at = NOW(),
		    error_message = 'Cancelled by new scan request'
		WHERE status = 'running'
	`)
	return err
}

// CanResume checks if there's an interrupted scan that can be resumed.
func (m *Manager) CanResume(ctx context.Context) (bool, int64, error) {
	var jobID int64
	var exists bool

	err := m.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT id FROM scan_jobs
			WHERE status = 'running'
			ORDER BY created_at DESC
			LIMIT 1
		)
	`).Scan(&exists)

	if err != nil {
		return false, 0, err
	}

	if !exists {
		return false, 0, nil
	}

	// Get the job ID
	err = m.pool.QueryRow(ctx, `
		SELECT id FROM scan_jobs
		WHERE status = 'running'
		ORDER BY created_at DESC
		LIMIT 1
	`).Scan(&jobID)

	return true, jobID, err
}

// CreateScanJob creates a new scan job entry and returns its ID.
func (m *Manager) CreateScanJob(ctx context.Context, folderID *int64) (int64, error) {
	var id int64
	err := m.pool.QueryRow(ctx, `
		INSERT INTO scan_jobs (media_folder_id, status, started_at)
		VALUES ($1, 'running', NOW())
		RETURNING id
	`, folderID).Scan(&id)
	return id, err
}

// UpdateScanJobProgress updates the scan job with current progress.
func (m *Manager) UpdateScanJobProgress(ctx context.Context, jobID int64, filesScanned, filesAdded, filesUpdated int) error {
	_, err := m.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET files_scanned = $2, files_added = $3, files_updated = $4
		WHERE id = $1
	`, jobID, filesScanned, filesAdded, filesUpdated)
	return err
}

// CompleteScanJob marks a scan job as complete.
func (m *Manager) CompleteScanJob(ctx context.Context, jobID int64, filesScanned, filesAdded, filesUpdated, filesDeleted int) error {
	_, err := m.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'complete', completed_at = NOW(),
		    files_scanned = $2, files_added = $3, files_updated = $4, files_deleted = $5
		WHERE id = $1
	`, jobID, filesScanned, filesAdded, filesUpdated, filesDeleted)
	return err
}

// FailScanJob marks a scan job as failed with an error message.
func (m *Manager) FailScanJob(ctx context.Context, jobID int64, errMsg string) error {
	_, err := m.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'failed', completed_at = NOW(), error_message = $2
		WHERE id = $1
	`, jobID, errMsg)
	return err
}

// CancelScanJob marks a scan job as cancelled.
func (m *Manager) CancelScanJob(ctx context.Context, jobID int64, reason string) error {
	_, err := m.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'cancelled', completed_at = NOW(), error_message = $2
		WHERE id = $1
	`, jobID, reason)
	return err
}

// GetScanJob retrieves a specific scan job by ID.
func (m *Manager) GetScanJob(ctx context.Context, jobID int64) (*Job, error) {
	job := &Job{}
	var status string
	var startedAt, completedAt *time.Time
	var errorMessage *string

	err := m.pool.QueryRow(ctx, `
		SELECT id, media_folder_id, status, files_scanned, files_added, files_updated, files_deleted,
		       error_message, started_at, completed_at, created_at
		FROM scan_jobs
		WHERE id = $1
	`, jobID).Scan(&job.ID, &job.MediaFolderID, &status, &job.FilesScanned, &job.FilesAdded,
		&job.FilesUpdated, &job.FilesDeleted, &errorMessage, &startedAt, &completedAt, &job.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get scan job %d: %w", jobID, err)
	}

	job.Status = Status(status)
	job.ErrorMessage = errorMessage
	job.StartedAt = startedAt
	job.CompletedAt = completedAt
	return job, nil
}

// CleanupOldScans removes scan job records older than the specified age.
func (m *Manager) CleanupOldScans(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	result, err := m.pool.Exec(ctx, `
		DELETE FROM scan_jobs
		WHERE created_at < $1 AND status IN ('complete', 'failed', 'cancelled')
	`, cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}
