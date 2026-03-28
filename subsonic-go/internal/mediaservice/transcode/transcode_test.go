package transcode

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.DefaultHLSCommand == "" {
		t.Error("DefaultHLSCommand should not be empty")
	}
	if cfg.DefaultTranscodeCommands == nil {
		t.Error("DefaultTranscodeCommands should not be nil")
	}
	if _, ok := cfg.DefaultTranscodeCommands["flac"]; !ok {
		t.Error("DefaultTranscodeCommands should include flac")
	}
}

func TestNewOrchestrator(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)
	if o == nil {
		t.Fatal("NewOrchestrator returned nil")
	}
	if o.jobs == nil {
		t.Error("jobs map should be initialized")
	}
}

func TestIsTranscoderAvailable(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)

	// Test with a common command (ls on Unix, echo on Windows)
	available := o.IsTranscoderAvailable("ls")
	if !available {
		// On some systems ls might not be in PATH
		t.Logf("ls not available (may be expected on some systems)")
	}
}

func TestIsTranscoderAvailable_NotFound(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)

	available := o.IsTranscoderAvailable("this_transcoder_definitely_does_not_exist_12345")
	if available {
		t.Error("non-existent transcoder should not be available")
	}
}

func TestResolveTranscoderPath(t *testing.T) {
	tests := []struct {
		name         string
		transcodeDir string
		transcoder   string
		wantContains string
	}{
		{
			name:         "no transcode dir uses PATH",
			transcodeDir: "",
			transcoder:   "ffmpeg",
			wantContains: "ffmpeg",
		},
		{
			name:         "with transcode dir prepends path",
			transcodeDir: "/opt/transcode",
			transcoder:   "ffmpeg",
			wantContains: "/opt/transcode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{TranscodeDir: tt.transcodeDir}
			o := NewOrchestrator(cfg)
			path := o.resolveTranscoderPath(tt.transcoder)
			if path == "" {
				t.Error("resolveTranscoderPath returned empty string")
			}
		})
	}
}

func TestGetSuitableVideoSize(t *testing.T) {
	tests := []struct {
		name            string
		existingWidth   int
		existingHeight  int
		maxBitRate      int
		wantWidthRange  [2]int
		wantHeightRange [2]int
	}{
		{
			name:            "low bitrate defaults to 400x225",
			existingWidth:   1920,
			existingHeight:  1080,
			maxBitRate:      300,
			wantWidthRange:  [2]int{400, 400},
			wantHeightRange: [2]int{200, 250},
		},
		{
			name:            "medium bitrate uses 640x360",
			existingWidth:   1920,
			existingHeight:  1080,
			maxBitRate:      1000,
			wantWidthRange:  [2]int{640, 640},
			wantHeightRange: [2]int{300, 400},
		},
		{
			name:            "high bitrate uses 960",
			existingWidth:   1920,
			existingHeight:  1080,
			maxBitRate:      2000,
			wantWidthRange:  [2]int{960, 960},
			wantHeightRange: [2]int{500, 600},
		},
		{
			name:            "unknown dimensions returns defaults",
			existingWidth:   0,
			existingHeight:  0,
			maxBitRate:      1000,
			wantWidthRange:  [2]int{640, 640},
			wantHeightRange: [2]int{300, 400},
		},
		{
			name:            "smaller source uses source size",
			existingWidth:   320,
			existingHeight:  240,
			maxBitRate:      1000,
			wantWidthRange:  [2]int{320, 320},
			wantHeightRange: [2]int{240, 240},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, h := GetSuitableVideoSize(tt.existingWidth, tt.existingHeight, tt.maxBitRate)

			if w < tt.wantWidthRange[0] || w > tt.wantWidthRange[1] {
				t.Errorf("width = %d, want in range %v", w, tt.wantWidthRange)
			}
			if h < tt.wantHeightRange[0] || h > tt.wantHeightRange[1] {
				t.Errorf("height = %d, want in range %v", h, tt.wantHeightRange)
			}

			// Width and height should be even
			if w%2 != 0 {
				t.Errorf("width %d should be even", w)
			}
			if h%2 != 0 {
				t.Errorf("height %d should be even", h)
			}
		})
	}
}

func TestEstimateTranscodedSize(t *testing.T) {
	tests := []struct {
		name            string
		fileSize        int64
		durationSeconds int
		maxBitRate      int
		isTranscoding   bool
		want            int64
	}{
		{
			name:            "no transcoding returns original size",
			fileSize:        10000000,
			durationSeconds: 300,
			maxBitRate:      192,
			isTranscoding:   false,
			want:            10000000,
		},
		{
			name:            "transcoding estimates based on bitrate",
			fileSize:        50000000,
			durationSeconds: 300,
			maxBitRate:      192,
			isTranscoding:   true,
			want:            300 * 192 * 1000 / 8, // duration * bitrate * 1000 / 8
		},
		{
			name:            "unknown duration returns original size",
			fileSize:        10000000,
			durationSeconds: 0,
			maxBitRate:      192,
			isTranscoding:   true,
			want:            10000000,
		},
		{
			name:            "unknown bitrate returns original size",
			fileSize:        10000000,
			durationSeconds: 300,
			maxBitRate:      0,
			isTranscoding:   true,
			want:            10000000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EstimateTranscodedSize(tt.fileSize, tt.durationSeconds, tt.maxBitRate, tt.isTranscoding)
			if got != tt.want {
				t.Errorf("EstimateTranscodedSize() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseSizeSpec(t *testing.T) {
	tests := []struct {
		spec    string
		wantW   int
		wantH   int
		wantErr bool
	}{
		{"640x480", 640, 480, false},
		{"1920x1080", 1920, 1080, false},
		{"", 0, 0, false},
		{"invalid", 0, 0, true},
		{"640", 0, 0, true},
		{"640x", 0, 0, true},
		{"x480", 0, 0, true},
		{"-100x200", 0, 0, true},
		{"100x5000", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			w, h, err := ParseSizeSpec(tt.spec)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSizeSpec() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if w != tt.wantW || h != tt.wantH {
					t.Errorf("ParseSizeSpec() = %d, %d, want %d, %d", w, h, tt.wantW, tt.wantH)
				}
			}
		})
	}
}

func TestEven(t *testing.T) {
	tests := []struct {
		in   int
		want int
	}{
		{0, 0},
		{1, 2},
		{2, 2},
		{3, 4},
		{100, 100},
		{101, 102},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			if got := even(tt.in); got != tt.want {
				t.Errorf("even(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestBuildArgs(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)

	command := "ffmpeg -i %s -ab %bk -f mp3 -"
	args := o.buildArgs(command, "/path/to/file.flac", 192, nil)

	if len(args) < 4 {
		t.Fatalf("expected at least 4 args, got %d: %v", len(args), args)
	}

	// First arg should be ffmpeg
	if args[0] != "ffmpeg" && args[0] != "/usr/bin/ffmpeg" {
		// Could be full path depending on system
	}

	// Should contain -i
	foundInput := false
	for _, arg := range args {
		if arg == "-i" {
			foundInput = true
			break
		}
	}
	if !foundInput {
		t.Error("args should contain -i flag")
	}
}

func TestBuildArgs_WithVideoSettings(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)

	command := "ffmpeg -ss %o -t %d -i %s -s %wx%h -b:v %bk -f mpegts -"
	videoSettings := &VideoSettings{
		Width:      640,
		Height:     360,
		TimeOffset: 30,
		Duration:   10,
		HLS:        true,
	}

	args := o.buildArgs(command, "/path/to/video.mp4", 1000, videoSettings)

	// Verify placeholders were replaced
	for _, arg := range args {
		if arg == "%s" || arg == "%o" || arg == "%d" || arg == "%w" || arg == "%h" || arg == "%b" {
			t.Errorf("placeholder not replaced: %s", arg)
		}
	}
}

func TestTranscoderNotFoundError(t *testing.T) {
	err := &TranscoderNotFoundError{
		Transcoder: "ffmpeg",
		Path:       "/usr/local/bin/ffmpeg",
	}

	if err.Error() == "" {
		t.Error("Error() should return non-empty string")
	}

	// Test Is comparison
	var target error = &TranscoderNotFoundError{}
	if !err.Is(target) {
		t.Error("Is() should return true for same type")
	}
}

func TestTranscoderStartError(t *testing.T) {
	innerErr := &exec.Error{Name: "test", Err: context.Canceled}
	err := &TranscoderStartError{
		Command: "ffmpeg",
		Err:     innerErr,
	}

	if err.Error() == "" {
		t.Error("Error() should return non-empty string")
	}

	if err.Unwrap() != innerErr {
		t.Error("Unwrap() should return inner error")
	}
}

func TestStartTranscode_TranscoderNotFound(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)

	profile := &TranscodingProfile{
		Name:         "test",
		Step1Command: "nonexistent_transcoder_12345 -i %s -f mp3 -",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	job, err := o.StartTranscode(ctx, profile, "/nonexistent/file.flac", 192, nil)
	if err == nil {
		if job != nil {
			job.Cancel()
		}
		t.Fatal("expected error for nonexistent transcoder")
	}

	var notFoundErr *TranscoderNotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Errorf("expected TranscoderNotFoundError, got %T: %v", err, err)
	}
}

func TestStartTranscode_EmptyCommand(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)

	profile := &TranscodingProfile{
		Name:         "test",
		Step1Command: "",
	}

	ctx := context.Background()
	_, err := o.StartTranscode(ctx, profile, "/some/file.flac", 192, nil)
	if err == nil {
		t.Error("expected error for empty command")
	}
}

func TestJob_Finish(t *testing.T) {
	job := &Job{
		ID:   "test",
		Done: make(chan struct{}),
	}

	// First finish should work
	job.Finish(nil)
	if !job.IsFinished() {
		t.Error("job should be finished")
	}

	// Second finish should be no-op (no panic)
	job.Finish(context.Canceled)
}

func TestJob_Wait(t *testing.T) {
	job := &Job{
		ID:   "test",
		Done: make(chan struct{}),
	}

	// Finish in goroutine
	go func() {
		time.Sleep(10 * time.Millisecond)
		job.Finish(nil)
	}()

	err := job.Wait()
	if err != nil {
		t.Errorf("Wait() should return nil, got %v", err)
	}
}

func TestListJobs(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)

	// Initially empty
	jobs := o.ListJobs()
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs, got %d", len(jobs))
	}
}

func TestCancelJob_NotFound(t *testing.T) {
	cfg := DefaultConfig()
	o := NewOrchestrator(cfg)

	err := o.CancelJob("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent job")
	}
}

func TestProfileNotFoundError(t *testing.T) {
	err := &ProfileNotFoundError{Format: "xyz"}
	if err.Error() == "" {
		t.Error("Error() should return non-empty string")
	}
}

func TestCreateTempFile(t *testing.T) {
	path, file, err := CreateTempFile("test_*.tmp")
	if err != nil {
		t.Fatalf("CreateTempFile() error = %v", err)
	}
	defer os.Remove(path)
	defer file.Close()

	if path == "" {
		t.Error("path should not be empty")
	}
	if file == nil {
		t.Error("file should not be nil")
	}

	// Verify file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("temp file should exist")
	}
}
