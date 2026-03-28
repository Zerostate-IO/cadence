// Package ids provides legacy-visible ID translation for Subsonic API compatibility.
//
// The legacy Subsonic system supports multiple ID formats:
//   - Numeric IDs: Simple integer IDs (e.g., "123")
//   - Hex-encoded path IDs: Old clients may send hex-encoded path strings
//     like "666f6f2f626172" which decode to "foo/bar"
//
// The mapId() method in Java's RESTController handles this translation:
//   - If ID is already numeric or starts with cover art prefixes, return as-is
//   - Try to decode hex string as UTF-8 path
//   - Look up media file by path to return internal numeric ID
//
// This package provides the translation layer that:
//   - Accepts both formats from API clients
//   - Resolves hex-encoded paths to internal IDs
//   - Translates internal IDs to external format for responses
package ids

import (
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
)

// Prefixes for special cover art IDs.
const (
	AlbumCoverArtPrefix    = "al-"
	ArtistCoverArtPrefix   = "ar-"
	PlaylistCoverArtPrefix = "pl-"
)

// Translator handles ID translation between legacy and internal formats.
type Translator struct {
	// PathLookup resolves file paths to internal IDs.
	// This is typically implemented by querying the database or through a cache.
	PathLookup func(path string) (int64, error)
}

// NewTranslator creates a new ID translator.
func NewTranslator(lookup func(path string) (int64, error)) *Translator {
	return &Translator{PathLookup: lookup}
}

// Translate converts a legacy ID to an internal ID.
// If the ID is numeric or a special cover art ID, it is returned as-is.
// If the ID is hex-encoded, it tries to decode and look up via PathLookup.
func (t *Translator) Translate(id string) (string, error) {
	if id == "" {
		return "", nil
	}

	// Check for special cover art prefixes - return as-is
	if strings.HasPrefix(id, AlbumCoverArtPrefix) ||
		strings.HasPrefix(id, ArtistCoverArtPrefix) ||
		strings.HasPrefix(id, PlaylistCoverArtPrefix) {
		return id, nil
	}

	// Check if already numeric - return as-is
	if IsNumeric(id) {
		return id, nil
	}

	// Try to decode hex-encoded path
	path, err := DecodeHexPath(id)
	if err != nil {
		// Not valid hex, return as-is (may be a new-style ID we don't recognize)
		return id, nil
	}

	// Look up internal ID by path
	internalID, err := t.PathLookup(path)
	if err != nil {
		// Path not found, return original ID
		return id, nil
	}
	return strconv.FormatInt(internalID, 10), nil
}

// ToExternal converts an internal ID to external format.
// Currently, just returns the string representation of the internal ID.
// This can be extended in the future to support hex-encoded output if needed.
func (t *Translator) ToExternal(id int64) string {
	return strconv.FormatInt(id, 10)
}

// IsNumeric checks if a string represents a valid non-negative integer.
func IsNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// DecodeHexPath decodes a hex-encoded path string.
// Legacy clients may send paths like "666f6f2f626172" which
// should be decoded to "foo/bar".
func DecodeHexPath(hexID string) (string, error) {
	if hexID == "" {
		return "", nil
	}

	// Validate hex string
	decoded, err := hex.DecodeString(hexID)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

// EncodeHexPath encodes a path string as hex for legacy client support.
func EncodeHexPath(path string) string {
	return hex.EncodeToString([]byte(path))
}

// IDType represents the type of Subsonic entity ID.
type IDType string

const (
	IDTypeMediaFile IDType = "mediafile"
	IDTypeArtist    IDType = "artist"
	IDTypeAlbum     IDType = "album"
	IDTypePlaylist  IDType = "playlist"
)

// ExternalID represents an ID visible to API clients.
type ExternalID struct {
	Type IDType `json:"type"`
	ID   string `json:"id"`
}

// MarshalJSON implements json.Marshaler for ExternalID.
func (e ExternalID) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type IDType `json:"type"`
		ID   string `json:"id"`
	}{
		Type: e.Type,
		ID:   e.ID,
	})
}

// UnmarshalJSON implements json.Unmarshaler for ExternalID.
func (e *ExternalID) UnmarshalJSON(data []byte) error {
	var v struct {
		Type IDType `json:"type"`
		ID   string `json:"id"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	e.Type = v.Type
	e.ID = v.ID
	return nil
}
