package harmonia

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/legend/subsonic-go/internal/websession"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/harmonia/search", h.handleSearch)
	mux.HandleFunc("/api/harmonia/requests", h.handleRequests)
	mux.HandleFunc("/api/harmonia/requests/", h.handleRequestByID)
	mux.HandleFunc("/api/harmonia/status", h.handleStatus)
}

func (h *Handler) requireSession(w http.ResponseWriter, r *http.Request) *websession.Session {
	session := websession.FromContext(r.Context())
	if session == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "authentication required",
		})
		return nil
	}
	return session
}

func (h *Handler) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	session := h.requireSession(w, r)
	if session == nil {
		return
	}

	q := r.URL.Query().Get("q")
	if len(q) < 2 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "query parameter 'q' is required and must be at least 2 characters",
		})
		return
	}

	itemType := ItemType(r.URL.Query().Get("type"))
	if itemType == "" {
		itemType = ItemTypeAlbum
	}

	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 && n <= 50 {
			limit = n
		}
	}

	resp, err := h.service.Search(r.Context(), SearchRequest{
		Query:  q,
		Type:   itemType,
		Limit:  limit,
		Cursor: r.URL.Query().Get("cursor"),
	})
	if err != nil {
		writeHarmoniaError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleRequests(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listRequests(w, r)
	case http.MethodPost:
		h.submitRequest(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) listRequests(w http.ResponseWriter, r *http.Request) {
	session := h.requireSession(w, r)
	if session == nil {
		return
	}

	requests, err := h.service.ListUserRequests(r.Context(), session.Username)
	if err != nil {
		writeHarmoniaError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"requests": requests,
	})
}

type submitRequestBody struct {
	ItemType   ItemType `json:"item_type"`
	ProviderID string   `json:"provider_id"`
	Notes      string   `json:"notes,omitempty"`
}

func (h *Handler) submitRequest(w http.ResponseWriter, r *http.Request) {
	session := h.requireSession(w, r)
	if session == nil {
		return
	}

	var body submitRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	if body.ItemType == "" || body.ProviderID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "item_type and provider_id are required",
		})
		return
	}

	localReq, err := h.service.SubmitRequest(r.Context(), SubmitRequest{
		ItemType:       body.ItemType,
		ProviderID:     body.ProviderID,
		ExternalUserID: session.Username,
		Notes:          body.Notes,
	})
	if err != nil {
		writeHarmoniaError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, localReq)
}

func (h *Handler) handleRequestByID(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if !strings.HasPrefix(path, "/api/harmonia/requests/") {
		http.NotFound(w, r)
		return
	}

	parts := strings.Split(strings.TrimPrefix(path, "/api/harmonia/requests/"), "/")
	localID := parts[0]
	if localID == "" {
		http.NotFound(w, r)
		return
	}

	if len(parts) > 1 && parts[1] == "cancel" {
		h.cancelRequest(w, r, localID)
		return
	}

	h.getRequestStatus(w, r, localID)
}

func (h *Handler) getRequestStatus(w http.ResponseWriter, r *http.Request, localID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	session := h.requireSession(w, r)
	if session == nil {
		return
	}

	localReq, err := h.service.GetRequestStatus(r.Context(), localID)
	if err != nil {
		writeHarmoniaError(w, err)
		return
	}

	if localReq.RequesterUserID != session.Username {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "not your request",
		})
		return
	}

	writeJSON(w, http.StatusOK, localReq)
}

func (h *Handler) cancelRequest(w http.ResponseWriter, r *http.Request, localID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	session := h.requireSession(w, r)
	if session == nil {
		return
	}

	local, found := h.service.GetStore().Get(localID)
	if !found || local.RequesterUserID != session.Username {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "request not found",
		})
		return
	}

	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	result, err := h.service.CancelRequest(r.Context(), localID, body.Reason)
	if err != nil {
		writeHarmoniaError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": h.service.IsEnabled(),
		"healthy": h.service.IsHealthy(),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeHarmoniaError(w http.ResponseWriter, err error) {
	switch {
	case err == ErrFeatureDisabled:
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "harmonia integration is not enabled",
			"code":  "feature_disabled",
		})
	case err == ErrProviderUnavailable:
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "harmonia is currently unavailable",
			"code":  "provider_unavailable",
		})
	case err == ErrRequestNotFound:
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "request not found",
			"code":  "not_found",
		})
	case err == ErrRequestTerminal:
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "request is already in a terminal state",
			"code":  "invalid_state_transition",
		})
	default:
		if dup, ok := err.(*LocalDuplicateError); ok {
			resp := map[string]any{
				"error": "an active request already exists for this item",
				"code":  "duplicate_request",
			}
			if dup.Existing != nil {
				resp["existing_request_id"] = dup.Existing.HarmoniaRequestID
				resp["existing_status"] = string(dup.Existing.LastKnownStatus)
			}
			writeJSON(w, http.StatusConflict, resp)
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
			"code":  "internal_error",
		})
	}
}
