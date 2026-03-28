// Package authctx provides internal authentication context for media-service.
//
// media-service does NOT validate credentials directly. Instead, it trusts
// internal calls from core-app that include auth context headers.
// This pattern avoids duplicating auth logic and keeps media-service
// stateless for streaming workloads.
//
// Flow:
//  1. core-app validates auth (legacy params or web session)
//  2. core-app calls media-service with auth context in internal headers
//  3. media-service trusts internal calls from core-app
package authctx

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/legend/subsonic-go/internal/contracts"
)

// contextKey is the type for context values in this package.
type contextKey string

const (
	// UsernameKey is the context key for the authenticated username.
	UsernameKey contextKey = "auth_username"
	// ClientIDKey is the context key for the client identifier.
	ClientIDKey contextKey = "auth_client_id"
	// RequestIDKey is the context key for request tracing.
	RequestIDKey contextKey = "auth_request_id"
)

// Context contains the authentication context extracted from internal headers.
type Context struct {
	Username  string
	ClientID  string
	RequestID string
}

// Middleware creates an HTTP middleware that extracts auth context from
// internal headers set by core-app. This middleware should only be used
// on internal endpoints that are not exposed to external clients.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := extractAuthContext(r)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

// extractAuthContext extracts auth context from request headers.
func extractAuthContext(r *http.Request) context.Context {
	ctx := r.Context()

	if username := r.Header.Get(contracts.HeaderUsername); username != "" {
		ctx = context.WithValue(ctx, UsernameKey, username)
	}
	if clientID := r.Header.Get(contracts.HeaderClientID); clientID != "" {
		ctx = context.WithValue(ctx, ClientIDKey, clientID)
	}
	if requestID := r.Header.Get(contracts.HeaderRequestID); requestID != "" {
		ctx = context.WithValue(ctx, RequestIDKey, requestID)
	}

	return ctx
}

// GetUsername retrieves the authenticated username from the request context.
func GetUsername(ctx context.Context) string {
	if v := ctx.Value(UsernameKey); v != nil {
		return v.(string)
	}
	return ""
}

// GetClientID retrieves the client identifier from the request context.
func GetClientID(ctx context.Context) string {
	if v := ctx.Value(ClientIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// GetRequestID retrieves the request ID from the request context.
func GetRequestID(ctx context.Context) string {
	if v := ctx.Value(RequestIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// FromContext extracts the full auth context from a context.Context.
func FromContext(ctx context.Context) *Context {
	return &Context{
		Username:  GetUsername(ctx),
		ClientID:  GetClientID(ctx),
		RequestID: GetRequestID(ctx),
	}
}

// RequireAuth is a middleware that requires internal auth headers to be present.
// Use this for endpoints that must only be accessible from core-app.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username := r.Header.Get(contracts.HeaderUsername)
		if strings.TrimSpace(username) == "" {
			writeErrorResponse(w, contracts.ErrCodeUnauthorized, "missing internal auth context")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// writeErrorResponse writes a JSON error response.
func writeErrorResponse(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	// Simple JSON response without importing encoding/json
	w.Write([]byte(`{"code":` + strconv.Itoa(code) + `,"message":"` + message + `"}`))
}
