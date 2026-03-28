// Package media provides the HTTP client for communicating with media-service.
//
// This client is used by core-app to delegate streaming, download, and cover art
// operations to media-service. The client handles:
//   - Setting internal auth context headers
//   - Forwarding range requests
//   - Streaming response bodies back to callers
//   - Error handling and translation
package media

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/legend/subsonic-go/internal/contracts"
)

// Client provides typed access to media-service endpoints.
type Client struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
}

// NewClient creates a new media-service client.
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

// doRequest performs an HTTP request with auth context headers.
func (c *Client) doRequest(ctx context.Context, method, path string, query url.Values, headers map[string]string) (*http.Response, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("parse URL: %w", err)
	}
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	// Set auth context headers from context
	if username := ctx.Value(contracts.HeaderUsername); username != nil {
		req.Header.Set(contracts.HeaderUsername, username.(string))
	}
	if clientID := ctx.Value(contracts.HeaderClientID); clientID != nil {
		req.Header.Set(contracts.HeaderClientID, clientID.(string))
	}
	if requestID := ctx.Value(contracts.HeaderRequestID); requestID != nil {
		req.Header.Set(contracts.HeaderRequestID, requestID.(string))
	}

	// Set additional headers
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	// Forward range header if present
	if rangeHeader := ctx.Value("Range"); rangeHeader != nil {
		req.Header.Set("Range", rangeHeader.(string))
	}

	return c.httpClient.Do(req)
}

// Stream initiates a media stream request.
// It forwards the request to media-service and returns the response for streaming.
// The caller is responsible for closing the response body.
func (c *Client) Stream(ctx context.Context, mediaFileID int64, opts StreamOptions) (*http.Response, error) {
	query := url.Values{}
	query.Set("id", strconv.FormatInt(mediaFileID, 10))
	if opts.Format != "" {
		query.Set("format", opts.Format)
	}
	if opts.MaxBitRate > 0 {
		query.Set("maxBitRate", strconv.Itoa(opts.MaxBitRate))
	}
	if opts.OffsetSeconds > 0 {
		query.Set("offsetSeconds", fmt.Sprintf("%.3f", opts.OffsetSeconds))
	}
	if opts.EstimateContentLength {
		query.Set("estimateContentLength", "true")
	}

	headers := map[string]string{
		"Accept": "*/*",
	}

	resp, err := c.doRequest(ctx, http.MethodGet, "/internal/stream", query, headers)
	if err != nil {
		return nil, fmt.Errorf("stream request: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, parseErrorResponse(resp)
	}

	return resp, nil
}

// Download initiates a file download request.
func (c *Client) Download(ctx context.Context, mediaFileID int64) (*http.Response, error) {
	query := url.Values{}
	query.Set("id", strconv.FormatInt(mediaFileID, 10))

	headers := map[string]string{
		"Accept": "*/*",
	}

	resp, err := c.doRequest(ctx, http.MethodGet, "/internal/download", query, headers)
	if err != nil {
		return nil, fmt.Errorf("download request: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, parseErrorResponse(resp)
	}

	return resp, nil
}

// GetCoverArt retrieves cover art for a media file, album, artist, or playlist.
func (c *Client) GetCoverArt(ctx context.Context, entityID int64, entityType string, size int) (*http.Response, error) {
	query := url.Values{}
	query.Set("id", strconv.FormatInt(entityID, 10))
	query.Set("type", entityType)
	if size > 0 {
		query.Set("size", strconv.Itoa(size))
	}

	headers := map[string]string{
		"Accept": "image/*",
	}

	resp, err := c.doRequest(ctx, http.MethodGet, "/internal/coverArt", query, headers)
	if err != nil {
		return nil, fmt.Errorf("cover art request: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, parseErrorResponse(resp)
	}

	return resp, nil
}

// StreamRange initiates a range request for media streaming.
// This is used for byte-range seeking in media players.
func (c *Client) StreamRange(ctx context.Context, mediaFileID int64, start, end int64) (*http.Response, error) {
	// Add range to context for forwarding
	rangeCtx := context.WithValue(ctx, "Range", fmt.Sprintf("bytes=%d-%d", start, end))
	return c.Stream(rangeCtx, mediaFileID, StreamOptions{})
}

// Health checks the media-service health endpoint.
func (c *Client) Health(ctx context.Context) error {
	resp, err := c.doRequest(ctx, http.MethodGet, "/health", nil, nil)
	if err != nil {
		return fmt.Errorf("health check: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: status %d", resp.StatusCode)
	}
	return nil
}

// StreamOptions contains optional parameters for streaming.
type StreamOptions struct {
	Format                string
	MaxBitRate            int
	OffsetSeconds         float64
	EstimateContentLength bool
}

// parseErrorResponse extracts error information from a media-service response.
func parseErrorResponse(resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("media-service error (status %d): failed to read response", resp.StatusCode)
	}

	var errResp contracts.ErrorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("media-service error (status %d): %s", resp.StatusCode, string(body))
	}

	return &MediaServiceError{
		Code:    errResp.Code,
		Message: errResp.Message,
		Status:  resp.StatusCode,
	}
}

// MediaServiceError represents an error from media-service.
type MediaServiceError struct {
	Code    int
	Message string
	Status  int
}

// Error implements the error interface.
func (e *MediaServiceError) Error() string {
	return fmt.Sprintf("media-service error: %s (code %d, status %d)", e.Message, e.Code, e.Status)
}

// IsNotFound returns true if the error indicates a not found condition.
func (e *MediaServiceError) IsNotFound() bool {
	return e.Code == contracts.ErrCodeNotFound || e.Code == contracts.ErrCodeMediaNotFound
}
