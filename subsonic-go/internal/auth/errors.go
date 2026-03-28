package auth

import "errors"

// Authentication and authorization errors matching Subsonic API error codes.
// These correspond to RESTController.ErrorCode in the Java reference.
var (
	// ErrMissingParameter indicates a required parameter is missing.
	// Error code 10.
	ErrMissingParameter = errors.New("required parameter is missing")

	// ErrClientTooOld indicates the client API version is too old.
	// Error code 20.
	ErrClientTooOld = errors.New("incompatible Subsonic REST protocol version. Client must upgrade")

	// ErrServerTooOld indicates the server API version is too old.
	// Error code 30.
	ErrServerTooOld = errors.New("incompatible Subsonic REST protocol version. Server must upgrade")

	// ErrNotAuthenticated indicates authentication failure.
	// Error code 40.
	ErrNotAuthenticated = errors.New("wrong username or password")

	// ErrNotAuthorized indicates the user lacks permission.
	// Error code 50.
	ErrNotAuthorized = errors.New("user is not authorized for the given operation")

	// ErrNotLicensed indicates the trial period has expired.
	// Error code 60. Always returns nil in open-source rebuild.
	ErrNotLicensed = errors.New("the trial period has expired")

	// ErrNotFound indicates requested data was not found.
	// Error code 70.
	ErrNotFound = errors.New("requested data was not found")

	// ErrInvalidVersion indicates the version string is malformed.
	ErrInvalidVersion = errors.New("invalid version format")
)

// ErrorCode represents a Subsonic API error code.
type ErrorCode int

const (
	CodeGeneric          ErrorCode = 0
	CodeMissingParameter ErrorCode = 10
	CodeClientTooOld     ErrorCode = 20
	CodeServerTooOld     ErrorCode = 30
	CodeNotAuthenticated ErrorCode = 40
	CodeNotAuthorized    ErrorCode = 50
	CodeNotLicensed      ErrorCode = 60
	CodeNotFound         ErrorCode = 70
)

// ErrorToCode maps an error to its Subsonic error code.
func ErrorToCode(err error) ErrorCode {
	if err == nil {
		return CodeGeneric
	}
	switch {
	case errors.Is(err, ErrMissingParameter):
		return CodeMissingParameter
	case errors.Is(err, ErrClientTooOld):
		return CodeClientTooOld
	case errors.Is(err, ErrServerTooOld):
		return CodeServerTooOld
	case errors.Is(err, ErrNotAuthenticated):
		return CodeNotAuthenticated
	case errors.Is(err, ErrNotAuthorized):
		return CodeNotAuthorized
	case errors.Is(err, ErrNotLicensed):
		return CodeNotLicensed
	case errors.Is(err, ErrNotFound):
		return CodeNotFound
	default:
		return CodeGeneric
	}
}

// ErrorMessage returns the human-readable message for an error code.
func (c ErrorCode) ErrorMessage() string {
	switch c {
	case CodeMissingParameter:
		return "Required parameter is missing."
	case CodeClientTooOld:
		return "Incompatible Subsonic REST protocol version. Client must upgrade."
	case CodeServerTooOld:
		return "Incompatible Subsonic REST protocol version. Server must upgrade."
	case CodeNotAuthenticated:
		return "Wrong username or password."
	case CodeNotAuthorized:
		return "User is not authorized for the given operation."
	case CodeNotLicensed:
		return "The trial period for the Subsonic server is over."
	case CodeNotFound:
		return "Requested data was not found."
	default:
		return "A generic error."
	}
}
