package websession

import (
	"encoding/json"
	"net/http"
)

// UserInfo represents user information stored in the session context.
type UserInfo struct {
	ID       int64    `json:"id"`
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Roles    []string `json:"roles"`
}

// UserLookup defines the interface for user authentication and lookup.
type UserLookup interface {
	Authenticate(username, password string) (int64, error)
	GetUser(userID int64) (*UserInfo, error)
}

// SessionHandler handles web session authentication endpoints.
type SessionHandler struct {
	manager *Manager
	lookup  UserLookup
}

// NewSessionHandler creates a new session handler.
func NewSessionHandler(manager *Manager, lookup UserLookup) *SessionHandler {
	return &SessionHandler{
		manager: manager,
		lookup:  lookup,
	}
}

// RegisterRoutes registers session routes on the provided mux.
func (h *SessionHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/login", h.handleLogin)
	mux.HandleFunc("/api/logout", h.handleLogout)
	mux.HandleFunc("/api/me", h.handleMe)
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Success bool      `json:"success"`
	User    *UserInfo `json:"user,omitempty"`
	Error   string    `json:"error,omitempty"`
}

func (h *SessionHandler) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	userID, err := h.lookup.Authenticate(req.Username, req.Password)
	if err != nil {
		http.Error(w, "authentication error", http.StatusInternalServerError)
		return
	}

	if userID == 0 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(loginResponse{Success: false, Error: "invalid credentials"})
		return
	}

	user, err := h.lookup.GetUser(userID)
	if err != nil {
		http.Error(w, "failed to get user", http.StatusInternalServerError)
		return
	}

	session, err := h.manager.Create(userID, req.Username)
	if err != nil {
		http.Error(w, "failed to create session", http.StatusInternalServerError)
		return
	}

	h.manager.SetCookie(w, session)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loginResponse{Success: true, User: user})
}

func (h *SessionHandler) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	session, _ := h.manager.Get(r)
	if session != nil {
		_ = h.manager.Destroy(session)
	}

	h.manager.ClearCookie(w)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

type meResponse struct {
	LoggedIn bool      `json:"loggedIn"`
	User     *UserInfo `json:"user,omitempty"`
}

func (h *SessionHandler) handleMe(w http.ResponseWriter, r *http.Request) {
	session, _ := h.manager.Get(r)

	if session == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(meResponse{LoggedIn: false})
		return
	}

	user, err := h.lookup.GetUser(session.UserID)
	if err != nil {
		http.Error(w, "failed to get user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(meResponse{LoggedIn: true, User: user})
}
