// Package http provides HTTP utilities for the media-service.
//
// This file contains range request parsing and handling logic, matching
// the behavior from Java's StreamController.java.
//
// The Range header format is: bytes=<start>-<end>
// Examples:
//   - bytes=0-1023: first 1024 bytes
//   - bytes=1024-: from byte 1024 to end
//   - bytes=-1024: last 1024 bytes
package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// ByteRange represents an HTTP byte range.
type ByteRange struct {
	Start int64
	End   int64 // -1 means "to end of file"
}

// ParseRange parses an HTTP Range header value.
// Returns nil if the header is not present or invalid.
func ParseRange(header string, fileSize int64) *ByteRange {
	if header == "" {
		return nil
	}

	// Must start with "bytes="
	if !strings.HasPrefix(header, "bytes=") {
		return nil
	}

	spec := strings.TrimPrefix(header, "bytes=")
	spec = strings.TrimSpace(spec)

	// Handle multiple ranges - we only support single range
	if strings.Contains(spec, ",") {
		// For multiple ranges, just take the first one (common browser behavior)
		spec = strings.Split(spec, ",")[0]
		spec = strings.TrimSpace(spec)
	}

	parts := strings.Split(spec, "-")
	if len(parts) != 2 {
		return nil
	}

	startStr := strings.TrimSpace(parts[0])
	endStr := strings.TrimSpace(parts[1])

	var start, end int64
	var err error

	if startStr == "" {
		// Suffix range: -<length> means last <length> bytes
		if endStr == "" {
			return nil
		}
		suffixLength, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil || suffixLength <= 0 {
			return nil
		}
		start = fileSize - suffixLength
		if start < 0 {
			start = 0
		}
		end = fileSize - 1
	} else {
		start, err = strconv.ParseInt(startStr, 10, 64)
		if err != nil || start < 0 || start >= fileSize {
			return nil
		}

		if endStr == "" {
			// Open-ended range: <start>-
			end = fileSize - 1
		} else {
			end, err = strconv.ParseInt(endStr, 10, 64)
			if err != nil || end < start {
				return nil
			}
			if end >= fileSize {
				end = fileSize - 1
			}
		}
	}

	return &ByteRange{Start: start, End: end}
}

// Size returns the number of bytes in the range.
func (r *ByteRange) Size() int64 {
	if r.End < 0 {
		return -1 // Unknown size
	}
	return r.End - r.Start + 1
}

// IsOpen returns true if the range extends to the end of the file.
func (r *ByteRange) IsOpen() bool {
	return r.End < 0
}

// ContentRange returns the Content-Range header value for this range.
func (r *ByteRange) ContentRange(fileSize int64) string {
	if r.End < 0 {
		return fmt.Sprintf("bytes %d-/%d", r.Start, fileSize)
	}
	return fmt.Sprintf("bytes %d-%d/%d", r.Start, r.End, fileSize)
}

// WriteRangeHeaders writes the appropriate headers for a partial content response.
func WriteRangeHeaders(w ResponseWriter, r *ByteRange, fileSize int64) {
	w.Header().Set("Accept-Ranges", "bytes")
	if r != nil {
		w.Header().Set("Content-Range", r.ContentRange(fileSize))
		if !r.IsOpen() {
			w.Header().Set("Content-Length", strconv.FormatInt(r.Size(), 10))
		}
	}
}

// ValidateRange checks if the range is valid for the given file size.
// Returns an error response code if invalid.
func ValidateRange(r *ByteRange, fileSize int64) int {
	if r == nil {
		return 200 // http.StatusOK
	}
	if r.Start >= fileSize {
		return 416 // http.StatusRequestedRangeNotSatisfiable
	}
	return 206 // http.StatusPartialContent
}

// SetContentLength sets the Content-Length header based on range and file size.
func SetContentLength(w ResponseWriter, r *ByteRange, fileSize int64) {
	if r != nil && !r.IsOpen() {
		w.Header().Set("Content-Length", strconv.FormatInt(r.Size(), 10))
	} else {
		w.Header().Set("Content-Length", strconv.FormatInt(fileSize, 10))
	}
}

// OffsetSecondsToRange converts a time offset (in seconds) to a byte range.
// This matches Java's parseAndConvertOffsetSeconds behavior.
func OffsetSecondsToRange(offsetSeconds float64, duration float64, fileSize int64) *ByteRange {
	if offsetSeconds <= 0 || duration <= 0 || fileSize <= 0 {
		return nil
	}

	// Calculate byte offset from time offset
	byteOffset := int64(float64(fileSize) * (offsetSeconds / duration))
	if byteOffset >= fileSize {
		return nil
	}

	return &ByteRange{Start: byteOffset, End: -1} // Open-ended range
}

// ParseOffsetSeconds parses the offsetSeconds query parameter.
func ParseOffsetSeconds(offsetStr string) float64 {
	if offsetStr == "" {
		return 0
	}
	var offset float64
	fmt.Sscanf(offsetStr, "%f", &offset)
	return offset
}

// ResponseWriter is an interface for http.ResponseWriter used by range helpers.
type ResponseWriter interface {
	Header() http.Header
	WriteHeader(statusCode int)
}
