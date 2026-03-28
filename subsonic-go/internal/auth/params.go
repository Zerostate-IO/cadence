// Package auth provides authentication and authorization for the Subsonic API.
//
// This package implements the legacy-compatible Subsonic API authentication flows:
//   - Password auth: plain text or hex-encoded with "enc:" prefix
//   - Token auth: t = md5(password + salt)
//
// The validation order matches the Java reference (RESTRequestParameterProcessingFilter):
//  1. Missing required parameters (u, p/t+s, v, c)
//  2. API version mismatch
//  3. Authentication failure
//  4. License check (always passes in open-source rebuild)
//
// API auth is separate from web session auth (see internal/websession).
package auth

import (
	"crypto/md5"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
)

// APIVersion is the canonical Subsonic REST API version.
const APIVersion = "1.13.0"

// RequiredParams contains the required authentication parameters for Subsonic API.
type RequiredParams struct {
	Username string // u - username
	Password string // p - password (may be hex-encoded with enc: prefix)
	Salt     string // s - salt for token auth
	Token    string // t - token = md5(password + salt)
	Version  string // v - client API version
	Client   string // c - client identifier
	format   string // f - response format (xml/json/jsonp)
	callback string // callback for jsonp
}

// ExtractParams extracts authentication parameters from an HTTP request.
// Returns the parameters and any extraction error.
func ExtractParams(r *http.Request) RequiredParams {
	q := r.URL.Query()
	return RequiredParams{
		Username: strings.TrimSpace(q.Get("u")),
		Password: strings.TrimSpace(q.Get("p")),
		Salt:     strings.TrimSpace(q.Get("s")),
		Token:    strings.TrimSpace(q.Get("t")),
		Version:  strings.TrimSpace(q.Get("v")),
		Client:   strings.TrimSpace(q.Get("c")),
		format:   strings.TrimSpace(q.Get("f")),
		callback: strings.TrimSpace(q.Get("callback")),
	}
}

// HasCredentials returns true if the params contain either password or token+salt.
func (p RequiredParams) HasCredentials() bool {
	return p.Password != "" || (p.Salt != "" && p.Token != "")
}

// HasUsername returns true if username is present.
func (p RequiredParams) HasUsername() bool {
	return p.Username != ""
}

// HasRequiredParams checks if all required parameters are present for API auth.
// Required: v, c, and (u + credentials)
func (p RequiredParams) HasRequiredParams() bool {
	return p.Version != "" && p.Client != "" && p.HasUsername() && p.HasCredentials()
}

// DecryptPassword decodes a password that may be hex-encoded with "enc:" prefix.
// This matches Java's StringUtil.utf8HexDecode behavior.
func DecryptPassword(password string) string {
	if password == "" {
		return ""
	}
	if !strings.HasPrefix(password, "enc:") {
		return password
	}
	// Remove "enc:" prefix and decode hex
	encoded := password[4:]
	decoded, err := hex.DecodeString(encoded)
	if err != nil {
		// If decode fails, return as-is (matches Java behavior)
		return password
	}
	return string(decoded)
}

// ComputeToken computes the expected token for token-based auth.
// Token = md5(password + salt) where password is the raw (decrypted) password.
func ComputeToken(password, salt string) string {
	hash := md5.Sum([]byte(password + salt))
	return hex.EncodeToString(hash[:])
}

// ValidateToken validates token-based authentication.
// Returns true if the provided token matches the expected token for the given password and salt.
func ValidateToken(password, salt, token string) bool {
	if salt == "" || token == "" {
		return false
	}
	expected := ComputeToken(password, salt)
	return subtleConstantTimeCompare(expected, token)
}

// VersionInfo represents parsed API version information.
type VersionInfo struct {
	Major int
	Minor int
	Patch int
}

// ParseVersion parses a version string like "1.13.0" into components.
func ParseVersion(v string) (VersionInfo, error) {
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return VersionInfo{}, ErrInvalidVersion
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return VersionInfo{}, ErrInvalidVersion
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return VersionInfo{}, ErrInvalidVersion
	}

	patch := 0
	if len(parts) > 2 {
		patch, _ = strconv.Atoi(parts[2])
	}

	return VersionInfo{Major: major, Minor: minor, Patch: patch}, nil
}

// ServerVersion returns the server's API version.
func ServerVersion() VersionInfo {
	v, _ := ParseVersion(APIVersion)
	return v
}

// CheckVersion validates the client version against the server version.
// Returns nil if compatible, or an appropriate error if not.
//
// Rules (from Java RESTRequestParameterProcessingFilter.checkAPIVersion):
//   - If server.major > client.major: CLIENT_TOO_OLD
//   - If server.major < client.major: SERVER_TOO_OLD
//   - If server.minor < client.minor: SERVER_TOO_OLD
//   - Otherwise: compatible
func CheckVersion(clientVersion string) error {
	server := ServerVersion()
	client, err := ParseVersion(clientVersion)
	if err != nil {
		return ErrInvalidVersion
	}

	if server.Major > client.Major {
		return ErrClientTooOld
	}
	if server.Major < client.Major {
		return ErrServerTooOld
	}
	if server.Minor < client.Minor {
		return ErrServerTooOld
	}
	return nil
}

// ResponseFormat returns the requested response format.
// Defaults to "xml" if not specified.
func (p RequiredParams) ResponseFormat() string {
	if p.format == "" {
		return "xml"
	}
	return p.format
}

// JSONCallback returns the JSONP callback name if format is jsonp.
func (p RequiredParams) JSONCallback() string {
	return p.callback
}

// subtleConstantTimeCompare performs a constant-time comparison to prevent timing attacks.
func subtleConstantTimeCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	return result == 0
}
