package response

import (
	"encoding/xml"
	"testing"
)

func TestAudiobookEntry_XMLSerialization(t *testing.T) {
	entry := AudiobookEntry{
		ID:             "ab-1",
		Title:          "The Hitchhiker's Guide",
		Author:         "Douglas Adams",
		Narrator:       "Stephen Fry",
		SeriesID:       "series-1",
		SeriesName:     "The Trilogy",
		SeriesPosition: "1",
		Duration:       3600,
		ChapterCount:   12,
		Year:           2005,
		Genre:          "Sci-Fi",
	}

	data, err := xml.Marshal(entry)
	if err != nil {
		t.Fatalf("failed to marshal AudiobookEntry: %v", err)
	}

	var decoded AudiobookEntry
	if err := xml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal AudiobookEntry: %v", err)
	}

	if decoded.ID != "ab-1" {
		t.Errorf("ID = %s, want ab-1", decoded.ID)
	}
	if decoded.Title != "The Hitchhiker's Guide" {
		t.Errorf("Title = %s, want 'The Hitchhiker's Guide'", decoded.Title)
	}
	if decoded.Narrator != "Stephen Fry" {
		t.Errorf("Narrator = %s, want Stephen Fry", decoded.Narrator)
	}
	if decoded.SeriesPosition != "1" {
		t.Errorf("SeriesPosition = %s, want 1", decoded.SeriesPosition)
	}
	if decoded.Duration != 3600 {
		t.Errorf("Duration = %d, want 3600", decoded.Duration)
	}
}

func TestAudiobookChapterEntry_XMLSerialization(t *testing.T) {
	ch := AudiobookChapterEntry{
		ID:            "ch-5",
		ChapterNumber: 5,
		Title:         "Chapter Five",
		Duration:      1800000,
	}

	data, err := xml.Marshal(ch)
	if err != nil {
		t.Fatalf("failed to marshal AudiobookChapterEntry: %v", err)
	}

	var decoded AudiobookChapterEntry
	if err := xml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.ChapterNumber != 5 {
		t.Errorf("ChapterNumber = %d, want 5", decoded.ChapterNumber)
	}
	if decoded.Duration != 1800000 {
		t.Errorf("Duration = %d, want 1800000", decoded.Duration)
	}
}

func TestAudiobookProgressEntry_XMLSerialization(t *testing.T) {
	p := AudiobookProgressEntry{
		AudiobookID:    "ab-1",
		CurrentChapter: "ch-3",
		Position:       1800000,
		IsFinished:     false,
		LastPlayedAt:   "2026-04-17T10:00:00Z",
	}

	data, err := xml.Marshal(p)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded AudiobookProgressEntry
	if err := xml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.AudiobookID != "ab-1" {
		t.Errorf("AudiobookID = %s, want ab-1", decoded.AudiobookID)
	}
	if decoded.Position != 1800000 {
		t.Errorf("Position = %d, want 1800000", decoded.Position)
	}
	if decoded.IsFinished {
		t.Error("IsFinished should be false")
	}
}

func TestAudiobookSeriesEntry_XMLSerialization(t *testing.T) {
	s := AudiobookSeriesEntry{
		ID:          "series-1",
		Name:        "The Expanse",
		BookCount:   9,
		Description: "A sci-fi series",
	}

	data, err := xml.Marshal(s)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded AudiobookSeriesEntry
	if err := xml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Name != "The Expanse" {
		t.Errorf("Name = %s, want The Expanse", decoded.Name)
	}
	if decoded.BookCount != 9 {
		t.Errorf("BookCount = %d, want 9", decoded.BookCount)
	}
}

func TestAudiobooksResponse_Wrapper(t *testing.T) {
	resp := AudiobooksResponse{
		BaseResponse: NewSuccessResponse(),
		Audiobooks: &AudiobookList{
			Books: []AudiobookEntry{
				{ID: "1", Title: "Book One"},
				{ID: "2", Title: "Book Two"},
			},
		},
	}

	if len(resp.Audiobooks.Books) != 2 {
		t.Errorf("len(Books) = %d, want 2", len(resp.Audiobooks.Books))
	}
	if resp.Audiobooks.Books[0].Title != "Book One" {
		t.Errorf("Books[0].Title = %s, want Book One", resp.Audiobooks.Books[0].Title)
	}
}

func TestAudiobookDetail_WithChapters(t *testing.T) {
	detail := AudiobookDetail{
		AudiobookEntry: AudiobookEntry{ID: "1", Title: "My Book"},
		Chapters: []AudiobookChapterEntry{
			{ID: "ch1", ChapterNumber: 1, Title: "Intro", Duration: 300000},
			{ID: "ch2", ChapterNumber: 2, Title: "Main", Duration: 600000},
		},
	}

	if len(detail.Chapters) != 2 {
		t.Fatalf("len(Chapters) = %d, want 2", len(detail.Chapters))
	}
	if detail.Chapters[0].Title != "Intro" {
		t.Errorf("Chapters[0].Title = %s, want Intro", detail.Chapters[0].Title)
	}
	if detail.Chapters[1].ChapterNumber != 2 {
		t.Errorf("Chapters[1].ChapterNumber = %d, want 2", detail.Chapters[1].ChapterNumber)
	}
}
