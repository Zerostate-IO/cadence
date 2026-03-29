package auth

import (
	"context"
	"net/http"
	"strings"
)

// contextKey is the type for context values in this package.
type contextKey string

const (
	// UsernameKey is the context key for the authenticated username.
	UsernameKey contextKey = "subsonic_username"
	// UserRoleKey is the context key for user role flags.
	UserRoleKey contextKey = "subsonic_user_roles"
	// ClientKey is the context key for the client identifier.
	ClientKey contextKey = "subsonic_client"
)

// UserLookup defines the interface for user lookup operations.
// Implementations should handle both password verification and role retrieval.
type UserLookup interface {
	// GetUserPassword retrieves the stored password hash for a user.
	// Returns empty string if user not found.
	GetUserPassword(username string) (string, error)

	// ValidatePassword checks if the provided password matches the stored hash.
	ValidatePassword(username, password string) (bool, error)
}

// MiddlewareConfig holds configuration for the auth middleware.
type MiddlewareConfig struct {
	// UserLookup provides user authentication services.
	UserLookup UserLookup
	// SkipAuth endpoints that don't require authentication (e.g., /rest/ping).
	SkipAuth map[string]bool
}

// Middleware creates an HTTP middleware that validates Subsonic API authentication.
//
// The middleware follows the validation order from Java's RESTRequestParameterProcessingFilter:
//  1. Check for pre-authenticated session (e.g., web session)
//  2. Check for missing required parameters (u, p or s+t, v, c)
//  3. Check API version compatibility
//  4. Authenticate user
//  5. Check license (always passes in open-source rebuild)
//
// If authentication fails, an XML error response is written and the request is terminated.
// If authentication succeeds, the username is stored in the request context.
func Middleware(cfg MiddlewareConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if already authenticated via web session (pre-authenticated context)
			if username := GetUsername(r.Context()); username != "" {
				// Already authenticated via web session, skip Subsonic auth
				next.ServeHTTP(w, r)
				return
			}

			// Extract parameters from request
			params := ExtractParams(r)

			// Check if this endpoint requires authentication
			endpoint := extractEndpoint(r)
			if cfg.SkipAuth != nil && cfg.SkipAuth[endpoint] {
				next.ServeHTTP(w, r)
				return
			}

			// Step 1: Check required parameters
			if !params.HasRequiredParams() {
				WriteError(w, r, ErrMissingParameter)
				return
			}

			// Step 2: Check API version
			if err := CheckVersion(params.Version); err != nil {
				WriteError(w, r, err)
				return
			}

			// Step 3: Authenticate
			username, err := authenticate(r.Context(), cfg.UserLookup, params)
			if err != nil {
				WriteError(w, r, err)
				return
			}

			// Step 4: License check - always passes in open-source rebuild

			// Store username in context for downstream handlers
			ctx := context.WithValue(r.Context(), UsernameKey, username)
			ctx = context.WithValue(ctx, ClientKey, params.Client)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}

// authenticate performs authentication based on the provided parameters.
// Supports both password auth (p) and token auth (t + s).
func authenticate(ctx context.Context, lookup UserLookup, params RequiredParams) (string, error) {
	username := params.Username

	// Token-based auth: t = md5(password + s)
	if params.Token != "" && params.Salt != "" {
		storedPassword, err := lookup.GetUserPassword(username)
		if err != nil {
			return "", ErrNotAuthenticated
		}
		if storedPassword == "" {
			return "", ErrNotAuthenticated
		}

		// Validate token
		if !ValidateToken(storedPassword, params.Salt, params.Token) {
			return "", ErrNotAuthenticated
		}

		return username, nil
	}

	// Password-based auth
	if params.Password != "" {
		password := DecryptPassword(params.Password)
		valid, err := lookup.ValidatePassword(username, password)
		if err != nil || !valid {
			return "", ErrNotAuthenticated
		}
		return username, nil
	}

	return "", ErrMissingParameter
}

// extractEndpoint extracts the endpoint name from the request path.
// E.g., /rest/ping.view -> ping, /rest/getMusicFolders.view -> getMusicFolders
// The .view suffix is stripped as per Subsonic API convention.
func extractEndpoint(r *http.Request) string {
	path := r.URL.Path
	// Remove /rest/ prefix
	if len(path) > 6 && path[:6] == "/rest/" {
		path = path[6:]
	} else if path == "/rest/" {
		return ""
	}
	// Strip .view suffix (Subsonic API convention)
	if strings.HasSuffix(path, ".view") {
		path = path[:len(path)-5]
	}
	return path
}

// GetUsername retrieves the authenticated username from the request context.
// Returns empty string if not authenticated.
func GetUsername(ctx context.Context) string {
	if v := ctx.Value(UsernameKey); v != nil {
		return v.(string)
	}
	return ""
}

// GetClient retrieves the client identifier from the request context.
// Returns empty string if not set.
func GetClient(ctx context.Context) string {
	if v := ctx.Value(ClientKey); v != nil {
		return v.(string)
	}
	return ""
}
