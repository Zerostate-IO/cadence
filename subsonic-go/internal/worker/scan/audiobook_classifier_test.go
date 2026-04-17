package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAudiobookFolderClassifier_MarkerFileAudiobookJson(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/audiobooks/MyBook", "audiobook.json"): true,
		filepath.Join("/audiobooks/MyBook", "chapter1.mp3"):   true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})

	if !classifier.IsAudiobookFolder("/audiobooks/MyBook") {
		t.Error("directory with audiobook.json should be classified as audiobook folder")
	}
}

func TestAudiobookFolderClassifier_MarkerFileMetadataOpf(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/books/Novel", "metadata.opf"): true,
		filepath.Join("/books/Novel", "part01.flac"):  true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})

	if !classifier.IsAudiobookFolder("/books/Novel") {
		t.Error("directory with metadata.opf should be classified as audiobook folder")
	}
}

func TestAudiobookFolderClassifier_MarkerFileBookNfo(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/audio", "Story", "book.nfo"): true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})

	if !classifier.IsAudiobookFolder("/audio/Story") {
		t.Error("directory with book.nfo should be classified as audiobook folder")
	}
}

func TestAudiobookFolderClassifier_MarkerFileAudiobookNfo(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/audio", "Story", "audiobook.nfo"): true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})

	if !classifier.IsAudiobookFolder("/audio/Story") {
		t.Error("directory with audiobook.nfo should be classified as audiobook folder")
	}
}

func TestAudiobookFolderClassifier_NoMarkerFile(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/music/RockAlbum", "track01.mp3"): true,
		filepath.Join("/music/RockAlbum", "track02.mp3"): true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})

	if classifier.IsAudiobookFolder("/music/RockAlbum") {
		t.Error("directory without marker files should NOT be classified as audiobook folder")
	}
}

func TestAudiobookFolderClassifier_CacheHit(t *testing.T) {
	callCount := 0
	existingFiles := map[string]bool{
		filepath.Join("/audiobooks/Book", "audiobook.json"): true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		callCount++
		return existingFiles[path]
	})

	classifier.IsAudiobookFolder("/audiobooks/Book")
	firstCallCount := callCount
	classifier.IsAudiobookFolder("/audiobooks/Book")

	if callCount != firstCallCount {
		t.Errorf("second call should use cache, but fileExists was called again (calls: %d -> %d)", firstCallCount, callCount)
	}
}

func TestAudiobookFolderClassifier_CacheNegativeResult(t *testing.T) {
	callCount := 0
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		callCount++
		return false
	})

	classifier.IsAudiobookFolder("/music/Album")
	firstCallCount := callCount
	classifier.IsAudiobookFolder("/music/Album")

	if callCount != firstCallCount {
		t.Errorf("second call for non-audiobook dir should use cache, but fileExists was called again")
	}
}

func TestAudiobookFolderClassifier_Reset(t *testing.T) {
	callCount := 0
	existingFiles := map[string]bool{
		filepath.Join("/book", "audiobook.json"): true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		callCount++
		return existingFiles[path]
	})

	classifier.IsAudiobookFolder("/book")
	firstCallCount := callCount

	classifier.Reset()
	classifier.IsAudiobookFolder("/book")

	if callCount == firstCallCount {
		t.Error("after Reset(), classifier should re-check the directory")
	}
}

func TestMultiFileAudiobookExt(t *testing.T) {
	cases := []struct {
		ext  string
		want bool
	}{
		{".mp3", true},
		{".flac", true},
		{".m4b", false},
		{".ogg", false},
		{".wav", false},
		{".aac", false},
	}
	for _, tc := range cases {
		if got := isMultiFileAudiobookExt(tc.ext); got != tc.want {
			t.Errorf("isMultiFileAudiobookExt(%s) = %v, want %v", tc.ext, got, tc.want)
		}
	}
}

func TestParentDir(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"/audiobooks/Book/chapter1.mp3", "/audiobooks/Book"},
		{"/music/song.mp3", "/music"},
		{"track01.flac", ""},
	}
	for _, tc := range cases {
		if got := parentDir(tc.path); got != tc.want {
			t.Errorf("parentDir(%s) = %s, want %s", tc.path, got, tc.want)
		}
	}
}

func TestIsAudiobookMarkerExtension(t *testing.T) {
	if !isAudiobookMarkerExtension("book.nfo") {
		t.Error(".nfo files should be audiobook marker extensions")
	}
	if isAudiobookMarkerExtension("book.json") {
		t.Error(".json files should not be audiobook marker extensions")
	}
}

func TestDetector_M4BAlwaysAudiobook(t *testing.T) {
	detector := &DefaultMediaTypeDetector{}
	tmpFile, _ := os.CreateTemp("", "test_*.m4b")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("book.m4b", info)
	if result != MediaTypeAudiobook {
		t.Errorf("M4B without classifier should still be audiobook, got %s", result)
	}
}

func TestDetector_MP3InAudiobookFolder(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/audiobooks/MyBook", "audiobook.json"): true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})
	detector := &DefaultMediaTypeDetector{AudiobookClassifier: classifier}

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
	existingFiles := map[string]bool{}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})
	detector := &DefaultMediaTypeDetector{AudiobookClassifier: classifier}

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
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})
	detector := &DefaultMediaTypeDetector{AudiobookClassifier: classifier}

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
	existingFiles := map[string]bool{}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})
	detector := &DefaultMediaTypeDetector{AudiobookClassifier: classifier}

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
	detector := &DefaultMediaTypeDetector{}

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
	detector := &DefaultMediaTypeDetector{}

	tmpFile, _ := os.CreateTemp("", "test_*.aax")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("/book.aax", info)
	if result != MediaTypeAudio {
		t.Errorf("AAX (DRM) should be MediaTypeAudio, not audiobook, got %s", result)
	}
	if result == MediaTypeAudiobook {
		t.Error("AAX must NOT be classified as audiobook (DRM is out of scope)")
	}
}

func TestDetector_OGGAlwaysMusic(t *testing.T) {
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return true
	})
	detector := &DefaultMediaTypeDetector{AudiobookClassifier: classifier}

	tmpFile, _ := os.CreateTemp("", "test_*.ogg")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	info, _ := os.Stat(tmpFile.Name())

	result := detector.Detect("/audiobooks/Book/file.ogg", info)
	if result != MediaTypeMusic {
		t.Errorf("OGG should always be music even in audiobook folder, got %s", result)
	}
}

func TestDetector_AllThreeFormats_SingleBook(t *testing.T) {
	existingFiles := map[string]bool{
		filepath.Join("/audiobooks/Epic", "audiobook.json"): true,
	}
	classifier := NewAudiobookFolderClassifier(func(path string) bool {
		return existingFiles[path]
	})
	detector := &DefaultMediaTypeDetector{AudiobookClassifier: classifier}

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

	m4bResult := detector.Detect("/audiobooks/Epic/book.m4b", m4bInfo)
	mp3Result := detector.Detect("/audiobooks/Epic/chapter1.mp3", mp3Info)
	flacResult := detector.Detect("/audiobooks/Epic/part01.flac", flacInfo)

	if m4bResult != MediaTypeAudiobook {
		t.Errorf("M4B in audiobook folder: got %s, want audiobook", m4bResult)
	}
	if mp3Result != MediaTypeAudiobook {
		t.Errorf("MP3 in audiobook folder: got %s, want audiobook", mp3Result)
	}
	if flacResult != MediaTypeAudiobook {
		t.Errorf("FLAC in audiobook folder: got %s, want audiobook", flacResult)
	}
}
