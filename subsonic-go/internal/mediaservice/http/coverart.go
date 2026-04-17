package http

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
)

type CoverArtLookup interface {
	GetMediaInfo(id int64) (*contracts.MediaInfo, error)
	GetCoverArtInfo(entityType string, entityID int64) (*contracts.CoverArtInfo, error)
}

type CoverArtHandler struct {
	lookup CoverArtLookup
}

func NewCoverArtHandler(lookup CoverArtLookup) *CoverArtHandler {
	return &CoverArtHandler{lookup: lookup}
}

func (h *CoverArtHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSONError(w, http.StatusMethodNotAllowed, contracts.ErrCodeInternalError, "method not allowed")
		return
	}

	authCtx := authctx.FromContext(r.Context())
	idStr := r.URL.Query().Get("id")
	entityType := r.URL.Query().Get("type")
	sizeStr := r.URL.Query().Get("size")

	log.Printf("coverArt request: id=%s, type=%s, size=%s, user=%s",
		idStr, entityType, sizeStr, authCtx.Username)

	if idStr == "" {
		writeJSONError(w, http.StatusBadRequest, contracts.ErrCodeNotFound, "missing id parameter")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, contracts.ErrCodeNotFound, "invalid id parameter")
		return
	}

	if entityType == "" {
		entityType = "mediafile"
	}

	size := 0
	if sizeStr != "" {
		size, _ = strconv.Atoi(sizeStr)
	}

	var coverArtPath string
	var mediaInfo *contracts.MediaInfo

	if entityType == "mediafile" {
		mediaInfo, err = h.lookup.GetMediaInfo(id)
		if err != nil || mediaInfo == nil {
			writeJSONError(w, http.StatusNotFound, contracts.ErrCodeCoverArtMissing, "media not found")
			return
		}
		coverArtPath = mediaInfo.CoverArtPath
		if coverArtPath == "" && mediaInfo.Path != "" {
			coverArtPath = findEmbeddedCoverArt(mediaInfo.Path)
		}
	} else {
		info, err := h.lookup.GetCoverArtInfo(entityType, id)
		if err != nil || info == nil {
			writeJSONError(w, http.StatusNotFound, contracts.ErrCodeCoverArtMissing, "entity not found")
			return
		}
		coverArtPath = info.CoverArtPath
	}

	if coverArtPath == "" {
		servePlaceholderCoverArt(w, r, size)
		return
	}

	if _, err := os.Stat(coverArtPath); os.IsNotExist(err) {
		servePlaceholderCoverArt(w, r, size)
		return
	}

	file, err := os.Open(coverArtPath)
	if err != nil {
		servePlaceholderCoverArt(w, r, size)
		return
	}
	defer file.Close()

	if size > 0 {
		serveResizedCoverArt(w, r, file, size)
		return
	}

	fileInfo, _ := file.Stat()
	w.Header().Set("Content-Type", detectImageMimeType(coverArtPath))
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
	w.Header().Set("Cache-Control", "public, max-age=31536000")

	if r.Method == http.MethodHead {
		return
	}

	io.Copy(w, file)
}

func findEmbeddedCoverArt(mediaPath string) string {
	ext := strings.ToLower(mediaPath)
	if strings.HasSuffix(ext, ".mp3") || strings.HasSuffix(ext, ".m4a") || strings.HasSuffix(ext, ".flac") {
		coverDir := mediaPath[:strings.LastIndex(mediaPath, string(os.PathSeparator))]
		candidates := []string{
			"cover.jpg", "cover.jpeg", "cover.png",
			"folder.jpg", "folder.jpeg", "folder.png",
			"album.jpg", "album.jpeg", "album.png",
			"front.jpg", "front.jpeg", "front.png",
		}
		for _, c := range candidates {
			path := coverDir + string(os.PathSeparator) + c
			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}
	return ""
}

func serveResizedCoverArt(w http.ResponseWriter, r *http.Request, file *os.File, size int) {
	file.Seek(0, 0)

	img, _, err := image.Decode(file)
	if err != nil {
		file.Seek(0, 0)
		fileInfo, _ := file.Stat()
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
		io.Copy(w, file)
		return
	}

	bounds := img.Bounds()
	origWidth := bounds.Dx()
	origHeight := bounds.Dy()

	var newWidth, newHeight int
	if origWidth > origHeight {
		newWidth = size
		newHeight = origHeight * size / origWidth
	} else {
		newHeight = size
		newWidth = origWidth * size / origHeight
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=31536000")

	if r.Method == http.MethodHead {
		return
	}

	var buf bytes.Buffer
	jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	resized := resizeImage(img, newWidth, newHeight)
	buf.Reset()
	jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 85})

	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Write(buf.Bytes())
}

func resizeImage(img image.Image, width, height int) image.Image {
	bounds := img.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()

	if srcW == width && srcH == height {
		return img
	}

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	xRatio := float64(srcW) / float64(width)
	yRatio := float64(srcH) / float64(height)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			srcX := int(float64(x) * xRatio)
			srcY := int(float64(y) * yRatio)
			dst.Set(x, y, img.At(srcX+bounds.Min.X, srcY+bounds.Min.Y))
		}
	}
	return dst
}

func servePlaceholderCoverArt(w http.ResponseWriter, r *http.Request, size int) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=3600")

	if r.Method == http.MethodHead {
		return
	}

	dim := 200
	if size > 0 && size < 1000 {
		dim = size
	}

	placeholder := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 200 200">
		<rect width="200" height="200" fill="#666"/>
		<text x="100" y="110" text-anchor="middle" font-size="60" fill="#999">♪</text>
	</svg>`, dim, dim)

	w.Write([]byte(placeholder))
}

func detectImageMimeType(path string) string {
	ext := strings.ToLower(path)
	if strings.HasSuffix(ext, ".png") {
		return "image/png"
	}
	if strings.HasSuffix(ext, ".gif") {
		return "image/gif"
	}
	if strings.HasSuffix(ext, ".webp") {
		return "image/webp"
	}
	return "image/jpeg"
}

func RegisterCoverArtHandler(mux *http.ServeMux, lookup CoverArtLookup) {
	mux.Handle("/internal/coverArt", authctx.RequireAuth(
		authctx.Middleware(NewCoverArtHandler(lookup)),
	))
}
