package harmonia

import (
	"testing"
	"time"
)

func TestRequestStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		status   RequestStatus
		terminal bool
	}{
		{StatusSubmitted, false},
		{StatusPendingReview, false},
		{StatusApproved, false},
		{StatusFulfilling, false},
		{StatusAvailable, true},
		{StatusFailed, true},
		{StatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if got := tt.status.IsTerminal(); got != tt.terminal {
				t.Errorf("IsTerminal() = %v, want %v", got, tt.terminal)
			}
		})
	}
}

func TestRequestStore_StoreAndGet(t *testing.T) {
	store := NewRequestStore()

	req := &LocalRequest{
		HarmoniaRequestID: "req_abc123",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_test123",
		ItemType:          ItemTypeAlbum,
		EntitySummary:     "Pink Floyd - The Dark Side of the Moon",
		LastKnownStatus:   StatusSubmitted,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}

	if err := store.Store(req); err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if req.LocalID == "" {
		t.Error("expected LocalID to be generated")
	}

	got, found := store.Get(req.LocalID)
	if !found {
		t.Fatal("expected to find stored request")
	}
	if got.HarmoniaRequestID != "req_abc123" {
		t.Errorf("expected HarmoniaRequestID=req_abc123, got %s", got.HarmoniaRequestID)
	}
	if got.RequesterUserID != "family_dad" {
		t.Errorf("expected RequesterUserID=family_dad, got %s", got.RequesterUserID)
	}
}

func TestRequestStore_GetByHarmoniaID(t *testing.T) {
	store := NewRequestStore()

	req := &LocalRequest{
		HarmoniaRequestID: "req_xyz789",
		RequesterUserID:   "family_mom",
		ProviderID:        "mbid_test456",
		ItemType:          ItemTypeTrack,
		LastKnownStatus:   StatusFulfilling,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}

	_ = store.Store(req)

	got, found := store.GetByHarmoniaID("req_xyz789")
	if !found {
		t.Fatal("expected to find by Harmonia request ID")
	}
	if got.LocalID != req.LocalID {
		t.Error("expected same local ID")
	}
}

func TestRequestStore_HasActiveRequest(t *testing.T) {
	store := NewRequestStore()

	req := &LocalRequest{
		HarmoniaRequestID: "req_active1",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_album1",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusSubmitted,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(req)

	if !store.HasActiveRequest("family_dad", "mbid_album1", ItemTypeAlbum) {
		t.Error("expected active request to be found")
	}

	if store.HasActiveRequest("family_mom", "mbid_album1", ItemTypeAlbum) {
		t.Error("expected no active request for different user")
	}

	if store.HasActiveRequest("family_dad", "mbid_other", ItemTypeAlbum) {
		t.Error("expected no active request for different provider ID")
	}
}

func TestRequestStore_ActiveRequestBecomesTerminal(t *testing.T) {
	store := NewRequestStore()

	req := &LocalRequest{
		HarmoniaRequestID: "req_term1",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_album1",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusFulfilling,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(req)

	if !store.HasActiveRequest("family_dad", "mbid_album1", ItemTypeAlbum) {
		t.Error("expected active request before terminal transition")
	}

	_ = store.UpdateStatus(req.LocalID, StatusAvailable, "")

	if store.HasActiveRequest("family_dad", "mbid_album1", ItemTypeAlbum) {
		t.Error("expected no active request after terminal transition")
	}
}

func TestRequestStore_DeduplicationGuard(t *testing.T) {
	store := NewRequestStore()

	req1 := &LocalRequest{
		HarmoniaRequestID: "req_dup1",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_dup_album",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusSubmitted,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(req1)

	active, found := store.GetActiveRequest("family_dad", "mbid_dup_album", ItemTypeAlbum)
	if !found {
		t.Fatal("expected to find active request")
	}
	if active.HarmoniaRequestID != "req_dup1" {
		t.Errorf("expected req_dup1, got %s", active.HarmoniaRequestID)
	}

	_ = store.UpdateStatus(req1.LocalID, StatusFailed, "download error")

	_, found = store.GetActiveRequest("family_dad", "mbid_dup_album", ItemTypeAlbum)
	if found {
		t.Error("expected no active request after failure (terminal state)")
	}
}

func TestRequestStore_UpdateStatus(t *testing.T) {
	store := NewRequestStore()

	req := &LocalRequest{
		HarmoniaRequestID: "req_update1",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_update",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusSubmitted,
		LastSyncTime:      time.Now().Add(-1 * time.Hour),
		CreatedAt:         time.Now().Add(-2 * time.Hour),
	}
	_ = store.Store(req)

	beforeUpdate := time.Now()
	_ = store.UpdateStatus(req.LocalID, StatusFulfilling, "")

	got, _ := store.Get(req.LocalID)
	if got.LastKnownStatus != StatusFulfilling {
		t.Errorf("expected status=fulfilling, got %s", got.LastKnownStatus)
	}
	if got.LastSyncTime.Before(beforeUpdate) {
		t.Error("expected LastSyncTime to be updated")
	}
}

func TestRequestStore_UpdateFromHarmonia(t *testing.T) {
	store := NewRequestStore()

	req := &LocalRequest{
		HarmoniaRequestID: "req_sync1",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_sync",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusSubmitted,
		LastSyncTime:      time.Now().Add(-1 * time.Hour),
		CreatedAt:         time.Now().Add(-2 * time.Hour),
	}
	_ = store.Store(req)

	harmoniaResp := &RequestResponse{
		RequestID:  "req_sync1",
		Status:     StatusFulfilling,
		Title:      "The Wall",
		Artist:     "Pink Floyd",
		ProviderID: "mbid_sync",
	}
	_ = store.UpdateFromHarmonia(req.LocalID, harmoniaResp)

	got, _ := store.Get(req.LocalID)
	if got.LastKnownStatus != StatusFulfilling {
		t.Errorf("expected status=fulfilling, got %s", got.LastKnownStatus)
	}
	if got.EntitySummary != "Pink Floyd - The Wall" {
		t.Errorf("expected entity summary updated, got %s", got.EntitySummary)
	}
	if got.ErrorMessage != "" {
		t.Errorf("expected empty error message after successful sync, got %s", got.ErrorMessage)
	}
}

func TestRequestStore_SetError(t *testing.T) {
	store := NewRequestStore()

	req := &LocalRequest{
		HarmoniaRequestID: "req_err1",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_err",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusSubmitted,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(req)

	_ = store.SetError(req.LocalID, "connection refused")

	got, _ := store.Get(req.LocalID)
	if got.ErrorMessage != "connection refused" {
		t.Errorf("expected error message 'connection refused', got %s", got.ErrorMessage)
	}
}

func TestRequestStore_ListByUser(t *testing.T) {
	store := NewRequestStore()

	for i := 0; i < 3; i++ {
		req := &LocalRequest{
			HarmoniaRequestID: "req_user_" + string(rune('a'+i)),
			RequesterUserID:   "family_dad",
			ProviderID:        "mbid_" + string(rune('a'+i)),
			ItemType:          ItemTypeAlbum,
			LastKnownStatus:   StatusSubmitted,
			LastSyncTime:      time.Now(),
			CreatedAt:         time.Now(),
		}
		_ = store.Store(req)
	}

	req4 := &LocalRequest{
		HarmoniaRequestID: "req_other",
		RequesterUserID:   "family_mom",
		ProviderID:        "mbid_other",
		ItemType:          ItemTypeTrack,
		LastKnownStatus:   StatusSubmitted,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(req4)

	dadReqs := store.ListByUser("family_dad")
	if len(dadReqs) != 3 {
		t.Errorf("expected 3 requests for family_dad, got %d", len(dadReqs))
	}

	momReqs := store.ListByUser("family_mom")
	if len(momReqs) != 1 {
		t.Errorf("expected 1 request for family_mom, got %d", len(momReqs))
	}
}

func TestRequestStore_ListActive(t *testing.T) {
	store := NewRequestStore()

	active := &LocalRequest{
		HarmoniaRequestID: "req_active",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_active",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusFulfilling,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(active)

	terminal := &LocalRequest{
		HarmoniaRequestID: "req_terminal",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_terminal",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusAvailable,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(terminal)

	activeReqs := store.ListActive()
	if len(activeReqs) != 1 {
		t.Errorf("expected 1 active request, got %d", len(activeReqs))
	}
	if activeReqs[0].HarmoniaRequestID != "req_active" {
		t.Errorf("expected req_active, got %s", activeReqs[0].HarmoniaRequestID)
	}
}

func TestRequestStore_RemoveTerminal(t *testing.T) {
	store := NewRequestStore()

	active := &LocalRequest{
		HarmoniaRequestID: "req_alive",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_alive",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusFulfilling,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(active)

	terminal := &LocalRequest{
		HarmoniaRequestID: "req_dead",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_dead",
		ItemType:          ItemTypeAlbum,
		LastKnownStatus:   StatusFailed,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}
	_ = store.Store(terminal)

	removed := store.RemoveTerminal()
	if removed != 1 {
		t.Errorf("expected 1 removed, got %d", removed)
	}

	if _, found := store.Get(terminal.LocalID); found {
		t.Error("expected terminal request to be removed")
	}
	if _, found := store.Get(active.LocalID); !found {
		t.Error("expected active request to remain")
	}
}
