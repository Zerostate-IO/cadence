// Package hls provides HLS (HTTP Live Streaming) playlist and segment generation.
//
// HLS breaks video content into small segments and serves them via a playlist
// (M3U8 file). This allows for adaptive streaming and seeking support.
//
// Key components:
//   - Playlist generation (M3U8)
//   - Segment serving (MPEG-TS)
//   - Bitrate variant playlists
package hls

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
	"github.com/legend/subsonic-go/internal/mediaservice/transcode"
)

const (
	// SegmentDuration is the duration of each HLS segment in seconds.
	// This matches Java's HLSController.SEGMENT_DURATION.
	SegmentDuration = 10
)

// MediaLookup interface for fetching media info.
type MediaLookup interface {
	GetMediaInfo(id int64) (*contracts.MediaInfo, error)
}

// PlaylistHandler generates HLS playlists (M3U8 files).
type PlaylistHandler struct {
	mediaLookup MediaLookup
	config      Config
}

// Config holds HLS configuration.
type Config struct {
	// SegmentURLTemplate is the URL template for segment URLs.
	// Placeholders: {id}, {offset}, {duration}, {bitrate}, {width}, {height}
	SegmentURLTemplate string
}

// DefaultConfig returns the default HLS configuration.
func DefaultConfig() Config {
	return Config{
		SegmentURLTemplate: "/internal/hls/segment?id={id}&offset={offset}&duration={duration}&bitrate={bitrate}",
	}
}

// NewPlaylistHandler creates a new HLS playlist handler.
func NewPlaylistHandler(lookup MediaLookup, config Config) *PlaylistHandler {
	return &PlaylistHandler{
		mediaLookup: lookup,
		config:      config,
	}
}

// ServeHTTP handles HLS playlist requests.
// Query parameters:
//   - id: media file ID (required)
//   - bitRate: comma-separated list of bitrates with optional dimensions (e.g., "1200,800@640x360")
func (h *PlaylistHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeHLSError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	authCtx := authctx.FromContext(r.Context())
	log.Printf("hls playlist request: id=%s, user=%s", r.URL.Query().Get("id"), authCtx.Username)

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeHLSError(w, http.StatusBadRequest, "missing id parameter")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeHLSError(w, http.StatusBadRequest, "invalid id parameter")
		return
	}

	mediaInfo, err := h.mediaLookup.GetMediaInfo(id)
	if err != nil || mediaInfo == nil {
		writeHLSError(w, http.StatusNotFound, "media not found")
		return
	}

	if mediaInfo.DurationSeconds <= 0 {
		writeHLSError(w, http.StatusInternalServerError, "unknown duration for media file")
		return
	}

	// Parse bitrate specifications
	bitRates := parseBitRates(r.URL.Query()["bitRate"])

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-cache")

	if len(bitRates) > 1 {
		// Generate variant playlist (multiple bitrates)
		h.generateVariantPlaylist(w, id, mediaInfo, bitRates)
	} else {
		// Generate normal playlist (single or no bitrate)
		br := BitRateSpec{}
		if len(bitRates) == 1 {
			br = bitRates[0]
		}
		h.generateNormalPlaylist(w, id, mediaInfo, br)
	}
}

// BitRateSpec represents a bitrate specification with optional dimensions.
type BitRateSpec struct {
	Kbps   int
	Width  int
	Height int
}

// parseBitRates parses bitrate specifications from query parameters.
// Format: "bitrate[@WxH]" e.g., "1200" or "1200@640x360"
func parseBitRates(specs []string) []BitRateSpec {
	var result []BitRateSpec
	for _, spec := range specs {
		br := parseBitRate(spec)
		if br.Kbps > 0 {
			result = append(result, br)
		}
	}
	return result
}

// parseBitRate parses a single bitrate specification.
func parseBitRate(spec string) BitRateSpec {
	br := BitRateSpec{}

	// Check for dimensions suffix: @WxH
	atIdx := strings.Index(spec, "@")
	if atIdx >= 0 {
		dimPart := spec[atIdx+1:]
		spec = spec[:atIdx]

		// Parse dimensions
		w, h, err := transcode.ParseSizeSpec(dimPart)
		if err == nil {
			br.Width = w
			br.Height = h
		}
	}

	// Parse bitrate
	kbps, err := strconv.Atoi(strings.TrimSpace(spec))
	if err != nil {
		return BitRateSpec{}
	}
	br.Kbps = kbps

	return br
}

// generateVariantPlaylist generates an M3U8 variant playlist with multiple bitrates.
func (h *PlaylistHandler) generateVariantPlaylist(w io.Writer, id int64, info *contracts.MediaInfo, bitRates []BitRateSpec) {
	fmt.Fprintln(w, "#EXTM3U")
	fmt.Fprintln(w, "#EXT-X-VERSION:1")

	for _, br := range bitRates {
		bandwidth := br.Kbps * 1000
		fmt.Fprintf(w, "#EXT-X-STREAM-INF:PROGRAM-ID=1,BANDWIDTH=%d\n", bandwidth)

		// Build stream URL
		url := h.buildStreamURL(id, br)
		fmt.Fprintln(w, url)
	}
}

// generateNormalPlaylist generates an M3U8 playlist with segment references.
func (h *PlaylistHandler) generateNormalPlaylist(w io.Writer, id int64, info *contracts.MediaInfo, br BitRateSpec) {
	fmt.Fprintln(w, "#EXTM3U")
	fmt.Fprintln(w, "#EXT-X-VERSION:1")
	fmt.Fprintf(w, "#EXT-X-TARGETDURATION:%d\n", SegmentDuration)

	totalDuration := info.DurationSeconds

	// Generate segments
	for offset := 0; offset < totalDuration; offset += SegmentDuration {
		remaining := totalDuration - offset
		duration := SegmentDuration
		if remaining < SegmentDuration {
			duration = remaining
		}

		fmt.Fprintf(w, "#EXTINF:%d,\n", duration)
		fmt.Fprintln(w, h.buildSegmentURL(id, offset, duration, br))
	}

	// Handle remainder
	remainder := totalDuration % SegmentDuration
	if remainder > 0 && totalDuration > SegmentDuration {
		offset := totalDuration - remainder
		fmt.Fprintf(w, "#EXTINF:%d,\n", remainder)
		fmt.Fprintln(w, h.buildSegmentURL(id, offset, remainder, br))
	}

	fmt.Fprintln(w, "#EXT-X-ENDLIST")
}

// buildSegmentURL builds a segment URL for the given parameters.
func (h *PlaylistHandler) buildSegmentURL(id int64, offset, duration int, br BitRateSpec) string {
	url := h.config.SegmentURLTemplate
	url = strings.ReplaceAll(url, "{id}", strconv.FormatInt(id, 10))
	url = strings.ReplaceAll(url, "{offset}", strconv.Itoa(offset))
	url = strings.ReplaceAll(url, "{duration}", strconv.Itoa(duration))
	url = strings.ReplaceAll(url, "{bitrate}", strconv.Itoa(br.Kbps))

	if br.Width > 0 && br.Height > 0 {
		url += fmt.Sprintf("&size=%dx%d", br.Width, br.Height)
	}

	return url
}

// buildStreamURL builds a stream URL for variant playlists.
func (h *PlaylistHandler) buildStreamURL(id int64, br BitRateSpec) string {
	return fmt.Sprintf("/internal/hls/playlist?id=%d&bitRate=%d", id, br.Kbps)
}

// SegmentHandler serves individual HLS segments.
type SegmentHandler struct {
	mediaLookup  MediaLookup
	orchestrator *transcode.Orchestrator
}

// NewSegmentHandler creates a new HLS segment handler.
func NewSegmentHandler(lookup MediaLookup, orchestrator *transcode.Orchestrator) *SegmentHandler {
	return &SegmentHandler{
		mediaLookup:  lookup,
		orchestrator: orchestrator,
	}
}

// ServeHTTP handles HLS segment requests.
// Query parameters:
//   - id: media file ID (required)
//   - offset: time offset in seconds (default: 0)
//   - duration: segment duration in seconds (default: 10)
//   - bitrate: maximum bitrate in kbps
//   - size: video dimensions WxH
func (h *SegmentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeHLSError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	authCtx := authctx.FromContext(r.Context())
	log.Printf("hls segment request: id=%s, offset=%s, user=%s",
		r.URL.Query().Get("id"), r.URL.Query().Get("offset"), authCtx.Username)

	// Parse parameters
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeHLSError(w, http.StatusBadRequest, "missing id parameter")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeHLSError(w, http.StatusBadRequest, "invalid id parameter")
		return
	}

	offset := parseIntParam(r.URL.Query().Get("offset"), 0)
	duration := parseIntParam(r.URL.Query().Get("duration"), SegmentDuration)
	bitrate := parseIntParam(r.URL.Query().Get("bitrate"), 0)

	width, height, _ := transcode.ParseSizeSpec(r.URL.Query().Get("size"))

	// Get media info
	mediaInfo, err := h.mediaLookup.GetMediaInfo(id)
	if err != nil || mediaInfo == nil {
		writeHLSError(w, http.StatusNotFound, "media not found")
		return
	}

	// Determine video dimensions
	if width == 0 || height == 0 {
		width, height = transcode.GetSuitableVideoSize(
			mediaInfo.Width, mediaInfo.Height, bitrate)
	}

	// Create video settings
	videoSettings := &transcode.VideoSettings{
		Width:      width,
		Height:     height,
		TimeOffset: offset,
		Duration:   duration,
		HLS:        true,
	}

	// Start transcoding
	ctx := r.Context()
	job, err := h.orchestrator.StartHLSTranscode(ctx, mediaInfo.Path, bitrate, videoSettings)
	if err != nil {
		log.Printf("hls segment: failed to start transcode: %v", err)
		writeHLSError(w, http.StatusInternalServerError, fmt.Sprintf("transcode failed: %v", err))
		return
	}
	defer job.Cancel()

	// Set headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "video/MP2T") // HLS segments are MPEG-TS
	w.Header().Set("Cache-Control", "public, max-age=3600")

	// Stream the transcoded output
	if _, err := io.Copy(w, job.Stdout); err != nil {
		log.Printf("hls segment: stream error: %v", err)
		// Client likely disconnected, don't write error response
	}

	// Wait for job to finish
	if err := job.Wait(); err != nil {
		log.Printf("hls segment: transcode error: %v", err)
	}
}

func parseIntParam(s string, defaultValue int) int {
	if s == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	return val
}

func writeHLSError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"code":70,"message":%q}`, message)
}

// RegisterHLSHandlers registers HLS handlers on the given mux.
func RegisterHLSHandlers(mux *http.ServeMux, lookup MediaLookup, orchestrator *transcode.Orchestrator, config Config) {
	mux.Handle("/internal/hls/playlist", authctx.RequireAuth(
		authctx.Middleware(NewPlaylistHandler(lookup, config)),
	))
	mux.Handle("/internal/hls/segment", authctx.RequireAuth(
		authctx.Middleware(NewSegmentHandler(lookup, orchestrator)),
	))
}

// GeneratePlaylist generates an HLS playlist string without HTTP handling.
// This is useful for testing or embedding playlists in responses.
func GeneratePlaylist(id int64, durationSeconds int, bitRates []BitRateSpec, config Config) string {
	var sb strings.Builder

	if len(bitRates) > 1 {
		// Variant playlist
		sb.WriteString("#EXTM3U\n")
		sb.WriteString("#EXT-X-VERSION:1\n")
		for _, br := range bitRates {
			fmt.Fprintf(&sb, "#EXT-X-STREAM-INF:PROGRAM-ID=1,BANDWIDTH=%d\n", br.Kbps*1000)
			fmt.Fprintf(&sb, "/internal/hls/playlist?id=%d&bitRate=%d\n", id, br.Kbps)
		}
	} else {
		// Normal playlist
		sb.WriteString("#EXTM3U\n")
		sb.WriteString("#EXT-X-VERSION:1\n")
		fmt.Fprintf(&sb, "#EXT-X-TARGETDURATION:%d\n", SegmentDuration)

		br := BitRateSpec{}
		if len(bitRates) == 1 {
			br = bitRates[0]
		}

		for offset := 0; offset < durationSeconds; offset += SegmentDuration {
			remaining := durationSeconds - offset
			segDur := SegmentDuration
			if remaining < SegmentDuration {
				segDur = remaining
			}

			fmt.Fprintf(&sb, "#EXTINF:%d,\n", segDur)
			url := config.SegmentURLTemplate
			url = strings.ReplaceAll(url, "{id}", strconv.FormatInt(id, 10))
			url = strings.ReplaceAll(url, "{offset}", strconv.Itoa(offset))
			url = strings.ReplaceAll(url, "{duration}", strconv.Itoa(segDur))
			url = strings.ReplaceAll(url, "{bitrate}", strconv.Itoa(br.Kbps))
			sb.WriteString(url)
			sb.WriteString("\n")
		}

		sb.WriteString("#EXT-X-ENDLIST\n")
	}

	return sb.String()
}

// EstimatedSegmentCount returns the estimated number of segments for a duration.
func EstimatedSegmentCount(totalDuration int) int {
	count := totalDuration / SegmentDuration
	if totalDuration%SegmentDuration > 0 {
		count++
	}
	return count
}

// SegmentInfo contains information about an HLS segment.
type SegmentInfo struct {
	Offset   int
	Duration int
	URL      string
}

// GenerateSegmentList generates a list of segment information.
func GenerateSegmentList(totalDuration int, baseURL string) []SegmentInfo {
	var segments []SegmentInfo

	for offset := 0; offset < totalDuration; offset += SegmentDuration {
		remaining := totalDuration - offset
		duration := SegmentDuration
		if remaining < SegmentDuration {
			duration = remaining
		}

		segments = append(segments, SegmentInfo{
			Offset:   offset,
			Duration: duration,
			URL:      fmt.Sprintf("%s&offset=%d&duration=%d", baseURL, offset, duration),
		})
	}

	return segments
}

// Context timeout for HLS operations
const hlsTimeout = 30 * time.Minute

// ContextWithTimeout returns a context with HLS-appropriate timeout.
func ContextWithTimeout(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, hlsTimeout)
}
