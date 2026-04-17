package repo

import (
	"testing"
	"time"
)

func TestAudiobookModel_FieldsRoundTrip(t *testing.T) {
	now := time.Now()
	seriesID := int64(42)

	book := Audiobook{
		ID:              1,
		Title:           "The Hitchhiker's Guide to the Galaxy",
		Author:          "Douglas Adams",
		Narrator:        "Stephen Fry",
		SeriesID:        &seriesID,
		SeriesPosition:  "1",
		Description:     "A comedic science fiction series",
		CoverArtPath:    "/audio/books/hitchhikers/cover.jpg",
		DurationSeconds: 3600,
		FileCount:       1,
		ChapterCount:    12,
		Year:            2005,
		Genre:           "Science Fiction",
		Format:          "m4b",
		Path:            "/audio/books/hitchhikers",
		IsPresent:       true,
		LastScannedAt:   &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if book.Title != "The Hitchhiker's Guide to the Galaxy" {
		t.Errorf("Title = %s, want 'The Hitchhiker's Guide to the Galaxy'", book.Title)
	}
	if book.Author != "Douglas Adams" {
		t.Errorf("Author = %s, want Douglas Adams", book.Author)
	}
	if book.Narrator != "Stephen Fry" {
		t.Errorf("Narrator = %s, want Stephen Fry", book.Narrator)
	}
	if book.SeriesID == nil || *book.SeriesID != 42 {
		t.Errorf("SeriesID = %v, want 42", book.SeriesID)
	}
	if book.SeriesPosition != "1" {
		t.Errorf("SeriesPosition = %s, want 1", book.SeriesPosition)
	}
	if book.Format != "m4b" {
		t.Errorf("Format = %s, want m4b", book.Format)
	}
	if book.ChapterCount != 12 {
		t.Errorf("ChapterCount = %d, want 12", book.ChapterCount)
	}
}

func TestAudiobookModel_NonIntegerSeriesPosition(t *testing.T) {
	book := Audiobook{
		Title:          "A Book",
		SeriesPosition: "1.5",
	}
	if book.SeriesPosition != "1.5" {
		t.Errorf("SeriesPosition = %s, want 1.5", book.SeriesPosition)
	}

	book.SeriesPosition = "prequel"
	if book.SeriesPosition != "prequel" {
		t.Errorf("SeriesPosition = %s, want prequel", book.SeriesPosition)
	}
}

func TestAudiobookModel_NilableFields(t *testing.T) {
	book := Audiobook{
		Title: "Standalone Book",
	}

	if book.SeriesID != nil {
		t.Error("SeriesID should be nil for standalone book")
	}
	if book.FolderID != nil {
		t.Error("FolderID should be nil when not set")
	}
	if book.LastScannedAt != nil {
		t.Error("LastScannedAt should be nil when not set")
	}
}

func TestAudiobookChapterModel_FieldsRoundTrip(t *testing.T) {
	mediaFileID := int64(100)

	ch := AudiobookChapter{
		ID:                1,
		AudiobookID:       10,
		MediaFileID:       &mediaFileID,
		ChapterNumber:     3,
		Title:             "The Restaurant at the End of the Universe",
		StartOffsetMillis: 7200000,
		DurationMillis:    int64Ptr(3600000),
		CreatedAt:         time.Now(),
	}

	if ch.AudiobookID != 10 {
		t.Errorf("AudiobookID = %d, want 10", ch.AudiobookID)
	}
	if ch.MediaFileID == nil || *ch.MediaFileID != 100 {
		t.Errorf("MediaFileID = %v, want 100", ch.MediaFileID)
	}
	if ch.ChapterNumber != 3 {
		t.Errorf("ChapterNumber = %d, want 3", ch.ChapterNumber)
	}
	if ch.StartOffsetMillis != 7200000 {
		t.Errorf("StartOffsetMillis = %d, want 7200000", ch.StartOffsetMillis)
	}
}

func TestAudiobookChapterModel_MultiFileBook(t *testing.T) {
	parts := []AudiobookChapter{
		{AudiobookID: 1, ChapterNumber: 1, MediaFileID: int64Ptr(100), Title: "Part 1"},
		{AudiobookID: 1, ChapterNumber: 2, MediaFileID: int64Ptr(101), Title: "Part 2"},
		{AudiobookID: 1, ChapterNumber: 3, MediaFileID: int64Ptr(102), Title: "Part 3"},
	}

	for i, ch := range parts {
		if ch.ChapterNumber != i+1 {
			t.Errorf("parts[%d].ChapterNumber = %d, want %d", i, ch.ChapterNumber, i+1)
		}
		if ch.MediaFileID == nil {
			t.Errorf("parts[%d].MediaFileID should not be nil for multi-file book", i)
		}
	}
}

func TestAudiobookChapterModel_SingleFileBook(t *testing.T) {
	chapters := []AudiobookChapter{
		{AudiobookID: 1, ChapterNumber: 1, MediaFileID: int64Ptr(200), StartOffsetMillis: 0, DurationMillis: int64Ptr(1800000)},
		{AudiobookID: 1, ChapterNumber: 2, MediaFileID: int64Ptr(200), StartOffsetMillis: 1800000, DurationMillis: int64Ptr(2400000)},
		{AudiobookID: 1, ChapterNumber: 3, MediaFileID: int64Ptr(200), StartOffsetMillis: 4200000, DurationMillis: int64Ptr(3000000)},
	}

	sameFile := *chapters[0].MediaFileID
	for _, ch := range chapters {
		if ch.MediaFileID == nil {
			t.Error("MediaFileID should not be nil")
		} else if *ch.MediaFileID != sameFile {
			t.Errorf("single-file book should have same MediaFileID for all chapters, got %d", *ch.MediaFileID)
		}
	}

	if chapters[2].StartOffsetMillis != 4200000 {
		t.Errorf("chapter 3 offset = %d, want 4200000", chapters[2].StartOffsetMillis)
	}
}

func TestAudiobookProgressModel_ChapterAwareProgress(t *testing.T) {
	now := time.Now()
	chapterID := int64(5)
	mediaFileID := int64(200)

	progress := AudiobookProgress{
		ID:                  1,
		AudiobookID:         10,
		Username:            "alice",
		CurrentChapterID:    &chapterID,
		CurrentMediaFileID:  &mediaFileID,
		PositionMillis:      1800000,
		TotalListenedMillis: 7200000,
		IsFinished:          false,
		LastPlayedAt:        &now,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if progress.CurrentChapterID == nil || *progress.CurrentChapterID != 5 {
		t.Errorf("CurrentChapterID = %v, want 5", progress.CurrentChapterID)
	}
	if progress.PositionMillis != 1800000 {
		t.Errorf("PositionMillis = %d, want 1800000 (30 min into chapter)", progress.PositionMillis)
	}
	if progress.TotalListenedMillis != 7200000 {
		t.Errorf("TotalListenedMillis = %d, want 7200000 (2 hours total)", progress.TotalListenedMillis)
	}
	if progress.IsFinished {
		t.Error("IsFinished should be false")
	}
}

func TestAudiobookProgressModel_SurvivesChapterBoundary(t *testing.T) {
	ch1ID := int64(1)
	ch2ID := int64(2)
	file1ID := int64(100)
	file2ID := int64(101)

	progress := AudiobookProgress{
		AudiobookID:         1,
		Username:            "bob",
		CurrentChapterID:    &ch1ID,
		CurrentMediaFileID:  &file1ID,
		PositionMillis:      3500000,
		TotalListenedMillis: 3500000,
	}

	if *progress.CurrentChapterID != ch1ID {
		t.Errorf("progress tracks chapter 1, got chapter %d", *progress.CurrentChapterID)
	}

	progress.CurrentChapterID = &ch2ID
	progress.CurrentMediaFileID = &file2ID
	progress.PositionMillis = 0
	progress.TotalListenedMillis = 3600000

	if *progress.CurrentChapterID != ch2ID {
		t.Errorf("after chapter boundary, should track chapter 2, got %d", *progress.CurrentChapterID)
	}
	if progress.PositionMillis != 0 {
		t.Errorf("after chapter boundary, position should reset to 0, got %d", progress.PositionMillis)
	}
	if progress.TotalListenedMillis != 3600000 {
		t.Errorf("total listened should accumulate across chapters, got %d", progress.TotalListenedMillis)
	}
}

func TestAudiobookProgressModel_SurvivesFileChange(t *testing.T) {
	oldFileID := int64(100)
	newFileID := int64(200)

	progress := AudiobookProgress{
		AudiobookID:         1,
		Username:            "carol",
		CurrentMediaFileID:  &oldFileID,
		PositionMillis:      1000000,
		TotalListenedMillis: 1000000,
	}

	progress.CurrentMediaFileID = &newFileID
	progress.PositionMillis = 0
	progress.TotalListenedMillis = 3600000

	if *progress.CurrentMediaFileID != newFileID {
		t.Errorf("progress should track new file after file change, got %d", *progress.CurrentMediaFileID)
	}
	if progress.AudiobookID != 1 {
		t.Errorf("audiobook identity should not change when file changes, got %d", progress.AudiobookID)
	}
}

func TestAudiobookProgressModel_MarkFinished(t *testing.T) {
	progress := AudiobookProgress{
		AudiobookID:         1,
		Username:            "dave",
		TotalListenedMillis: 7200000,
		IsFinished:          false,
	}

	progress.IsFinished = true
	progress.PositionMillis = 0

	if !progress.IsFinished {
		t.Error("book should be marked as finished")
	}
	if progress.PositionMillis != 0 {
		t.Errorf("finished book position should be 0, got %d", progress.PositionMillis)
	}
}

func TestAudiobookSeriesModel_FieldsRoundTrip(t *testing.T) {
	now := time.Now()

	series := AudiobookSeries{
		ID:          1,
		Name:        "The Expanse",
		Description: "A science fiction series by James S.A. Corey",
		BookCount:   9,
		IsPresent:   true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if series.Name != "The Expanse" {
		t.Errorf("Name = %s, want 'The Expanse'", series.Name)
	}
	if series.BookCount != 9 {
		t.Errorf("BookCount = %d, want 9", series.BookCount)
	}
}

func TestAudiobookSeriesModel_BookCountUpdate(t *testing.T) {
	series := AudiobookSeries{
		Name:      "Test Series",
		BookCount: 3,
	}

	series.BookCount = 4
	if series.BookCount != 4 {
		t.Errorf("BookCount should be updateable, got %d", series.BookCount)
	}
}

func TestStrOrNull(t *testing.T) {
	tests := []struct {
		input string
		isNil bool
	}{
		{"hello", false},
		{"", true},
		{"world", false},
	}

	for _, tc := range tests {
		result := strOrNull(tc.input)
		if tc.isNil && result != nil {
			t.Errorf("strOrNull(%q) should be nil", tc.input)
		}
		if !tc.isNil {
			if result == nil {
				t.Errorf("strOrNull(%q) should not be nil", tc.input)
			} else if *result != tc.input {
				t.Errorf("strOrNull(%q) = %q, want %q", tc.input, *result, tc.input)
			}
		}
	}
}

func TestIntOrNull(t *testing.T) {
	result := intOrNull(0)
	if result != nil {
		t.Errorf("intOrNull(0) should be nil, got %d", *result)
	}

	result = intOrNull(42)
	if result == nil {
		t.Error("intOrNull(42) should not be nil")
	} else if *result != 42 {
		t.Errorf("intOrNull(42) = %d, want 42", *result)
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}
