package harmonia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/legend/subsonic-go/internal/config"
)

func enabledConfig(serverURL string) config.HarmoniaConfig {
	return config.HarmoniaConfig{
		Enabled:             true,
		BaseURL:             serverURL,
		IntegrationToken:    "test-token",
		PollInterval:        30 * time.Second,
		HTTPTimeout:         5 * time.Second,
		ConnectTimeout:      2 * time.Second,
		RetryCount:          0,
		HealthCheckInterval: 1 * time.Hour,
	}
}

func TestService_SubmitRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/integration/v1/health":
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok", Version: "1.0.0"})
		case "/integration/v1/requests":
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(RequestResponse{
				RequestID:      "req_new1",
				Status:         StatusSubmitted,
				ItemType:       ItemTypeAlbum,
				ProviderID:     "mbid_album1",
				Title:          "The Wall",
				Artist:         "Pink Floyd",
				ExternalUserID: "family_dad",
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			})
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	svc := NewService(enabledConfig(server.URL))
	svc.checkHealth(context.Background())

	localReq, err := svc.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_album1",
		ExternalUserID: "family_dad",
		Notes:          "please get the remaster",
	})
	if err != nil {
		t.Fatalf("SubmitRequest failed: %v", err)
	}
	if localReq.HarmoniaRequestID != "req_new1" {
		t.Errorf("expected HarmoniaRequestID=req_new1, got %s", localReq.HarmoniaRequestID)
	}
	if localReq.LastKnownStatus != StatusSubmitted {
		t.Errorf("expected status=submitted, got %s", localReq.LastKnownStatus)
	}
	if localReq.EntitySummary != "Pink Floyd - The Wall" {
		t.Errorf("expected entity summary, got %s", localReq.EntitySummary)
	}
}

func TestService_DuplicatePrevention(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/integration/v1/health":
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok"})
		case "/integration/v1/requests":
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(RequestResponse{
				RequestID:      "req_dup1",
				Status:         StatusSubmitted,
				ItemType:       ItemTypeAlbum,
				ProviderID:     "mbid_dup",
				Title:          "Test Album",
				ExternalUserID: "family_dad",
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			})
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	svc := NewService(enabledConfig(server.URL))
	svc.checkHealth(context.Background())

	_, err := svc.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_dup",
		ExternalUserID: "family_dad",
	})
	if err != nil {
		t.Fatalf("first SubmitRequest failed: %v", err)
	}

	_, err = svc.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_dup",
		ExternalUserID: "family_dad",
	})
	if err == nil {
		t.Fatal("expected duplicate error on second submission")
	}

	dupErr, ok := err.(*LocalDuplicateError)
	if !ok {
		t.Fatalf("expected LocalDuplicateError, got %T: %v", err, err)
	}
	if dupErr.Existing == nil {
		t.Error("expected Existing to be populated")
	}
}

func TestService_OutageDegradation(t *testing.T) {
	disabledSvc := NewService(config.HarmoniaConfig{Enabled: false})

	_, err := disabledSvc.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_test",
		ExternalUserID: "family_dad",
	})
	if err != ErrFeatureDisabled {
		t.Errorf("expected ErrFeatureDisabled, got %v", err)
	}

	_, err = disabledSvc.Search(context.Background(), SearchRequest{Query: "test"})
	if err != ErrFeatureDisabled {
		t.Errorf("expected ErrFeatureDisabled for search, got %v", err)
	}

	_, err = disabledSvc.ListUserRequests(context.Background(), "family_dad")
	if err != ErrFeatureDisabled {
		t.Errorf("expected ErrFeatureDisabled for list, got %v", err)
	}
}

func TestService_UnavailableProvider(t *testing.T) {
	svc := NewService(config.HarmoniaConfig{
		Enabled:             true,
		BaseURL:             "http://127.0.0.1:1",
		IntegrationToken:    "test-token",
		HTTPTimeout:         1 * time.Second,
		ConnectTimeout:      500 * time.Millisecond,
		RetryCount:          0,
		HealthCheckInterval: 1 * time.Hour,
	})

	svc.checkHealth(context.Background())

	if svc.IsHealthy() {
		t.Error("expected unhealthy when provider is unreachable")
	}

	_, err := svc.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_test",
		ExternalUserID: "family_dad",
	})
	if err == nil {
		t.Fatal("expected error when provider is unavailable")
	}
	if err != ErrProviderUnavailable {
		t.Errorf("expected ErrProviderUnavailable, got %v", err)
	}
}

func TestService_GetRequestStatus_CachedDuringOutage(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		switch r.URL.Path {
		case "/integration/v1/health":
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok"})
		case "/integration/v1/requests":
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(RequestResponse{
				RequestID:      "req_cached1",
				Status:         StatusSubmitted,
				ItemType:       ItemTypeAlbum,
				ProviderID:     "mbid_cached",
				Title:          "Cached Album",
				ExternalUserID: "family_dad",
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			})
		case "/integration/v1/requests/req_cached1":
			json.NewEncoder(w).Encode(RequestResponse{
				RequestID: "req_cached1",
				Status:    StatusFulfilling,
				Title:     "Cached Album",
				Artist:    "Test Artist",
			})
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	svc := NewService(enabledConfig(server.URL))
	svc.checkHealth(context.Background())

	localReq, _ := svc.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_cached",
		ExternalUserID: "family_dad",
	})

	result, err := svc.GetRequestStatus(context.Background(), localReq.LocalID)
	if err != nil {
		t.Fatalf("GetRequestStatus failed: %v", err)
	}
	if result.LastKnownStatus != StatusFulfilling {
		t.Errorf("expected status=fulfilling after sync, got %s", result.LastKnownStatus)
	}

	svc.healthMu.Lock()
	svc.healthy = false
	svc.healthMu.Unlock()

	cachedResult, err := svc.GetRequestStatus(context.Background(), localReq.LocalID)
	if err != nil {
		t.Fatalf("GetRequestStatus during outage should return cached data: %v", err)
	}
	if cachedResult.LastKnownStatus != StatusFulfilling {
		t.Errorf("expected cached status=fulfilling during outage, got %s", cachedResult.LastKnownStatus)
	}
}

func TestService_CancelRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/integration/v1/health":
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok"})
		case "/integration/v1/requests":
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(RequestResponse{
				RequestID:      "req_cancel_test",
				Status:         StatusSubmitted,
				ItemType:       ItemTypeAlbum,
				ProviderID:     "mbid_cancel",
				Title:          "Cancel Me",
				ExternalUserID: "family_dad",
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			})
		case "/integration/v1/requests/req_cancel_test/cancel":
			json.NewEncoder(w).Encode(RequestResponse{
				RequestID:  "req_cancel_test",
				Status:     StatusCancelled,
				ProviderID: "mbid_cancel",
			})
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	svc := NewService(enabledConfig(server.URL))
	svc.checkHealth(context.Background())

	localReq, _ := svc.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_cancel",
		ExternalUserID: "family_dad",
	})

	result, err := svc.CancelRequest(context.Background(), localReq.LocalID, "changed my mind")
	if err != nil {
		t.Fatalf("CancelRequest failed: %v", err)
	}
	if result.LastKnownStatus != StatusCancelled {
		t.Errorf("expected status=cancelled, got %s", result.LastKnownStatus)
	}

	_, err = svc.CancelRequest(context.Background(), localReq.LocalID, "cancel again")
	if err != ErrRequestTerminal {
		t.Errorf("expected ErrRequestTerminal for double-cancel, got %v", err)
	}
}

func TestService_CancelRequest_UnknownID(t *testing.T) {
	svc := NewService(enabledConfig("http://localhost:1"))
	_, err := svc.CancelRequest(context.Background(), "nonexistent_local_id", "")
	if err != ErrRequestNotFound {
		t.Errorf("expected ErrRequestNotFound, got %v", err)
	}
}

func TestService_Search(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/integration/v1/health":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok", Version: "1.0.0"})
		case "/integration/v1/search":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(SearchResponse{
				Items: []SearchItem{
					{ProviderID: "mbid_search1", ItemType: ItemTypeAlbum, Title: "Found Album"},
				},
				Total:   1,
				HasMore: false,
			})
		}
	}))
	defer server.Close()

	svc := NewService(enabledConfig(server.URL))
	svc.checkHealth(context.Background())

	resp, err := svc.Search(context.Background(), SearchRequest{
		Query: "pink floyd",
		Type:  ItemTypeAlbum,
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(resp.Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(resp.Items))
	}
}

func TestService_Search_Unhealthy(t *testing.T) {
	svc := NewService(enabledConfig("http://localhost:1"))
	svc.checkHealth(context.Background())

	_, err := svc.Search(context.Background(), SearchRequest{Query: "test"})
	if err != ErrProviderUnavailable {
		t.Errorf("expected ErrProviderUnavailable when unhealthy, got %v", err)
	}
}

func TestService_ListUserRequests_PopulatesEmptyCache(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/integration/v1/health":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok", Version: "1.0.0"})
		case "/integration/v1/requests":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(ListRequestsResponse{
				Items: []RequestResponse{
					{
						RequestID:      "req_remote_1",
						Status:         StatusFulfilling,
						ItemType:       ItemTypeAlbum,
						ProviderID:     "mbid_remote_1",
						Title:          "Wish You Were Here",
						Artist:         "Pink Floyd",
						ExternalUserID: "family_dad",
						CreatedAt:      time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC),
						UpdatedAt:      time.Date(2026, 4, 17, 10, 30, 0, 0, time.UTC),
					},
					{
						RequestID:      "req_remote_2",
						Status:         StatusAvailable,
						ItemType:       ItemTypeTrack,
						ProviderID:     "mbid_remote_2",
						Title:          "Comfortably Numb",
						Artist:         "Pink Floyd",
						ExternalUserID: "family_dad",
						CreatedAt:      time.Date(2026, 4, 16, 8, 0, 0, 0, time.UTC),
						UpdatedAt:      time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC),
					},
				},
				Total:   2,
				HasMore: false,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	svc := NewService(enabledConfig(server.URL))
	svc.checkHealth(context.Background())

	if len(svc.GetStore().ListByUser("family_dad")) != 0 {
		t.Fatal("expected empty cache before first call")
	}

	requests, err := svc.ListUserRequests(context.Background(), "family_dad")
	if err != nil {
		t.Fatalf("ListUserRequests failed: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests populated from Harmonia, got %d", len(requests))
	}

	var foundFulfilling, foundAvailable bool
	for _, req := range requests {
		switch req.HarmoniaRequestID {
		case "req_remote_1":
			foundFulfilling = true
			if req.LastKnownStatus != StatusFulfilling {
				t.Errorf("expected status=fulfilling, got %s", req.LastKnownStatus)
			}
			if req.EntitySummary != "Pink Floyd - Wish You Were Here" {
				t.Errorf("expected entity summary, got %s", req.EntitySummary)
			}
			if req.RequesterUserID != "family_dad" {
				t.Errorf("expected requester=family_dad, got %s", req.RequesterUserID)
			}
			if req.ProviderID != "mbid_remote_1" {
				t.Errorf("expected provider=mbid_remote_1, got %s", req.ProviderID)
			}
			if req.LocalID == "" {
				t.Error("expected local ID to be generated")
			}
		case "req_remote_2":
			foundAvailable = true
			if req.LastKnownStatus != StatusAvailable {
				t.Errorf("expected status=available, got %s", req.LastKnownStatus)
			}
		}
	}
	if !foundFulfilling || !foundAvailable {
		t.Error("expected both remote requests to be cached")
	}
}

func TestService_ListUserRequests_UpdatesExistingAndAddsNew(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/integration/v1/health":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok", Version: "1.0.0"})
		case "/integration/v1/requests":
			callCount++
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(ListRequestsResponse{
				Items: []RequestResponse{
					{
						RequestID:      "req_existing_one",
						Status:         StatusApproved,
						ItemType:       ItemTypeAlbum,
						ProviderID:     "mbid_existing",
						Title:          "Animals",
						Artist:         "Pink Floyd",
						ExternalUserID: "family_dad",
						CreatedAt:      time.Date(2026, 4, 17, 9, 0, 0, 0, time.UTC),
						UpdatedAt:      time.Date(2026, 4, 17, 11, 0, 0, 0, time.UTC),
					},
					{
						RequestID:      "req_new_from_sync",
						Status:         StatusSubmitted,
						ItemType:       ItemTypeBook,
						ProviderID:     "audible_B003",
						Title:          "Hitchhiker's Guide",
						Artist:         "Douglas Adams",
						ExternalUserID: "family_dad",
						CreatedAt:      time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC),
						UpdatedAt:      time.Date(2026, 4, 17, 10, 0, 0, 0, time.UTC),
					},
				},
				Total:   2,
				HasMore: false,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	svc := NewService(enabledConfig(server.URL))
	svc.checkHealth(context.Background())

	existing := &LocalRequest{
		HarmoniaRequestID: "req_existing_one",
		RequesterUserID:   "family_dad",
		ProviderID:        "mbid_existing",
		ItemType:          ItemTypeAlbum,
		EntitySummary:     "Pink Floyd - Animals",
		LastKnownStatus:   StatusSubmitted,
		LastSyncTime:      time.Now().Add(-1 * time.Hour),
		CreatedAt:         time.Now().Add(-2 * time.Hour),
	}
	_ = svc.GetStore().Store(existing)

	requests, err := svc.ListUserRequests(context.Background(), "family_dad")
	if err != nil {
		t.Fatalf("ListUserRequests failed: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests (1 updated + 1 new), got %d", len(requests))
	}

	updated, found := svc.GetStore().GetByHarmoniaID("req_existing_one")
	if !found {
		t.Fatal("expected existing request to still be found")
	}
	if updated.LastKnownStatus != StatusApproved {
		t.Errorf("expected existing request updated to approved, got %s", updated.LastKnownStatus)
	}
	if updated.LocalID != existing.LocalID {
		t.Error("expected same local ID preserved after update")
	}

	newEntry, found := svc.GetStore().GetByHarmoniaID("req_new_from_sync")
	if !found {
		t.Fatal("expected new request from sync to be cached")
	}
	if newEntry.LastKnownStatus != StatusSubmitted {
		t.Errorf("expected new request status=submitted, got %s", newEntry.LastKnownStatus)
	}
	if newEntry.RequesterUserID != "family_dad" {
		t.Errorf("expected requester=family_dad, got %s", newEntry.RequesterUserID)
	}
	if newEntry.ItemType != ItemTypeBook {
		t.Errorf("expected item_type=book, got %s", newEntry.ItemType)
	}
	if newEntry.EntitySummary != "Douglas Adams - Hitchhiker's Guide" {
		t.Errorf("expected entity summary, got %s", newEntry.EntitySummary)
	}
}

func TestService_ListUserRequests_ReturnsCachedOnOutage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/integration/v1/health":
			json.NewEncoder(w).Encode(HealthResponse{Status: "ok", Version: "1.0.0"})
		case "/integration/v1/requests":
			json.NewEncoder(w).Encode(ListRequestsResponse{
				Items: []RequestResponse{
					{
						RequestID:      "req_cached_only",
						Status:         StatusSubmitted,
						ItemType:       ItemTypeAlbum,
						ProviderID:     "mbid_cached",
						Title:          "Cached Album",
						ExternalUserID: "family_dad",
						CreatedAt:      time.Now(),
						UpdatedAt:      time.Now(),
					},
				},
				Total:   1,
				HasMore: false,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	svc := NewService(enabledConfig(server.URL))
	svc.checkHealth(context.Background())

	requests, _ := svc.ListUserRequests(context.Background(), "family_dad")
	if len(requests) != 1 {
		t.Fatalf("expected 1 request from healthy sync, got %d", len(requests))
	}

	svc.healthMu.Lock()
	svc.healthy = false
	svc.healthMu.Unlock()

	cached, err := svc.ListUserRequests(context.Background(), "family_dad")
	if err != nil {
		t.Fatalf("expected no error during outage, got %v", err)
	}
	if len(cached) != 1 {
		t.Errorf("expected 1 cached request during outage, got %d", len(cached))
	}
	if cached[0].HarmoniaRequestID != "req_cached_only" {
		t.Errorf("expected cached request, got %s", cached[0].HarmoniaRequestID)
	}
}
