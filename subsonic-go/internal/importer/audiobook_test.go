package importer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMediaTypeDetection_AudiobookFormats(t *testing.T) {
	detector := &defaultMediaTypeDetector{}

	tmpFile, err := os.CreateTemp("", "test_*.m4b")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("book.m4b", info)
	if result != MediaTypeAudiobook {
		t.Errorf("Detect(book.m4b) = %s, want audiobook", result)
	}
}

func TestMediaTypeDetection_ImporterMusicExcludesM4B(t *testing.T) {
	detector := &defaultMediaTypeDetector{}

	tmpFile, err := os.CreateTemp("", "test_*.mp3")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("song.m4b", info)
	if result == MediaTypeMusic {
		t.Error("M4B must not be classified as music in importer")
	}
	if result != MediaTypeAudiobook {
		t.Errorf("M4B should be audiobook, got %s", result)
	}
}

func TestMediaTypeAudiobook_Constant(t *testing.T) {
	if MediaTypeAudiobook != "audiobook" {
		t.Errorf("MediaTypeAudiobook = %s, want 'audiobook'", MediaTypeAudiobook)
	}
}

func TestFileMetadata_AudiobookFieldsRoundTrip(t *testing.T) {
	narrator := " narrator value"
	author := "author value"
	series := "series name"
	pos := "2a"

	meta := &FileMetadata{
		Title:          strPtrImporter("Test"),
		Narrator:       &narrator,
		Author:         &author,
		SeriesName:     &series,
		SeriesPosition: &pos,
		Chapters: []ChapterEntry{
			{Title: "Ch1", StartMillis: 0, DurationMillis: 60000},
		},
	}

	if *meta.Narrator != narrator {
		t.Errorf("Narrator = %s, want %s", *meta.Narrator, narrator)
	}
	if *meta.Author != author {
		t.Errorf("Author = %s, want %s", *meta.Author, author)
	}
	if *meta.SeriesName != series {
		t.Errorf("SeriesName = %s, want %s", *meta.SeriesName, series)
	}
	if *meta.SeriesPosition != pos {
		t.Errorf("SeriesPosition = %s, want %s", *meta.SeriesPosition, pos)
	}
	if len(meta.Chapters) != 1 {
		t.Fatalf("len(Chapters) = %d, want 1", len(meta.Chapters))
	}
	if meta.Chapters[0].Title != "Ch1" {
		t.Errorf("Chapters[0].Title = %s, want Ch1", meta.Chapters[0].Title)
	}
}

func TestAudiobookFolderClassifier_MarkerFiles(t *testing.T) {
	cases := []struct {
		name       string
		markerFile string
		expect     bool
	}{
		{"audiobook.json", "audiobook.json", true},
		{"metadata.opf", "metadata.opf", true},
		{"book.nfo", "book.nfo", true},
		{"audiobook.nfo", "audiobook.nfo", true},
		{"no marker", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			existingFiles := map[string]bool{}
			if tc.markerFile != "" {
				existingFiles[filepath.Join("/bookdir", tc.markerFile)] = true
			}
			classifier := newAudiobookFolderClassifier(func(path string) bool {
				return existingFiles[path]
			})
			result := classifier.IsAudiobookFolder("/bookdir")
			if result != tc.expect {
				t.Errorf("IsAudiobookFolder with %s = %v, want %v", tc.name, result, tc.expect)
			}
		})
	}
}

func TestDetector_MP3InAudiobookFolder(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/audiobooks/MyBook", "audiobook.json"): true,
	}
	classifier := newAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})
	detector := &defaultMediaTypeDetector{AudiobookClassifier: classifier}

	tmpFile, _ := os.CreateTemp("", "test_*.mp3")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("/audiobooks/MyBook/chapter1.mp3", info)
	if result != MediaTypeAudiobook {
		t.Errorf("MP3 in audiobook folder should be audiobook, got %s", result)
	}
}

func TestDetector_MP3InMusicFolder(t *testing.T) {
	classifier := newAudiobookFolderClassifier(func(path string) bool {
		return false
	})
	detector := &defaultMediaTypeDetector{AudiobookClassifier: classifier}

	tmpFile, _ := os.CreateTemp("", "test_*.mp3")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("/music/rock/song.mp3", info)
	if result != MediaTypeMusic {
		t.Errorf("MP3 in non-audiobook folder should be music, got %s", result)
	}
}

func TestDetector_FLACInAudiobookFolder(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/audiobooks/HQBook", "metadata.opf"): true,
	}
	classifier := newAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})
	detector := &defaultMediaTypeDetector{AudiobookClassifier: classifier}

	tmpFile, _ := os.CreateTemp("", "test_*.flac")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("/audiobooks/HQBook/part01.flac", info)
	if result != MediaTypeAudiobook {
		t.Errorf("FLAC in audiobook folder should be audiobook, got %s", result)
	}
}

func TestDetector_FLACInMusicFolder(t *testing.T) {
	classifier := newAudiobookFolderClassifier(func(path string) bool {
		return false
	})
	detector := &defaultMediaTypeDetector{AudiobookClassifier: classifier}

	tmpFile, _ := os.CreateTemp("", "test_*.flac")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("/music/album/track.flac", info)
	if result != MediaTypeMusic {
		t.Errorf("FLAC in non-audiobook folder should be music, got %s", result)
	}
}

func TestDetector_MP3WithoutClassifier_DefaultsToMusic(t *testing.T) {
	detector := &defaultMediaTypeDetector{}

	tmpFile, _ := os.CreateTemp("", "test_*.mp3")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("/any/path/file.mp3", info)
	if result != MediaTypeMusic {
		t.Errorf("MP3 without classifier should default to music, got %s", result)
	}
}

func TestDetector_AAXNotAudiobook(t *testing.T) {
	detector := &defaultMediaTypeDetector{}

	tmpFile, _ := os.CreateTemp("", "test_*.aax")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("/book.aax", info)
	if result != MediaTypeAudio {
		t.Errorf("AAX should be MediaTypeAudio (DRM out of scope), got %s", result)
	}
}

func TestDetector_AllThreeFormats_SingleBook(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/audiobooks/Epic", "audiobook.json"): true,
	}
	classifier := newAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})
	detector := &defaultMediaTypeDetector{AudiobookClassifier: classifier}

	tmpM4b, _ := os.CreateTemp("", "test_*.m4b")
	tmpM4b.Close()
	defer os.Remove(tmpM4b.Name())
	tmpMp3, _ := os.CreateTemp("", "test_*.mp3")
	tmpMp3.Close()
	defer os.Remove(tmpMp3.Name())
	tmpFlac, _ := os.CreateTemp("", "test_*.flac")
	tmpFlac.Close()
	defer os.Remove(tmpFlac.Name())

	m4bInfo, _ := os.Stat(tmpM4b.Name())
	mp3Info, _ := os.Stat(tmpMp3.Name())
	flacInfo, _ := os.Stat(tmpFlac.Name())

	if r := detector.Detect("/audiobooks/Epic/book.m4b", m4bInfo); r != MediaTypeAudiobook {
		t.Errorf("M4B: got %s, want audiobook", r)
	}
	if r := detector.Detect("/audiobooks/Epic/chapter1.mp3", mp3Info); r != MediaTypeAudiobook {
		t.Errorf("MP3: got %s, want audiobook", r)
	}
	if r := detector.Detect("/audiobooks/Epic/part01.flac", flacInfo); r != MediaTypeAudiobook {
		t.Errorf("FLAC: got %s, want audiobook", r)
	}
}

func strPtrImporter(s string) *string {
	return &s
}
