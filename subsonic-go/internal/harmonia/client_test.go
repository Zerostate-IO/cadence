package harmonia

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/legend/subsonic-go/internal/config"
)

func testClient(handler http.Handler) *Client {
	server := httptest.NewServer(handler)
	return &Client{
		baseURL:    server.URL,
		token:      "test-integration-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}
}

func TestClient_Health(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/integration/v1/health" {
			t.Errorf("expected /integration/v1/health, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-integration-token" {
			t.Errorf("expected Bearer token, got %s", r.Header.Get("Authorization"))
		}
		json.NewEncoder(w).Encode(HealthResponse{
			Status:        "ok",
			Version:       "1.0.0",
			UptimeSeconds: 3600,
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-integration-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	resp, err := client.Health(context.Background())
	if err != nil {
		t.Fatalf("Health failed: %v", err)
	}
	if resp.Status != "ok" {
		t.Errorf("expected status=ok, got %s", resp.Status)
	}
	if resp.Version != "1.0.0" {
		t.Errorf("expected version=1.0.0, got %s", resp.Version)
	}
}

func TestClient_SubmitRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/integration/v1/requests" {
			t.Errorf("expected /integration/v1/requests, got %s", r.URL.Path)
		}

		var req SubmitRequest
		json.NewDecoder(r.Body).Decode(&req)

		if req.ItemType != ItemTypeAlbum {
			t.Errorf("expected item_type=album, got %s", req.ItemType)
		}
		if req.ExternalUserID != "family_dad" {
			t.Errorf("expected external_user_id=family_dad, got %s", req.ExternalUserID)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(RequestResponse{
			RequestID:      "req_new123",
			Status:         StatusSubmitted,
			ItemType:       req.ItemType,
			ProviderID:     req.ProviderID,
			Title:          "The Dark Side of the Moon",
			Artist:         "Pink Floyd",
			ExternalUserID: req.ExternalUserID,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-integration-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	resp, err := client.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_test",
		ExternalUserID: "family_dad",
		Notes:          "remaster preferred",
	})
	if err != nil {
		t.Fatalf("SubmitRequest failed: %v", err)
	}
	if resp.RequestID != "req_new123" {
		t.Errorf("expected request_id=req_new123, got %s", resp.RequestID)
	}
	if resp.Status != StatusSubmitted {
		t.Errorf("expected status=submitted, got %s", resp.Status)
	}
}

func TestClient_SubmitRequest_DuplicateConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: ErrorDetail{
				Code:    "duplicate_request",
				Message: "An active request already exists for this item",
				Details: map[string]any{
					"existing_request_id": "req_existing",
					"existing_status":     "pending_review",
				},
			},
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-integration-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	_, err := client.SubmitRequest(context.Background(), SubmitRequest{
		ItemType:       ItemTypeAlbum,
		ProviderID:     "mbid_dup",
		ExternalUserID: "family_dad",
	})
	if err == nil {
		t.Fatal("expected error for duplicate request")
	}

	dupErr := &DuplicateRequestError{}
	if !errors.As(err, &dupErr) {
		t.Fatalf("expected DuplicateRequestError, got %T: %v", err, err)
	}
	if dupErr.ExistingRequestID != "req_existing" {
		t.Errorf("expected existing_request_id=req_existing, got %s", dupErr.ExistingRequestID)
	}
}

func TestClient_GetRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/integration/v1/requests/req_test123" {
			t.Errorf("expected /integration/v1/requests/req_test123, got %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(RequestResponse{
			RequestID:  "req_test123",
			Status:     StatusFulfilling,
			Title:      "The Wall",
			Artist:     "Pink Floyd",
			ProviderID: "mbid_wall",
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-integration-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	resp, err := client.GetRequest(context.Background(), "req_test123")
	if err != nil {
		t.Fatalf("GetRequest failed: %v", err)
	}
	if resp.Status != StatusFulfilling {
		t.Errorf("expected status=fulfilling, got %s", resp.Status)
	}
}

func TestClient_UnauthorizedError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: ErrorDetail{
				Code:    "unauthorized",
				Message: "Invalid or missing integration token",
			},
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "bad-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	_, err := client.Health(context.Background())
	if err == nil {
		t.Fatal("expected error for unauthorized")
	}

	unauthErr := &UnauthorizedError{}
	if !errors.As(err, &unauthErr) {
		t.Fatalf("expected UnauthorizedError, got %T: %v", err, err)
	}
	if unauthErr.Code != "unauthorized" {
		t.Errorf("expected code=unauthorized, got %s", unauthErr.Code)
	}
}

func TestClient_NotFoundError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: ErrorDetail{
				Code:    "not_found",
				Message: "Request not found: req_nonexistent",
			},
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	_, err := client.GetRequest(context.Background(), "req_nonexistent")
	if err == nil {
		t.Fatal("expected error for not found")
	}

	nfErr := &NotFoundError{}
	if !errors.As(err, &nfErr) {
		t.Fatalf("expected NotFoundError, got %T: %v", err, err)
	}
	if nfErr.Code != "not_found" {
		t.Errorf("expected code=not_found, got %s", nfErr.Code)
	}
}

func TestClient_ConnectionFailure(t *testing.T) {
	cfg := config.HarmoniaConfig{
		BaseURL:          "http://127.0.0.1:1",
		IntegrationToken: "test-token",
		HTTPTimeout:      2 * time.Second,
		ConnectTimeout:   1 * time.Second,
		RetryCount:       0,
	}
	client := NewClient(cfg)

	_, err := client.Health(context.Background())
	if err == nil {
		t.Fatal("expected error for connection failure")
	}

	provErr := &ProviderUnavailableError{}
	if !errors.As(err, &provErr) {
		t.Errorf("expected ProviderUnavailableError, got %T: %v", err, err)
	}
}

func TestClient_CancelRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/integration/v1/requests/req_cancel1/cancel" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(RequestResponse{
			RequestID:  "req_cancel1",
			Status:     StatusCancelled,
			ProviderID: "mbid_cancel",
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	resp, err := client.CancelRequest(context.Background(), "req_cancel1", "no longer needed")
	if err != nil {
		t.Fatalf("CancelRequest failed: %v", err)
	}
	if resp.Status != StatusCancelled {
		t.Errorf("expected status=cancelled, got %s", resp.Status)
	}
}

func TestClient_Search(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/integration/v1/search" {
			t.Errorf("expected /integration/v1/search, got %s", r.URL.Path)
		}
		q := r.URL.Query().Get("q")
		if q != "pink floyd" {
			t.Errorf("expected q=pink floyd, got %s", q)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SearchResponse{
			Items: []SearchItem{
				{
					ProviderID: "mbid_1",
					ItemType:   ItemTypeAlbum,
					Title:      "The Dark Side of the Moon",
					Artist:     "Pink Floyd",
				},
			},
			Total:   1,
			HasMore: false,
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	resp, err := client.Search(context.Background(), SearchRequest{
		Query: "pink floyd",
		Type:  ItemTypeAlbum,
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(resp.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(resp.Items))
	}
	if resp.Items[0].Title != "The Dark Side of the Moon" {
		t.Errorf("unexpected title: %s", resp.Items[0].Title)
	}
}

func TestClient_ConnectTimeoutApplied(t *testing.T) {
	cfg := config.HarmoniaConfig{
		BaseURL:          "http://127.0.0.1:1",
		IntegrationToken: "test-token",
		HTTPTimeout:      2 * time.Second,
		ConnectTimeout:   200 * time.Millisecond,
		RetryCount:       0,
	}
	client := NewClient(cfg)

	start := time.Now()
	_, err := client.Health(context.Background())
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected error connecting to unreachable host")
	}
	if elapsed > 5*time.Second {
		t.Errorf("connect took %v — ConnectTimeout (200ms) was not applied", elapsed)
	}
}

func TestClient_GetItem_ReturnsDetailWithExistingRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/integration/v1/items/mbid_detail_test" {
			t.Errorf("expected /integration/v1/items/mbid_detail_test, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ItemDetailResponse{
			ProviderID: "mbid_detail_test",
			ItemType:   ItemTypeAlbum,
			Title:      "Wish You Were Here",
			Artist:     "Pink Floyd",
			Year:       1975,
			LocalAvailability: &LocalAvailability{
				AvailableLocally: false,
			},
			ExistingRequest: &ExistingRequest{
				RequestID: "req_existing_detail",
				Status:    StatusPendingReview,
			},
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	resp, err := client.GetItem(context.Background(), "mbid_detail_test")
	if err != nil {
		t.Fatalf("GetItem failed: %v", err)
	}
	if resp.Title != "Wish You Were Here" {
		t.Errorf("expected title=Wish You Were Here, got %s", resp.Title)
	}
	if resp.ExistingRequest == nil {
		t.Fatal("expected ExistingRequest to be populated from item detail endpoint")
	}
	if resp.ExistingRequest.RequestID != "req_existing_detail" {
		t.Errorf("expected existing_request_id=req_existing_detail, got %s", resp.ExistingRequest.RequestID)
	}
	if resp.ExistingRequest.Status != StatusPendingReview {
		t.Errorf("expected existing status=pending_review, got %s", resp.ExistingRequest.Status)
	}
}

func TestClient_GetItem_NoExistingRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ItemDetailResponse{
			ProviderID: "mbid_no_req",
			ItemType:   ItemTypeAlbum,
			Title:      "Animals",
			Artist:     "Pink Floyd",
		})
	}))
	defer server.Close()

	client := &Client{
		baseURL:    server.URL,
		token:      "test-token",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		retryCount: 1,
	}

	resp, err := client.GetItem(context.Background(), "mbid_no_req")
	if err != nil {
		t.Fatalf("GetItem failed: %v", err)
	}
	if resp.ExistingRequest != nil {
		t.Error("expected ExistingRequest to be nil when no request exists")
	}
}
