package harmonia

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

type LocalRequest struct {
	LocalID           string
	HarmoniaRequestID string
	RequesterUserID   string
	ProviderID        string
	ItemType          ItemType
	EntitySummary     string
	LastKnownStatus   RequestStatus
	LastSyncTime      time.Time
	ErrorMessage      string
	CreatedAt         time.Time
}

type RequestStore struct {
	mu           sync.RWMutex
	requests     map[string]*LocalRequest
	byRequestKey map[string]*LocalRequest
}

func NewRequestStore() *RequestStore {
	return &RequestStore{
		requests:     make(map[string]*LocalRequest),
		byRequestKey: make(map[string]*LocalRequest),
	}
}

func (s *RequestStore) requestKey(requesterID, providerID string, itemType ItemType) string {
	return fmt.Sprintf("%s|%s|%s", requesterID, providerID, itemType)
}

func (s *RequestStore) HasActiveRequest(requesterID, providerID string, itemType ItemType) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := s.requestKey(requesterID, providerID, itemType)
	req, exists := s.byRequestKey[key]
	if !exists {
		return false
	}
	return !req.LastKnownStatus.IsTerminal()
}

func (s *RequestStore) GetActiveRequest(requesterID, providerID string, itemType ItemType) (*LocalRequest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := s.requestKey(requesterID, providerID, itemType)
	req, exists := s.byRequestKey[key]
	if !exists {
		return nil, false
	}
	if req.LastKnownStatus.IsTerminal() {
		return nil, false
	}
	return req, true
}

func (s *RequestStore) Store(req *LocalRequest) error {
	if req.LocalID == "" {
		id, err := generateLocalID()
		if err != nil {
			return fmt.Errorf("generate local id: %w", err)
		}
		req.LocalID = id
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.requests[req.LocalID] = req
	key := s.requestKey(req.RequesterUserID, req.ProviderID, req.ItemType)
	s.byRequestKey[key] = req

	return nil
}

func (s *RequestStore) UpdateStatus(localID string, status RequestStatus, syncErr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	req, exists := s.requests[localID]
	if !exists {
		return fmt.Errorf("request not found: %s", localID)
	}

	req.LastKnownStatus = status
	req.LastSyncTime = time.Now()
	req.ErrorMessage = syncErr

	return nil
}

func (s *RequestStore) UpdateFromHarmonia(localID string, resp *RequestResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	req, exists := s.requests[localID]
	if !exists {
		return fmt.Errorf("request not found: %s", localID)
	}

	req.HarmoniaRequestID = resp.RequestID
	req.LastKnownStatus = resp.Status
	req.LastSyncTime = time.Now()
	req.ErrorMessage = ""

	if resp.Title != "" {
		summary := resp.Title
		if resp.Artist != "" {
			summary = resp.Artist + " - " + resp.Title
		}
		req.EntitySummary = summary
	}

	return nil
}

func (s *RequestStore) SetError(localID string, errMsg string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	req, exists := s.requests[localID]
	if !exists {
		return fmt.Errorf("request not found: %s", localID)
	}

	req.LastSyncTime = time.Now()
	req.ErrorMessage = errMsg

	return nil
}

func (s *RequestStore) Get(localID string) (*LocalRequest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	req, exists := s.requests[localID]
	if !exists {
		return nil, false
	}
	return req, true
}

func (s *RequestStore) GetByHarmoniaID(harmoniaID string) (*LocalRequest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, req := range s.requests {
		if req.HarmoniaRequestID == harmoniaID {
			return req, true
		}
	}
	return nil, false
}

func (s *RequestStore) ListByUser(requesterID string) []*LocalRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*LocalRequest
	for _, req := range s.requests {
		if req.RequesterUserID == requesterID {
			result = append(result, req)
		}
	}
	return result
}

func (s *RequestStore) ListActive() []*LocalRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*LocalRequest
	for _, req := range s.requests {
		if !req.LastKnownStatus.IsTerminal() {
			result = append(result, req)
		}
	}
	return result
}

func (s *RequestStore) RemoveTerminal() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	for id, req := range s.requests {
		if req.LastKnownStatus.IsTerminal() {
			key := s.requestKey(req.RequesterUserID, req.ProviderID, req.ItemType)
			delete(s.byRequestKey, key)
			delete(s.requests, id)
			count++
		}
	}
	return count
}

func generateLocalID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "loc_" + hex.EncodeToString(bytes), nil
}
