package video

import (
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
	"github.com/legend/subsonic-go/internal/mediaservice/transcode"
)

type MediaLookup interface {
	GetMediaInfo(id int64) (*contracts.MediaInfo, error)
}

type StreamHandler struct {
	mediaLookup  MediaLookup
	orchestrator *transcode.Orchestrator
}

func NewStreamHandler(lookup MediaLookup, orchestrator *transcode.Orchestrator) *StreamHandler {
	return &StreamHandler{
		mediaLookup:  lookup,
		orchestrator: orchestrator,
	}
}

func (h *StreamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeVideoError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	authCtx := authctx.FromContext(r.Context())
	log.Printf("video stream request: id=%s, user=%s", r.URL.Query().Get("id"), authCtx.Username)

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeVideoError(w, http.StatusBadRequest, "missing id parameter")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeVideoError(w, http.StatusBadRequest, "invalid id parameter")
		return
	}

	mediaInfo, err := h.mediaLookup.GetMediaInfo(id)
	if err != nil || mediaInfo == nil {
		writeVideoError(w, http.StatusNotFound, "media not found")
		return
	}

	if !mediaInfo.IsVideo {
		writeVideoError(w, http.StatusBadRequest, "not a video file")
		return
	}

	maxBitRate := parseIntParam(r.URL.Query().Get("maxBitRate"), 0)
	timeOffset := parseIntParam(r.URL.Query().Get("timeOffset"), 0)
	duration := parseIntParam(r.URL.Query().Get("duration"), 0)

	width, height, _ := transcode.ParseSizeSpec(r.URL.Query().Get("size"))
	if width == 0 || height == 0 {
		width, height = transcode.GetSuitableVideoSize(
			mediaInfo.Width, mediaInfo.Height, maxBitRate)
	}

	if maxBitRate == 0 {
		maxBitRate = 1000
	}

	videoSettings := &transcode.VideoSettings{
		Width:      width,
		Height:     height,
		TimeOffset: timeOffset,
		Duration:   duration,
		HLS:        false,
	}

	ctx := r.Context()
	job, err := h.orchestrator.StartHLSTranscode(ctx, mediaInfo.Path, maxBitRate, videoSettings)
	if err != nil {
		log.Printf("video stream: failed to start transcode: %v", err)

		if isTranscoderNotFoundError(err) {
			writeVideoError(w, http.StatusInternalServerError,
				"video transcoder not available")
			return
		}
		writeVideoError(w, http.StatusInternalServerError,
			"failed to start video transcode")
		return
	}
	defer job.Cancel()

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Accept-Ranges", "none")

	if mediaInfo.DurationSeconds > 0 {
		estimatedSize := transcode.EstimateTranscodedSize(
			mediaInfo.FileSize, mediaInfo.DurationSeconds, maxBitRate, true)
		w.Header().Set("Content-Length", strconv.FormatInt(estimatedSize, 10))
	}

	if r.Method == http.MethodHead {
		return
	}

	if _, err := io.Copy(w, job.Stdout); err != nil {
		log.Printf("video stream: stream error: %v", err)
	}

	if err := job.Wait(); err != nil {
		log.Printf("video stream: transcode error: %v", err)
	}
}

type TranscodeHandler struct {
	mediaLookup  MediaLookup
	orchestrator *transcode.Orchestrator
	profiles     map[string]*transcode.TranscodingProfile
}

func NewTranscodeHandler(lookup MediaLookup, orchestrator *transcode.Orchestrator) *TranscodeHandler {
	h := &TranscodeHandler{
		mediaLookup:  lookup,
		orchestrator: orchestrator,
		profiles:     make(map[string]*transcode.TranscodingProfile),
	}

	h.profiles["mp3"] = &transcode.TranscodingProfile{
		Name:          "mp3",
		SourceFormats: []string{"flac", "m4a", "ogg", "wma", "aiff", "aac", "wav", "opus", "webm"},
		TargetFormat:  "mp3",
		Step1Command:  "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
	}
	h.profiles["raw"] = nil

	return h
}

func (h *TranscodeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeVideoError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	authCtx := authctx.FromContext(r.Context())
	log.Printf("transcode request: id=%s, format=%s, user=%s",
		r.URL.Query().Get("id"), r.URL.Query().Get("format"), authCtx.Username)

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeVideoError(w, http.StatusBadRequest, "missing id parameter")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeVideoError(w, http.StatusBadRequest, "invalid id parameter")
		return
	}

	format := r.URL.Query().Get("format")
	maxBitRate := parseIntParam(r.URL.Query().Get("maxBitRate"), 0)

	mediaInfo, err := h.mediaLookup.GetMediaInfo(id)
	if err != nil || mediaInfo == nil {
		writeVideoError(w, http.StatusNotFound, "media not found")
		return
	}

	if format == "raw" || format == "" || format == mediaInfo.Format {
		h.serveOriginal(w, r, mediaInfo)
		return
	}

	profile, ok := h.profiles[format]
	if !ok || profile == nil {
		writeVideoError(w, http.StatusBadRequest, "unsupported transcode format")
		return
	}

	if !isFormatSupported(profile.SourceFormats, mediaInfo.Format) {
		writeVideoError(w, http.StatusBadRequest,
			"transcode not supported for source format")
		return
	}

	if maxBitRate == 0 {
		maxBitRate = 192
	}

	ctx := r.Context()
	job, err := h.orchestrator.StartTranscode(ctx, profile, mediaInfo.Path, maxBitRate, nil)
	if err != nil {
		log.Printf("transcode: failed to start: %v", err)

		if isTranscoderNotFoundError(err) {
			writeVideoError(w, http.StatusInternalServerError,
				"transcoder not available")
			return
		}
		writeVideoError(w, http.StatusInternalServerError,
			"failed to start transcode")
		return
	}
	defer job.Cancel()

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", getMimeType(format))

	if mediaInfo.DurationSeconds > 0 {
		estimatedSize := transcode.EstimateTranscodedSize(
			mediaInfo.FileSize, mediaInfo.DurationSeconds, maxBitRate, true)
		w.Header().Set("Content-Length", strconv.FormatInt(estimatedSize, 10))
	}

	if _, err := io.Copy(w, job.Stdout); err != nil {
		log.Printf("transcode: stream error: %v", err)
	}

	if err := job.Wait(); err != nil {
		log.Printf("transcode: error: %v", err)
	}
}

func (h *TranscodeHandler) serveOriginal(w http.ResponseWriter, r *http.Request, mediaInfo *contracts.MediaInfo) {
	http.ServeFile(w, r, mediaInfo.Path)
}

func RegisterVideoHandlers(mux *http.ServeMux, lookup MediaLookup, orchestrator *transcode.Orchestrator) {
	mux.Handle("/internal/video/stream", authctx.RequireAuth(
		authctx.Middleware(NewStreamHandler(lookup, orchestrator)),
	))
	mux.Handle("/internal/transcode", authctx.RequireAuth(
		authctx.Middleware(NewTranscodeHandler(lookup, orchestrator)),
	))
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

func isTranscoderNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	_, ok := err.(*transcode.TranscoderNotFoundError)
	return ok
}

func isFormatSupported(formats []string, format string) bool {
	format = strings.ToLower(format)
	for _, f := range formats {
		if strings.ToLower(f) == format {
			return true
		}
	}
	return false
}

func getMimeType(format string) string {
	switch strings.ToLower(format) {
	case "mp3":
		return "audio/mpeg"
	case "flac":
		return "audio/flac"
	case "ogg", "oga":
		return "audio/ogg"
	case "m4a", "m4b":
		return "audio/mp4"
	case "aac":
		return "audio/aac"
	case "wav":
		return "audio/wav"
	case "opus":
		return "audio/opus"
	case "ts":
		return "video/MP2T"
	case "mp4", "m4v":
		return "video/mp4"
	case "mkv":
		return "video/x-matroska"
	case "webm":
		return "video/webm"
	default:
		return "application/octet-stream"
	}
}

func writeVideoError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(`{"code":70,"message":"` + message + `"}`))
}
