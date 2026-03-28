package scan

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/legend/subsonic-go/internal/config"
)

type mockFileProcessor struct {
	processedFiles []string
	corruptPaths   map[string]bool
}

func (m *mockFileProcessor) ProcessFile(ctx context.Context, folder mediaFolder, path string, info os.FileInfo, scanTime time.Time) (added, updated bool, err error) {
	if info.IsDir() {
		return false, false, nil
	}
	m.processedFiles = append(m.processedFiles, path)
	if m.corruptPaths != nil && m.corruptPaths[path] {
		return false, false, os.ErrInvalid
	}
	return true, false, nil
}

func TestScanner_StatsAccumulation_FullScan(t *testing.T) {
	tmpDir := t.TempDir()

	testFiles := []string{
		"track1.mp3",
		"track2.flac",
		"Album/track3.m4a",
		"Video/video.mp4",
		"subdir/track5.ogg",
	}

	for _, f := range testFiles {
		path := filepath.Join(tmpDir, f)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("failed to create dir: %v", err)
		}
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("failed to create file: %v", err)
		}
	}

	mockProcessor := &mockFileProcessor{}

	cfg := &config.Config{
		Storage: config.StorageConfig{
			MediaPaths: []string{tmpDir},
		},
	}

	scanner := &Scanner{
		cfg:           cfg,
		fileProcessor: mockProcessor,
	}

	stats := &Stats{StartedAt: time.Now()}
	folder := mediaFolder{id: 1, path: tmpDir, name: "test"}

	err := scanner.scanFolder(context.Background(), folder, stats, ScanTypeFull, time.Time{})

	if err != nil {
		t.Fatalf("scanFolder returned error: %v", err)
	}

	if stats.FilesScanned != 5 {
		t.Errorf("FilesScanned = %d, want 5 (should count all media files)", stats.FilesScanned)
	}

	if len(mockProcessor.processedFiles) != 5 {
		t.Errorf("processedFiles = %d, want 5", len(mockProcessor.processedFiles))
	}
}

func TestScanner_IncrementalScan_SkipsUnchangedFiles(t *testing.T) {
	tmpDir := t.TempDir()

	oldFile := filepath.Join(tmpDir, "old.mp3")
	newFile := filepath.Join(tmpDir, "new.mp3")

	if err := os.WriteFile(oldFile, []byte("old content"), 0644); err != nil {
		t.Fatalf("failed to create old file: %v", err)
	}

	oldModTime := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(oldFile, oldModTime, oldModTime); err != nil {
		t.Fatalf("failed to set old file mod time: %v", err)
	}

	time.Sleep(10 * time.Millisecond)

	if err := os.WriteFile(newFile, []byte("new content"), 0644); err != nil {
		t.Fatalf("failed to create new file: %v", err)
	}

	cfg := &config.Config{
		Storage: config.StorageConfig{
			MediaPaths: []string{tmpDir},
		},
	}

	mockProcessor := &mockFileProcessor{}
	scanner := &Scanner{cfg: cfg, fileProcessor: mockProcessor}

	stats := &Stats{StartedAt: time.Now()}
	folder := mediaFolder{id: 1, path: tmpDir, name: "test"}

	lastScanTime := time.Now().Add(-1 * time.Hour)

	err := scanner.scanFolder(context.Background(), folder, stats, ScanTypeIncremental, lastScanTime)

	if err != nil {
		t.Fatalf("scanFolder returned error: %v", err)
	}

	if stats.FilesSkipped != 1 {
		t.Errorf("FilesSkipped = %d, want 1 (old file should be skipped in incremental scan)", stats.FilesSkipped)
	}

	if stats.FilesScanned != 1 {
		t.Errorf("FilesScanned = %d, want 1 (only new file should be scanned)", stats.FilesScanned)
	}
}

func TestScanner_CorruptFileHandling_RecordsErrorAndContinues(t *testing.T) {
	tmpDir := t.TempDir()

	validFile := filepath.Join(tmpDir, "valid.mp3")
	corruptFile := filepath.Join(tmpDir, "corrupt.mp3")
	anotherValid := filepath.Join(tmpDir, "another.mp3")

	for _, f := range []string{validFile, anotherValid} {
		if err := os.WriteFile(f, []byte("valid content"), 0644); err != nil {
			t.Fatalf("failed to create file %s: %v", f, err)
		}
	}

	if err := os.WriteFile(corruptFile, []byte("corrupt"), 0644); err != nil {
		t.Fatalf("failed to create corrupt file: %v", err)
	}

	cfg := &config.Config{
		Storage: config.StorageConfig{
			MediaPaths: []string{tmpDir},
		},
	}

	mockProcessor := &mockFileProcessor{
		corruptPaths: map[string]bool{corruptFile: true},
	}
	scanner := &Scanner{cfg: cfg, fileProcessor: mockProcessor}

	stats := &Stats{StartedAt: time.Now()}
	folder := mediaFolder{id: 1, path: tmpDir, name: "test"}

	err := scanner.scanFolder(context.Background(), folder, stats, ScanTypeFull, time.Time{})

	if err != nil {
		t.Fatalf("scanFolder should not return error even with corrupt files, got: %v", err)
	}

	if len(stats.Errors) != 1 {
		t.Errorf("Errors count = %d, want 1 (corrupt file should be recorded)", len(stats.Errors))
	}

	if len(stats.Errors) > 0 && stats.Errors[0].Path != corruptFile {
		t.Errorf("Error path = %s, want %s", stats.Errors[0].Path, corruptFile)
	}

	if stats.FilesScanned != 2 {
		t.Errorf("FilesScanned = %d, want 2 (valid files should still be scanned)", stats.FilesScanned)
	}
}

func TestScanner_HiddenFiles_Skipped(t *testing.T) {
	tmpDir := t.TempDir()

	hiddenFile := filepath.Join(tmpDir, ".hidden.mp3")
	hiddenDir := filepath.Join(tmpDir, ".hiddendir")
	visibleFile := filepath.Join(tmpDir, "visible.mp3")
	fileInHiddenDir := filepath.Join(hiddenDir, "track.mp3")

	if err := os.WriteFile(hiddenFile, []byte("hidden"), 0644); err != nil {
		t.Fatalf("failed to create hidden file: %v", err)
	}
	if err := os.Mkdir(hiddenDir, 0755); err != nil {
		t.Fatalf("failed to create hidden dir: %v", err)
	}
	if err := os.WriteFile(fileInHiddenDir, []byte("in hidden dir"), 0644); err != nil {
		t.Fatalf("failed to create file in hidden dir: %v", err)
	}
	if err := os.WriteFile(visibleFile, []byte("visible"), 0644); err != nil {
		t.Fatalf("failed to create visible file: %v", err)
	}

	cfg := &config.Config{
		Storage: config.StorageConfig{
			MediaPaths: []string{tmpDir},
		},
	}

	mockProcessor := &mockFileProcessor{}
	scanner := &Scanner{cfg: cfg, fileProcessor: mockProcessor}
	stats := &Stats{StartedAt: time.Now()}
	folder := mediaFolder{id: 1, path: tmpDir, name: "test"}

	err := scanner.scanFolder(context.Background(), folder, stats, ScanTypeFull, time.Time{})

	if err != nil {
		t.Fatalf("scanFolder returned error: %v", err)
	}

	if stats.FilesScanned != 1 {
		t.Errorf("FilesScanned = %d, want 1 (only visible.mp3 should be scanned)", stats.FilesScanned)
	}
}

func TestScanner_FindCoverArt_PriorityOrder(t *testing.T) {
	tmpDir := t.TempDir()

	coverPath := filepath.Join(tmpDir, "cover.jpg")
	if err := os.WriteFile(coverPath, []byte("cover"), 0644); err != nil {
		t.Fatalf("failed to create cover: %v", err)
	}

	scanner := &Scanner{}
	result := scanner.findCoverArt(tmpDir)

	if result == nil {
		t.Fatal("findCoverArt returned nil, expected to find cover.jpg")
	}

	expectedName := "cover.jpg"
	if !strings.HasSuffix(*result, expectedName) {
		t.Errorf("findCoverArt returned %s, want path ending with %s", *result, expectedName)
	}
}

func TestScanner_FindCoverArt_NoCover(t *testing.T) {
	tmpDir := t.TempDir()

	scanner := &Scanner{}
	result := scanner.findCoverArt(tmpDir)

	if result != nil {
		t.Errorf("findCoverArt returned %s, want nil for directory with no covers", *result)
	}
}

func TestScanner_FindCoverArt_AllSupportedFormats(t *testing.T) {
	coverNames := []string{
		"cover.jpg", "cover.png", "cover.gif",
		"folder.jpg", "folder.png", "folder.gif",
		"album.jpg", "album.png", "album.gif",
		"front.jpg", "front.png", "front.gif",
		"artwork.jpg", "artwork.png", "artwork.gif",
	}

	for i, name := range coverNames {
		t.Run(name, func(t *testing.T) {
			tmpDir := t.TempDir()

			coverPath := filepath.Join(tmpDir, name)
			if err := os.WriteFile(coverPath, []byte("cover"), 0644); err != nil {
				t.Fatalf("failed to create cover: %v", err)
			}

			scanner := &Scanner{}
			result := scanner.findCoverArt(tmpDir)

			if result == nil {
				t.Fatalf("findCoverArt returned nil for %s", name)
			}

			if !strings.HasSuffix(*result, name) {
				t.Errorf("findCoverArt returned %s, want path ending with %s", *result, name)
			}

			_ = i
		})
	}
}

func TestMediaTypeDetection_MusicFormats(t *testing.T) {
	detector := &DefaultMediaTypeDetector{}

	musicExts := []string{".mp3", ".flac", ".ogg", ".m4a", ".aac", ".wma", ".ape", ".wav", ".opus", ".aiff"}

	tmpFile, err := os.CreateTemp("", "test_*.mp3")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	info, _ := os.Stat(tmpFile.Name())

	for _, ext := range musicExts {
		t.Run(ext, func(t *testing.T) {
			result := detector.Detect("song"+ext, info)
			if result != MediaTypeMusic {
				t.Errorf("Detect(song%s) = %s, want music", ext, result)
			}
		})
	}
}

func TestMediaTypeDetection_VideoFormats(t *testing.T) {
	detector := &DefaultMediaTypeDetector{}

	videoExts := []string{".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm", ".m4v", ".mpeg", ".mpg"}

	tmpFile, err := os.CreateTemp("", "test_*.mp4")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	info, _ := os.Stat(tmpFile.Name())

	for _, ext := range videoExts {
		t.Run(ext, func(t *testing.T) {
			result := detector.Detect("video"+ext, info)
			if result != MediaTypeVideo {
				t.Errorf("Detect(video%s) = %s, want video", ext, result)
			}
		})
	}
}

func TestMediaTypeDetection_Directories(t *testing.T) {
	detector := &DefaultMediaTypeDetector{}

	tmpDir := t.TempDir()
	info, _ := os.Stat(tmpDir)

	result := detector.Detect(tmpDir, info)
	if result != MediaTypeUnknown {
		t.Errorf("Detect(directory) = %s, want unknown", result)
	}
}

func TestMediaTypeDetection_CaseInsensitive(t *testing.T) {
	detector := &DefaultMediaTypeDetector{}

	tmpFile, err := os.CreateTemp("", "test_*.MP3")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	info, _ := os.Stat(tmpFile.Name())

	testCases := []struct {
		path     string
		expected MediaType
	}{
		{"SONG.MP3", MediaTypeMusic},
		{"Song.Flac", MediaTypeMusic},
		{"VIDEO.MP4", MediaTypeVideo},
		{"Document.TXT", MediaTypeUnknown},
	}

	for _, tc := range testCases {
		t.Run(tc.path, func(t *testing.T) {
			result := detector.Detect(tc.path, info)
			if result != tc.expected {
				t.Errorf("Detect(%s) = %s, want %s", tc.path, result, tc.expected)
			}
		})
	}
}

func TestStats_ErrorAccumulation(t *testing.T) {
	stats := &Stats{StartedAt: time.Now()}

	stats.Errors = append(stats.Errors, FileError{Path: "/path/file1.mp3", Message: "error 1"})
	stats.Errors = append(stats.Errors, FileError{Path: "/path/file2.mp3", Message: "error 2"})
	stats.Errors = append(stats.Errors, FileError{Path: "/path/file3.mp3", Message: "error 3"})

	if len(stats.Errors) != 3 {
		t.Errorf("len(Errors) = %d, want 3", len(stats.Errors))
	}

	if stats.Errors[0].Path != "/path/file1.mp3" {
		t.Errorf("Errors[0].Path = %s, want /path/file1.mp3", stats.Errors[0].Path)
	}

	if stats.Errors[2].Message != "error 3" {
		t.Errorf("Errors[2].Message = %s, want 'error 3'", stats.Errors[2].Message)
	}
}

func TestStats_AllFieldsTracked(t *testing.T) {
	stats := &Stats{
		StartedAt:    time.Now(),
		FilesScanned: 100,
		FilesAdded:   50,
		FilesUpdated: 30,
		FilesSkipped: 15,
		FilesDeleted: 5,
		Errors:       []FileError{{Path: "/bad.mp3", Message: "corrupt"}},
	}

	if stats.FilesScanned != 100 {
		t.Errorf("FilesScanned = %d, want 100", stats.FilesScanned)
	}
	if stats.FilesAdded != 50 {
		t.Errorf("FilesAdded = %d, want 50", stats.FilesAdded)
	}
	if stats.FilesUpdated != 30 {
		t.Errorf("FilesUpdated = %d, want 30", stats.FilesUpdated)
	}
	if stats.FilesSkipped != 15 {
		t.Errorf("FilesSkipped = %d, want 15", stats.FilesSkipped)
	}
	if stats.FilesDeleted != 5 {
		t.Errorf("FilesDeleted = %d, want 5", stats.FilesDeleted)
	}
	if len(stats.Errors) != 1 {
		t.Errorf("len(Errors) = %d, want 1", len(stats.Errors))
	}

	total := stats.FilesScanned + stats.FilesSkipped
	if total != 115 {
		t.Errorf("total files encountered = %d, want 115 (scanned + skipped)", total)
	}
}

func TestScanType_Constants(t *testing.T) {
	if ScanTypeFull != "full" {
		t.Errorf("ScanTypeFull = %s, want 'full'", ScanTypeFull)
	}
	if ScanTypeIncremental != "incremental" {
		t.Errorf("ScanTypeIncremental = %s, want 'incremental'", ScanTypeIncremental)
	}
}

func TestJobStatus_Constants(t *testing.T) {
	expected := map[JobStatus]string{
		JobStatusPending:   "pending",
		JobStatusRunning:   "running",
		JobStatusComplete:  "complete",
		JobStatusFailed:    "failed",
		JobStatusCancelled: "cancelled",
	}

	for status, want := range expected {
		if string(status) != want {
			t.Errorf("JobStatus = %s, want %s", status, want)
		}
	}
}

func TestFileError_RecordsPathAndMessage(t *testing.T) {
	fe := FileError{
		Path:    "/music/corrupt/bad_file.mp3",
		Message: "failed to decode: invalid frame header at offset 1024",
	}

	if fe.Path != "/music/corrupt/bad_file.mp3" {
		t.Errorf("Path = %s", fe.Path)
	}
	if fe.Message == "" {
		t.Error("Message should not be empty")
	}
	if !strings.Contains(fe.Message, "decode") {
		t.Errorf("Message should contain 'decode', got %s", fe.Message)
	}
}
