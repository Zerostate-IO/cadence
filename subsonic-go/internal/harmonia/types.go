package harmonia

import "time"

type RequestStatus string

const (
	StatusSubmitted     RequestStatus = "submitted"
	StatusPendingReview RequestStatus = "pending_review"
	StatusApproved      RequestStatus = "approved"
	StatusFulfilling    RequestStatus = "fulfilling"
	StatusAvailable     RequestStatus = "available"
	StatusFailed        RequestStatus = "failed"
	StatusCancelled     RequestStatus = "cancelled"
)

func (s RequestStatus) IsTerminal() bool {
	return s == StatusAvailable || s == StatusFailed || s == StatusCancelled
}

type ItemType string

const (
	ItemTypeArtist ItemType = "artist"
	ItemTypeAlbum  ItemType = "album"
	ItemTypeTrack  ItemType = "track"
	ItemTypeBook   ItemType = "book"
)

type HealthResponse struct {
	Status        string `json:"status"`
	Version       string `json:"version"`
	UptimeSeconds int64  `json:"uptime_seconds"`
}

type SearchRequest struct {
	Query  string   `json:"q"`
	Type   ItemType `json:"type,omitempty"`
	Limit  int      `json:"limit,omitempty"`
	Cursor string   `json:"cursor,omitempty"`
}

type SearchItem struct {
	ProviderID        string             `json:"provider_id"`
	ItemType          ItemType           `json:"item_type"`
	Title             string             `json:"title"`
	Artist            string             `json:"artist,omitempty"`
	Year              int                `json:"year,omitempty"`
	ThumbnailURL      string             `json:"thumbnail_url,omitempty"`
	Metadata          map[string]any     `json:"metadata,omitempty"`
	LocalAvailability *LocalAvailability `json:"local_availability,omitempty"`
}

type LocalAvailability struct {
	AvailableLocally bool   `json:"available_locally"`
	MatchType        string `json:"match_type"`
	LocalItemID      string `json:"local_item_id"`
}

type ExistingRequest struct {
	RequestID string        `json:"request_id"`
	Status    RequestStatus `json:"status"`
}

type ItemDetailResponse struct {
	ProviderID        string             `json:"provider_id"`
	ItemType          ItemType           `json:"item_type"`
	Title             string             `json:"title"`
	Artist            string             `json:"artist,omitempty"`
	Year              int                `json:"year,omitempty"`
	ThumbnailURL      string             `json:"thumbnail_url,omitempty"`
	Metadata          map[string]any     `json:"metadata,omitempty"`
	LocalAvailability *LocalAvailability `json:"local_availability,omitempty"`
	ExistingRequest   *ExistingRequest   `json:"existing_request,omitempty"`
}

type SearchResponse struct {
	Items   []SearchItem `json:"items"`
	Total   int          `json:"total"`
	Cursor  string       `json:"cursor"`
	HasMore bool         `json:"has_more"`
}

type SubmitRequest struct {
	ItemType       ItemType `json:"item_type"`
	ProviderID     string   `json:"provider_id"`
	ExternalUserID string   `json:"external_user_id"`
	Notes          string   `json:"notes,omitempty"`
	IdempotencyKey string   `json:"-"`
}

type RequestResponse struct {
	RequestID      string        `json:"request_id"`
	Status         RequestStatus `json:"status"`
	ItemType       ItemType      `json:"item_type"`
	ProviderID     string        `json:"provider_id"`
	Title          string        `json:"title"`
	Artist         string        `json:"artist,omitempty"`
	ExternalUserID string        `json:"external_user_id"`
	Notes          string        `json:"notes,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	FailureReason  string        `json:"failure_reason,omitempty"`
	LocalItemID    string        `json:"local_item_id,omitempty"`
}

type ListRequestsResponse struct {
	Items   []RequestResponse `json:"items"`
	Total   int               `json:"total"`
	Cursor  string            `json:"cursor"`
	HasMore bool              `json:"has_more"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}
