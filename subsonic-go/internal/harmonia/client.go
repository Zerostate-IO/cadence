package harmonia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/legend/subsonic-go/internal/config"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	retryCount int
}

func NewClient(cfg config.HarmoniaConfig) *Client {
	dialer := &net.Dialer{
		Timeout:   cfg.ConnectTimeout,
		KeepAlive: 30 * time.Second,
	}
	if dialer.Timeout == 0 {
		dialer.Timeout = 5 * time.Second
	}

	transport := &http.Transport{
		DialContext:         dialer.DialContext,
		MaxIdleConns:        10,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
		MaxIdleConnsPerHost: 5,
	}

	httpClient := &http.Client{
		Transport: transport,
	}
	if cfg.HTTPTimeout > 0 {
		httpClient.Timeout = cfg.HTTPTimeout
	}

	return &Client{
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		token:      cfg.IntegrationToken,
		httpClient: httpClient,
		retryCount: cfg.RetryCount,
	}
}

func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var resp HealthResponse
	if err := c.doGet(ctx, "/integration/v1/health", &resp); err != nil {
		return nil, fmt.Errorf("health check: %w", err)
	}
	return &resp, nil
}

func (c *Client) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	params := url.Values{}
	params.Set("q", req.Query)
	if req.Type != "" {
		params.Set("type", string(req.Type))
	}
	if req.Limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", req.Limit))
	}
	if req.Cursor != "" {
		params.Set("cursor", req.Cursor)
	}
	path := "/integration/v1/search?" + params.Encode()

	var resp SearchResponse
	if err := c.doGet(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	return &resp, nil
}

func (c *Client) GetItem(ctx context.Context, providerID string) (*ItemDetailResponse, error) {
	path := fmt.Sprintf("/integration/v1/items/%s", providerID)
	var resp ItemDetailResponse
	if err := c.doGet(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}
	return &resp, nil
}

func (c *Client) SubmitRequest(ctx context.Context, req SubmitRequest) (*RequestResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal submit request: %w", err)
	}

	path := "/integration/v1/requests"
	var resp RequestResponse
	headers := map[string]string{}
	if req.IdempotencyKey != "" {
		headers["Idempotency-Key"] = req.IdempotencyKey
	}

	if err := c.doWithRetry(ctx, http.MethodPost, path, body, headers, &resp); err != nil {
		return nil, fmt.Errorf("submit request: %w", err)
	}
	return &resp, nil
}

func (c *Client) GetRequest(ctx context.Context, requestID string) (*RequestResponse, error) {
	path := fmt.Sprintf("/integration/v1/requests/%s", requestID)
	var resp RequestResponse
	if err := c.doGet(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get request %s: %w", requestID, err)
	}
	return &resp, nil
}

func (c *Client) ListRequests(ctx context.Context, externalUserID, status string, limit int, cursor string) (*ListRequestsResponse, error) {
	params := url.Values{}
	if externalUserID != "" {
		params.Set("external_user_id", externalUserID)
	}
	if status != "" {
		params.Set("status", status)
	}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	path := "/integration/v1/requests"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var resp ListRequestsResponse
	if err := c.doGet(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list requests: %w", err)
	}
	return &resp, nil
}

func (c *Client) CancelRequest(ctx context.Context, requestID string, reason string) (*RequestResponse, error) {
	path := fmt.Sprintf("/integration/v1/requests/%s/cancel", requestID)
	var body []byte
	if reason != "" {
		b, _ := json.Marshal(map[string]string{"reason": reason})
		body = b
	}

	var resp RequestResponse
	if err := c.doWithRetry(ctx, http.MethodPost, path, body, nil, &resp); err != nil {
		return nil, fmt.Errorf("cancel request %s: %w", requestID, err)
	}
	return &resp, nil
}

func (c *Client) doGet(ctx context.Context, path string, result any) error {
	return c.doWithRetry(ctx, http.MethodGet, path, nil, nil, result)
}

func (c *Client) doWithRetry(ctx context.Context, method, path string, body []byte, headers map[string]string, result any) error {
	var lastErr error

	maxAttempts := c.retryCount + 1
	if method == http.MethodGet {
		maxAttempts = c.retryCount + 1
	} else if method == http.MethodPost {
		_, hasIdempotency := headers["Idempotency-Key"]
		if !hasIdempotency {
			maxAttempts = 1
		}
	}

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		var bodyReader io.Reader
		if body != nil {
			bodyReader = bytes.NewReader(body)
		}

		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = &ProviderUnavailableError{Err: err}
			log.Printf("harmonia: request failed (attempt %d/%d): %v", attempt+1, maxAttempts, err)
			continue
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read response: %w", err)
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if result != nil {
				if err := json.Unmarshal(respBody, result); err != nil {
					return fmt.Errorf("unmarshal response: %w", err)
				}
			}
			return nil
		}

		harmoniaErr := parseErrorResponse(respBody, resp.StatusCode)
		if !isRetryable(resp.StatusCode) {
			return harmoniaErr
		}

		lastErr = harmoniaErr
		log.Printf("harmonia: retryable error %d (attempt %d/%d): %s",
			resp.StatusCode, attempt+1, maxAttempts, string(respBody))
	}

	return lastErr
}

func parseErrorResponse(body []byte, statusCode int) error {
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("harmonia returned status %d: %s", statusCode, string(body))
	}

	code := errResp.Error.Code
	msg := errResp.Error.Message

	switch {
	case statusCode == http.StatusUnauthorized:
		return &UnauthorizedError{Code: code, Message: msg}
	case statusCode == http.StatusNotFound:
		return &NotFoundError{Code: code, Message: msg}
	case statusCode == http.StatusConflict:
		if code == "duplicate_request" {
			existingID := ""
			if errResp.Error.Details != nil {
				if id, ok := errResp.Error.Details["existing_request_id"].(string); ok {
					existingID = id
				}
			}
			return &DuplicateRequestError{Code: code, Message: msg, ExistingRequestID: existingID}
		}
		return &ConflictError{Code: code, Message: msg}
	case statusCode == http.StatusUnprocessableEntity:
		return &ValidationError{Code: code, Message: msg, Fields: errResp.Error.Details}
	case statusCode == http.StatusTooManyRequests:
		return &RateLimitedError{Code: code, Message: msg}
	case statusCode == http.StatusServiceUnavailable:
		return &ProviderUnavailableError{Code: code, Message: msg}
	default:
		return fmt.Errorf("harmonia error (%d): [%s] %s", statusCode, code, msg)
	}
}

func isRetryable(statusCode int) bool {
	return statusCode == http.StatusInternalServerError ||
		statusCode == http.StatusServiceUnavailable ||
		statusCode == http.StatusTooManyRequests
}

type ProviderUnavailableError struct {
	Code    string
	Message string
	Err     error
}

func (e *ProviderUnavailableError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("harmonia unavailable: %v", e.Err)
	}
	return fmt.Sprintf("harmonia unavailable: [%s] %s", e.Code, e.Message)
}

func (e *ProviderUnavailableError) Unwrap() error { return e.Err }

type UnauthorizedError struct {
	Code    string
	Message string
}

func (e *UnauthorizedError) Error() string {
	return fmt.Sprintf("harmonia unauthorized: [%s] %s", e.Code, e.Message)
}

type NotFoundError struct {
	Code    string
	Message string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("harmonia not found: [%s] %s", e.Code, e.Message)
}

type DuplicateRequestError struct {
	Code              string
	Message           string
	ExistingRequestID string
}

func (e *DuplicateRequestError) Error() string {
	return fmt.Sprintf("harmonia duplicate request: [%s] %s (existing: %s)", e.Code, e.Message, e.ExistingRequestID)
}

type ConflictError struct {
	Code    string
	Message string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("harmonia conflict: [%s] %s", e.Code, e.Message)
}

type ValidationError struct {
	Code    string
	Message string
	Fields  map[string]any
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("harmonia validation error: [%s] %s", e.Code, e.Message)
}

type RateLimitedError struct {
	Code    string
	Message string
}

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("harmonia rate limited: [%s] %s", e.Code, e.Message)
}
