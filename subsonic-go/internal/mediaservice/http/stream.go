package http

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
)

type MediaLookup interface {
	GetMediaInfo(id int64) (*contracts.MediaInfo, error)
}

type StreamHandler struct {
	mediaLookup MediaLookup
}

func NewStreamHandler(lookup MediaLookup) *StreamHandler {
	return &StreamHandler{mediaLookup: lookup}
}

func (h *StreamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSONError(w, http.StatusMethodNotAllowed, contracts.ErrCodeInternalError, "method not allowed")
		return
	}

	authCtx := authctx.FromContext(r.Context())
	log.Printf("stream request: id=%s, user=%s, client=%s",
		r.URL.Query().Get("id"), authCtx.Username, authCtx.ClientID)

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeJSONError(w, http.StatusBadRequest, contracts.ErrCodeNotFound, "missing id parameter")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, contracts.ErrCodeNotFound, "invalid id parameter")
		return
	}

	mediaInfo, err := h.mediaLookup.GetMediaInfo(id)
	if err != nil {
		log.Printf("stream: failed to lookup media %d: %v", id, err)
		writeJSONError(w, http.StatusNotFound, contracts.ErrCodeMediaNotFound, "media not found")
		return
	}
	if mediaInfo == nil {
		writeJSONError(w, http.StatusNotFound, contracts.ErrCodeMediaNotFound, "media not found")
		return
	}

	filePath := mediaInfo.Path
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		writeJSONError(w, http.StatusNotFound, contracts.ErrCodeMediaNotFound, "media file not found")
		return
	}

	file, err := os.Open(filePath)
	if err != nil {
		log.Printf("stream: failed to open file %s: %v", filePath, err)
		writeJSONError(w, http.StatusInternalServerError, contracts.ErrCodeInternalError, "failed to open media file")
		return
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		log.Printf("stream: failed to stat file %s: %v", filePath, err)
		writeJSONError(w, http.StatusInternalServerError, contracts.ErrCodeInternalError, "failed to get file info")
		return
	}
	fileSize := fileInfo.Size()

	var rng *ByteRange
	rangeHeader := r.Header.Get("Range")
	if rangeHeader != "" {
		rng = ParseRange(rangeHeader, fileSize)
	} else {
		offsetStr := r.URL.Query().Get("offsetSeconds")
		if offsetStr != "" {
			offset := ParseOffsetSeconds(offsetStr)
			if mediaInfo.DurationSeconds > 0 {
				rng = OffsetSecondsToRange(offset, float64(mediaInfo.DurationSeconds), fileSize)
			}
		}
	}

	status := ValidateRange(rng, fileSize)
	if status == http.StatusRequestedRangeNotSatisfiable {
		writeJSONError(w, status, contracts.ErrCodeInternalError, "range not satisfiable")
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", getMimeType(mediaInfo.Format))
	w.Header().Set("Accept-Ranges", "bytes")

	if mediaInfo.DurationSeconds > 0 {
		w.Header().Set("X-Content-Duration", fmt.Sprintf("%.1f", float64(mediaInfo.DurationSeconds)))
	}

	w.Header().Set("ETag", strconv.FormatInt(id, 10))

	if r.Method == http.MethodHead {
		if rng != nil {
			w.WriteHeader(http.StatusPartialContent)
			WriteRangeHeaders(w, rng, fileSize)
		} else {
			w.Header().Set("Content-Length", strconv.FormatInt(fileSize, 10))
		}
		return
	}

	if rng != nil {
		w.WriteHeader(http.StatusPartialContent)
		WriteRangeHeaders(w, rng, fileSize)
		streamByteRange(w, file, rng, fileSize)
	} else {
		w.Header().Set("Content-Length", strconv.FormatInt(fileSize, 10))
		io.Copy(w, file)
	}
}

type DownloadHandler struct {
	mediaLookup MediaLookup
}

func NewDownloadHandler(lookup MediaLookup) *DownloadHandler {
	return &DownloadHandler{mediaLookup: lookup}
}

func (h *DownloadHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, contracts.ErrCodeInternalError, "method not allowed")
		return
	}

	authCtx := authctx.FromContext(r.Context())
	log.Printf("download request: id=%s, user=%s", r.URL.Query().Get("id"), authCtx.Username)

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeJSONError(w, http.StatusBadRequest, contracts.ErrCodeNotFound, "missing id parameter")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, contracts.ErrCodeNotFound, "invalid id parameter")
		return
	}

	mediaInfo, err := h.mediaLookup.GetMediaInfo(id)
	if err != nil || mediaInfo == nil {
		writeJSONError(w, http.StatusNotFound, contracts.ErrCodeMediaNotFound, "media not found")
		return
	}

	file, err := os.Open(mediaInfo.Path)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, contracts.ErrCodeMediaNotFound, "media file not found")
		return
	}
	defer file.Close()

	fileInfo, _ := file.Stat()

	w.Header().Set("Content-Type", getMimeType(mediaInfo.Format))
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, sanitizeFilename(mediaInfo.Title, mediaInfo.Format)))

	io.Copy(w, file)
}

func streamByteRange(w http.ResponseWriter, file *os.File, rng *ByteRange, fileSize int64) {
	start := rng.Start
	end := rng.End
	if end < 0 {
		end = fileSize - 1
	}

	_, err := file.Seek(start, io.SeekStart)
	if err != nil {
		log.Printf("stream: failed to seek: %v", err)
		return
	}

	limited := io.LimitReader(file, end-start+1)
	io.Copy(w, limited)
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
	case "aiff", "aif":
		return "audio/aiff"
	case "wma":
		return "audio/x-ms-wma"
	case "opus":
		return "audio/opus"
	case "webm":
		return "audio/webm"
	case "mp4", "m4v":
		return "video/mp4"
	case "mkv":
		return "video/x-matroska"
	case "avi":
		return "video/x-msvideo"
	case "mov":
		return "video/quicktime"
	case "wmv":
		return "video/x-ms-wmv"
	default:
		return "application/octet-stream"
	}
}

func sanitizeFilename(title, format string) string {
	if title == "" {
		return "download." + format
	}
	safe := strings.Map(func(r rune) rune {
		if r < 32 || r == '\\' || r == '/' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
			return '_'
		}
		return r
	}, title)
	return safe + "." + format
}

func writeJSONError(w http.ResponseWriter, status int, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(contracts.ErrorResponse{
		Code:    code,
		Message: message,
	})
}

func RegisterStreamHandlers(mux *http.ServeMux, lookup MediaLookup) {
	mux.Handle("/internal/stream", authctx.RequireAuth(
		authctx.Middleware(NewStreamHandler(lookup)),
	))
	mux.Handle("/internal/download", authctx.RequireAuth(
		authctx.Middleware(NewDownloadHandler(lookup)),
	))
}
