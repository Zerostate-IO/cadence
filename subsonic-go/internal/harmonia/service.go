package harmonia

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/legend/subsonic-go/internal/config"
)

type Service struct {
	client *Client
	store  *RequestStore
	cfg    config.HarmoniaConfig

	healthy    bool
	healthMu   sync.RWMutex
	stopHealth chan struct{}
}

func NewService(cfg config.HarmoniaConfig) *Service {
	return &Service{
		client:     NewClient(cfg),
		store:      NewRequestStore(),
		cfg:        cfg,
		healthy:    false,
		stopHealth: make(chan struct{}),
	}
}

func (s *Service) IsEnabled() bool {
	return s.cfg.Enabled && s.cfg.IsConfigured()
}

func (s *Service) IsHealthy() bool {
	s.healthMu.RLock()
	defer s.healthMu.RUnlock()
	return s.healthy
}

func (s *Service) StartHealthCheck(ctx context.Context) {
	if !s.IsEnabled() {
		return
	}

	go func() {
		ticker := time.NewTicker(s.cfg.HealthCheckInterval)
		defer ticker.Stop()

		s.checkHealth(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.stopHealth:
				return
			case <-ticker.C:
				s.checkHealth(ctx)
			}
		}
	}()
}

func (s *Service) Stop() {
	close(s.stopHealth)
}

func (s *Service) checkHealth(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := s.client.Health(ctx)
	s.healthMu.Lock()
	if err != nil {
		log.Printf("harmonia: health check failed: %v", err)
		s.healthy = false
	} else {
		s.healthy = resp.Status == "ok"
		if !s.healthy {
			log.Printf("harmonia: health check returned degraded status: %s", resp.Status)
		}
	}
	s.healthMu.Unlock()
}

func (s *Service) SubmitRequest(ctx context.Context, req SubmitRequest) (*LocalRequest, error) {
	if !s.IsEnabled() {
		return nil, ErrFeatureDisabled
	}

	if s.store.HasActiveRequest(req.ExternalUserID, req.ProviderID, req.ItemType) {
		existing, _ := s.store.GetActiveRequest(req.ExternalUserID, req.ProviderID, req.ItemType)
		return nil, &LocalDuplicateError{Existing: existing}
	}

	if !s.IsHealthy() {
		return nil, ErrProviderUnavailable
	}

	harmoniaResp, err := s.client.SubmitRequest(ctx, req)
	if err != nil {
		if _, ok := err.(*DuplicateRequestError); ok {
			if existing, found := s.store.GetActiveRequest(req.ExternalUserID, req.ProviderID, req.ItemType); found {
				return nil, &LocalDuplicateError{Existing: existing}
			}
		}
		return nil, fmt.Errorf("submit to harmonia: %w", err)
	}

	summary := harmoniaResp.Title
	if harmoniaResp.Artist != "" {
		summary = harmoniaResp.Artist + " - " + harmoniaResp.Title
	}

	localReq := &LocalRequest{
		HarmoniaRequestID: harmoniaResp.RequestID,
		RequesterUserID:   req.ExternalUserID,
		ProviderID:        req.ProviderID,
		ItemType:          req.ItemType,
		EntitySummary:     summary,
		LastKnownStatus:   harmoniaResp.Status,
		LastSyncTime:      time.Now(),
		CreatedAt:         time.Now(),
	}

	if err := s.store.Store(localReq); err != nil {
		return nil, fmt.Errorf("store local request: %w", err)
	}

	return localReq, nil
}

func (s *Service) GetRequestStatus(ctx context.Context, localID string) (*LocalRequest, error) {
	if !s.IsEnabled() {
		return nil, ErrFeatureDisabled
	}

	local, found := s.store.Get(localID)
	if !found {
		return nil, ErrRequestNotFound
	}

	if !s.IsHealthy() {
		return local, nil
	}

	harmoniaResp, err := s.client.GetRequest(ctx, local.HarmoniaRequestID)
	if err != nil {
		_ = s.store.SetError(localID, err.Error())
		local.ErrorMessage = err.Error()
		local.LastSyncTime = time.Now()
		return local, nil
	}

	_ = s.store.UpdateFromHarmonia(localID, harmoniaResp)
	updated, _ := s.store.Get(localID)
	return updated, nil
}

func (s *Service) ListUserRequests(ctx context.Context, userID string) ([]*LocalRequest, error) {
	if !s.IsEnabled() {
		return nil, ErrFeatureDisabled
	}

	localReqs := s.store.ListByUser(userID)

	if s.IsHealthy() {
		s.syncFromHarmonia(ctx, userID)
		localReqs = s.store.ListByUser(userID)
	}

	return localReqs, nil
}

func (s *Service) CancelRequest(ctx context.Context, localID string, reason string) (*LocalRequest, error) {
	if !s.IsEnabled() {
		return nil, ErrFeatureDisabled
	}

	local, found := s.store.Get(localID)
	if !found {
		return nil, ErrRequestNotFound
	}

	if local.LastKnownStatus.IsTerminal() {
		return nil, ErrRequestTerminal
	}

	if !s.IsHealthy() {
		return nil, ErrProviderUnavailable
	}

	_, err := s.client.CancelRequest(ctx, local.HarmoniaRequestID, reason)
	if err != nil {
		_ = s.store.SetError(localID, err.Error())
		return nil, fmt.Errorf("cancel via harmonia: %w", err)
	}

	_ = s.store.UpdateStatus(localID, StatusCancelled, "")
	updated, _ := s.store.Get(localID)
	return updated, nil
}

func (s *Service) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	if !s.IsEnabled() {
		return nil, ErrFeatureDisabled
	}
	if !s.IsHealthy() {
		return nil, ErrProviderUnavailable
	}
	return s.client.Search(ctx, req)
}

func (s *Service) syncFromHarmonia(ctx context.Context, userID string) {
	resp, err := s.client.ListRequests(ctx, userID, "", 50, "")
	if err != nil {
		log.Printf("harmonia: sync failed for user %s: %v", userID, err)
		return
	}

	for i := range resp.Items {
		item := &resp.Items[i]
		existing, found := s.store.GetByHarmoniaID(item.RequestID)
		if found {
			_ = s.store.UpdateFromHarmonia(existing.LocalID, item)
			continue
		}

		summary := item.Title
		if item.Artist != "" {
			summary = item.Artist + " - " + item.Title
		}
		localReq := &LocalRequest{
			HarmoniaRequestID: item.RequestID,
			RequesterUserID:   item.ExternalUserID,
			ProviderID:        item.ProviderID,
			ItemType:          item.ItemType,
			EntitySummary:     summary,
			LastKnownStatus:   item.Status,
			LastSyncTime:      time.Now(),
			CreatedAt:         item.CreatedAt,
		}
		if err := s.store.Store(localReq); err != nil {
			log.Printf("harmonia: failed to cache request %s: %v", item.RequestID, err)
		}
	}
}

func (s *Service) GetStore() *RequestStore {
	return s.store
}

type LocalDuplicateError struct {
	Existing *LocalRequest
}

func (e *LocalDuplicateError) Error() string {
	if e.Existing != nil {
		return fmt.Sprintf("duplicate active request: %s (status: %s)", e.Existing.HarmoniaRequestID, e.Existing.LastKnownStatus)
	}
	return "duplicate active request"
}

var (
	ErrFeatureDisabled     = fmt.Errorf("harmonia integration is not enabled")
	ErrProviderUnavailable = fmt.Errorf("harmonia is currently unavailable")
	ErrRequestNotFound     = fmt.Errorf("request not found locally")
	ErrRequestTerminal     = fmt.Errorf("request is already in a terminal state")
)
