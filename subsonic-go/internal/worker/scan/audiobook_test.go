package scan

import (
	"os"
	"testing"
)

func TestMediaTypeDetection_AudiobookFormats(t *testing.T) {
	detector := &DefaultMediaTypeDetector{}

	tmpFile, err := os.CreateTemp("", "test_*.m4b")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	info, _ := os.Stat(tmpFile.Name())

	audiobookExts := []string{".m4b"}

	for _, ext := range audiobookExts {
		t.Run(ext, func(t *testing.T) {
			result := detector.Detect("book"+ext, info)
			if result != MediaTypeAudiobook {
				t.Errorf("Detect(book%s) = %s, want audiobook", ext, result)
			}
		})
	}
}

func TestMediaTypeDetection_M4BIsAudiobookNotMusic(t *testing.T) {
	detector := &DefaultMediaTypeDetector{}

	tmpFile, err := os.CreateTemp("", "test_*.m4b")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("mybook.m4b", info)
	if result != MediaTypeAudiobook {
		t.Errorf("Detect(mybook.m4b) = %s, want audiobook (M4B must not be classified as music)", result)
	}
	if result == MediaTypeMusic {
		t.Error("M4B must not be classified as music - it is an audiobook format")
	}
}

func TestMediaTypeDetection_MusicFormatsUnchanged(t *testing.T) {
	detector := &DefaultMediaTypeDetector{}

	tmpFile, err := os.CreateTemp("", "test_*.mp3")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	info, _ := os.Stat(tmpFile.Name())

	musicExts := []string{".mp3", ".flac", ".ogg", ".m4a", ".aac", ".wav", ".opus", ".aiff"}
	for _, ext := range musicExts {
		t.Run(ext, func(t *testing.T) {
			result := detector.Detect("song"+ext, info)
			if result != MediaTypeMusic {
				t.Errorf("Detect(song%s) = %s, want music", ext, result)
			}
		})
	}
}

func TestMediaTypeAudiobook_Constant(t *testing.T) {
	if MediaTypeAudiobook != "audiobook" {
		t.Errorf("MediaTypeAudiobook = %s, want 'audiobook'", MediaTypeAudiobook)
	}
}

func TestFileMetadata_AudiobookFields(t *testing.T) {
	narrator := "John Doe"
	author := "Jane Smith"
	seriesName := "The Great Series"
	seriesPos := "1.5"

	meta := &FileMetadata{
		Title:          strPtr("Test Book"),
		Narrator:       &narrator,
		Author:         &author,
		SeriesName:     &seriesName,
		SeriesPosition: &seriesPos,
		Chapters: []ChapterEntry{
			{Title: "Chapter 1", StartMillis: 0, DurationMillis: 300000},
			{Title: "Chapter 2", StartMillis: 300000, DurationMillis: 450000},
			{Title: "Chapter 3", StartMillis: 750000, DurationMillis: 600000},
		},
	}

	if *meta.Narrator != "John Doe" {
		t.Errorf("Narrator = %s, want John Doe", *meta.Narrator)
	}
	if *meta.Author != "Jane Smith" {
		t.Errorf("Author = %s, want Jane Smith", *meta.Author)
	}
	if *meta.SeriesName != "The Great Series" {
		t.Errorf("SeriesName = %s, want The Great Series", *meta.SeriesName)
	}
	if *meta.SeriesPosition != "1.5" {
		t.Errorf("SeriesPosition = %s, want 1.5", *meta.SeriesPosition)
	}
	if len(meta.Chapters) != 3 {
		t.Fatalf("len(Chapters) = %d, want 3", len(meta.Chapters))
	}
	if meta.Chapters[0].Title != "Chapter 1" {
		t.Errorf("Chapters[0].Title = %s, want Chapter 1", meta.Chapters[0].Title)
	}
	if meta.Chapters[2].StartMillis != 750000 {
		t.Errorf("Chapters[2].StartMillis = %d, want 750000", meta.Chapters[2].StartMillis)
	}
}

func TestFileMetadata_ChapterEntryBoundaryConditions(t *testing.T) {
	chapters := []ChapterEntry{
		{Title: "Intro", StartMillis: 0, DurationMillis: 0},
		{Title: "Main", StartMillis: 0, DurationMillis: 3600000},
		{Title: "Final", StartMillis: 3600000, DurationMillis: 500},
	}

	if chapters[0].StartMillis != 0 {
		t.Errorf("first chapter StartMillis should be 0, got %d", chapters[0].StartMillis)
	}
	if chapters[1].DurationMillis != 3600000 {
		t.Errorf("hour-long chapter DurationMillis = %d, want 3600000", chapters[1].DurationMillis)
	}
	if chapters[2].DurationMillis != 500 {
		t.Errorf("short chapter DurationMillis = %d, want 500", chapters[2].DurationMillis)
	}
}

func TestChapterEntry_ZeroValue(t *testing.T) {
	ch := ChapterEntry{}
	if ch.Title != "" {
		t.Errorf("zero Title = %s, want empty string", ch.Title)
	}
	if ch.StartMillis != 0 {
		t.Errorf("zero StartMillis = %d, want 0", ch.StartMillis)
	}
	if ch.DurationMillis != 0 {
		t.Errorf("zero DurationMillis = %d, want 0", ch.DurationMillis)
	}
}

func TestFileMetadata_EmptyAudiobookFields(t *testing.T) {
	meta := &FileMetadata{
		Title: strPtr("No Audiobook Metadata"),
	}

	if meta.Narrator != nil {
		t.Error("Narrator should be nil when not set")
	}
	if meta.Author != nil {
		t.Error("Author should be nil when not set")
	}
	if meta.SeriesName != nil {
		t.Error("SeriesName should be nil when not set")
	}
	if meta.SeriesPosition != nil {
		t.Error("SeriesPosition should be nil when not set")
	}
	if meta.Chapters != nil {
		t.Error("Chapters should be nil when not set")
	}
}

func strPtr(s string) *string {
	return &s
}
