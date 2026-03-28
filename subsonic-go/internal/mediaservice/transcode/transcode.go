// Package transcode provides transcoding orchestration for media files.
//
// This package handles the execution of external transcoders (e.g., ffmpeg)
// for converting media files between formats or bitrates.
//
// The transcoder runs as a subprocess with configurable command templates
// that support placeholder substitution for common parameters.
package transcode

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// Config holds transcoder configuration.
type Config struct {
	// TranscodeDir is the directory where transcoder binaries are located.
	// If empty, the system PATH is used.
	TranscodeDir string

	// DefaultHLSCommand is the default command template for HLS transcoding.
	// Placeholders: %s=source_path, %o=time_offset, %d=duration, %b=bitrate, %w=width, %h=height
	DefaultHLSCommand string

	// DefaultTranscodeCommands maps source formats to transcode command templates.
	DefaultTranscodeCommands map[string]string
}

// DefaultConfig returns the default transcoder configuration.
func DefaultConfig() Config {
	return Config{
		TranscodeDir: "",
		DefaultHLSCommand: "ffmpeg -ss %o -t %d -i %s -async 1 -b:v %bk -s %wx%h " +
			"-ar 44100 -ac 2 -v 0 -f mpegts -c:v libx264 -preset superfast -c:a libmp3lame -threads 0 -",
		DefaultTranscodeCommands: map[string]string{
			"flac": "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			"m4a":  "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			"ogg":  "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			"wma":  "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			"aiff": "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			"aac":  "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			"wav":  "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			"opus": "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			"webm": "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
		},
	}
}

// VideoSettings contains video-specific transcoding parameters.
type VideoSettings struct {
	// Width is the output video width in pixels.
	Width int
	// Height is the output video height in pixels.
	Height int
	// TimeOffset is the starting time offset in seconds.
	TimeOffset int
	// Duration is the maximum duration to transcode in seconds.
	Duration int
	// HLS indicates whether to produce HLS output (MPEG-TS segments).
	HLS bool
}

// TranscodingProfile represents a configured transcoding profile.
type TranscodingProfile struct {
	// Name is the display name of the transcoding.
	Name string
	// SourceFormats is a list of source formats this transcoding applies to.
	SourceFormats []string
	// TargetFormat is the output format.
	TargetFormat string
	// Step1Command is the first transcoding step command template.
	Step1Command string
	// Step2Command is the optional second step command template.
	Step2Command string
	// Step3Command is the optional third step command template.
	Step3Command string
}

// Job represents an active transcoding job.
type Job struct {
	ID       string
	Cmd      *exec.Cmd
	Cancel   context.CancelFunc
	Done     chan struct{}
	Stdout   io.Reader
	Stderr   io.Reader
	mu       sync.Mutex
	finished bool
	err      error
}

// Wait blocks until the transcoding job completes or fails.
func (j *Job) Wait() error {
	<-j.Done
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.err
}

// Finish marks the job as completed with an optional error.
func (j *Job) Finish(err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.finished {
		j.finished = true
		j.err = err
		close(j.Done)
	}
}

// IsFinished returns true if the job has completed.
func (j *Job) IsFinished() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.finished
}

// Orchestrator manages transcoding operations.
type Orchestrator struct {
	config Config
	mu     sync.RWMutex
	jobs   map[string]*Job
}

// NewOrchestrator creates a new transcoder orchestrator.
func NewOrchestrator(config Config) *Orchestrator {
	return &Orchestrator{
		config: config,
		jobs:   make(map[string]*Job),
	}
}

// IsTranscoderAvailable checks if a transcoder binary is available.
func (o *Orchestrator) IsTranscoderAvailable(name string) bool {
	path := o.resolveTranscoderPath(name)
	_, err := exec.LookPath(path)
	return err == nil
}

// resolveTranscoderPath resolves the full path to a transcoder binary.
func (o *Orchestrator) resolveTranscoderPath(name string) string {
	if o.config.TranscodeDir != "" {
		return filepath.Join(o.config.TranscodeDir, name)
	}
	return name
}

// StartTranscode starts a transcoding process and returns a Job.
// The caller is responsible for reading from job.Stdout and calling job.Finish().
func (o *Orchestrator) StartTranscode(ctx context.Context, profile *TranscodingProfile,
	sourcePath string, maxBitRate int, videoSettings *VideoSettings) (*Job, error) {

	// Build the command from the profile
	command := profile.Step1Command
	if command == "" {
		return nil, fmt.Errorf("transcoding profile %q has no step1 command", profile.Name)
	}

	// Substitute placeholders
	args := o.buildArgs(command, sourcePath, maxBitRate, videoSettings)
	if len(args) == 0 {
		return nil, fmt.Errorf("failed to parse transcoding command")
	}

	executable := o.resolveTranscoderPath(args[0])

	// Check if transcoder exists
	if _, err := exec.LookPath(executable); err != nil {
		return nil, &TranscoderNotFoundError{Transcoder: args[0], Path: executable}
	}

	// Create context with cancellation
	ctx, cancel := context.WithCancel(ctx)

	cmd := exec.CommandContext(ctx, executable, args[1:]...)

	// Capture stderr for error reporting
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Get stdout for the transcoded output
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	// Start the process
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, &TranscoderStartError{Command: executable, Err: err}
	}

	jobID := fmt.Sprintf("%d", cmd.Process.Pid)
	job := &Job{
		ID:     jobID,
		Cmd:    cmd,
		Cancel: cancel,
		Done:   make(chan struct{}),
		Stdout: stdoutPipe,
		Stderr: stderrPipe,
	}

	// Track the job
	o.mu.Lock()
	o.jobs[jobID] = job
	o.mu.Unlock()

	// Monitor process completion in background
	go func() {
		err := cmd.Wait()
		job.Finish(err)

		// Remove from tracking
		o.mu.Lock()
		delete(o.jobs, jobID)
		o.mu.Unlock()

		if err != nil {
			log.Printf("transcode: job %s failed: %v", jobID, err)
		}
	}()

	return job, nil
}

// StartHLSTranscode starts an HLS transcoding process.
func (o *Orchestrator) StartHLSTranscode(ctx context.Context, sourcePath string,
	maxBitRate int, videoSettings *VideoSettings) (*Job, error) {

	// Use the default HLS command
	hlsCommand := o.config.DefaultHLSCommand
	if hlsCommand == "" {
		hlsCommand = DefaultConfig().DefaultHLSCommand
	}

	profile := &TranscodingProfile{
		Name:         "hls",
		Step1Command: hlsCommand,
	}

	return o.StartTranscode(ctx, profile, sourcePath, maxBitRate, videoSettings)
}

// CancelJob cancels a running transcoding job by ID.
func (o *Orchestrator) CancelJob(jobID string) error {
	o.mu.RLock()
	job, exists := o.jobs[jobID]
	o.mu.RUnlock()

	if !exists {
		return fmt.Errorf("job %s not found", jobID)
	}

	job.Cancel()
	return nil
}

// ListJobs returns all active transcoding jobs.
func (o *Orchestrator) ListJobs() []*Job {
	o.mu.RLock()
	defer o.mu.RUnlock()

	jobs := make([]*Job, 0, len(o.jobs))
	for _, job := range o.jobs {
		jobs = append(jobs, job)
	}
	return jobs
}

// buildArgs parses a command template and substitutes placeholders.
func (o *Orchestrator) buildArgs(command, sourcePath string, maxBitRate int, videoSettings *VideoSettings) []string {
	// Substitute placeholders
	cmd := command

	// Source path
	cmd = strings.ReplaceAll(cmd, "%s", sourcePath)

	// Max bitrate
	cmd = strings.ReplaceAll(cmd, "%b", fmt.Sprintf("%d", maxBitRate))

	// Video settings
	if videoSettings != nil {
		cmd = strings.ReplaceAll(cmd, "%o", fmt.Sprintf("%d", videoSettings.TimeOffset))
		cmd = strings.ReplaceAll(cmd, "%d", fmt.Sprintf("%d", videoSettings.Duration))
		cmd = strings.ReplaceAll(cmd, "%w", fmt.Sprintf("%d", videoSettings.Width))
		cmd = strings.ReplaceAll(cmd, "%h", fmt.Sprintf("%d", videoSettings.Height))
	} else {
		// Default values for non-video
		cmd = strings.ReplaceAll(cmd, "%o", "0")
		cmd = strings.ReplaceAll(cmd, "%d", "0")
		cmd = strings.ReplaceAll(cmd, "%w", "0")
		cmd = strings.ReplaceAll(cmd, "%h", "0")
	}

	// Split into args (simple split, doesn't handle quoted args with spaces)
	// For production, consider using a proper shell parser
	return strings.Fields(cmd)
}

// EstimateTranscodedSize estimates the size of a transcoded file.
// This matches Java's TranscodingService.getFileLength() logic.
func EstimateTranscodedSize(fileSize int64, durationSeconds int, maxBitRate int, isTranscoding bool) int64 {
	if !isTranscoding {
		return fileSize
	}

	if durationSeconds <= 0 || maxBitRate <= 0 {
		return fileSize
	}

	// Size = duration * bitrate * 1000 / 8
	// (bitrate is in kbps, so multiply by 1000 to get bps, then divide by 8 for bytes)
	return int64(durationSeconds) * int64(maxBitRate) * 1000 / 8
}

// GetSuitableVideoSize returns suitable video dimensions based on maxBitRate.
// This matches Java's StreamController.getSuitableVideoSize() logic.
func GetSuitableVideoSize(existingWidth, existingHeight, maxBitRate int) (width, height int) {
	// Default size based on bitrate
	var w int
	switch {
	case maxBitRate < 400:
		w = 400
	case maxBitRate < 600:
		w = 480
	case maxBitRate < 1800:
		w = 640
	default:
		w = 960
	}

	// 16:9 aspect ratio
	h := even(w * 9 / 16)

	// If source dimensions unknown, return defaults
	if existingWidth <= 0 || existingHeight <= 0 {
		return w, h
	}

	// If source is smaller than target, use source size
	if existingWidth < w || existingHeight < h {
		return even(existingWidth), even(existingHeight)
	}

	// Maintain source aspect ratio
	aspectRatio := float64(existingWidth) / float64(existingHeight)
	h = int(float64(w) / aspectRatio)

	return even(w), even(h)
}

// even rounds up to the nearest even number (required by some ffmpeg encoders).
func even(n int) int {
	if n%2 != 0 {
		return n + 1
	}
	return n
}

// ParseSizeSpec parses a size specification like "640x480".
func ParseSizeSpec(spec string) (width, height int, err error) {
	if spec == "" {
		return 0, 0, nil
	}

	parts := strings.Split(spec, "x")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid size spec: %s", spec)
	}

	w, err1 := parseInt(parts[0])
	h, err2 := parseInt(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("invalid size spec: %s", spec)
	}

	// Validate reasonable bounds
	if w < 0 || h < 0 || w > 4000 || h > 4000 {
		return 0, 0, fmt.Errorf("size out of bounds: %s", spec)
	}

	return w, h, nil
}

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(strings.TrimSpace(s), "%d", &n)
	return n, err
}

// Error types

// TranscoderNotFoundError indicates the transcoder binary was not found.
type TranscoderNotFoundError struct {
	Transcoder string
	Path       string
}

func (e *TranscoderNotFoundError) Error() string {
	return fmt.Sprintf("transcoder %q not found at %q", e.Transcoder, e.Path)
}

// Is implements errors.Is for comparison.
func (e *TranscoderNotFoundError) Is(target error) bool {
	_, ok := target.(*TranscoderNotFoundError)
	return ok
}

// TranscoderStartError indicates the transcoder failed to start.
type TranscoderStartError struct {
	Command string
	Err     error
}

func (e *TranscoderStartError) Error() string {
	return fmt.Sprintf("failed to start transcoder %q: %v", e.Command, e.Err)
}

func (e *TranscoderStartError) Unwrap() error {
	return e.Err
}

// ProfileNotFoundError indicates no transcoding profile was found.
type ProfileNotFoundError struct {
	Format string
}

func (e *ProfileNotFoundError) Error() string {
	return fmt.Sprintf("no transcoding profile found for format %q", e.Format)
}

// CreateTempFile creates a temporary file and returns its path.
// The caller is responsible for deleting the file when done.
func CreateTempFile(pattern string) (string, *os.File, error) {
	tmpFile, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	return tmpFile.Name(), tmpFile, nil
}
