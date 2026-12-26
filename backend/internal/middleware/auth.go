package middleware

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/andreistefanciprian/phrasely/internal/auth"
)

// contextKey is an unexported type for context keys in this package,
// preventing collisions with keys from other packages.
type contextKey string

const UserIDKey contextKey = "user_id"

// Authenticate validates the JWT on protected routes and injects the user ID
// into the request context. Unprotected routes pass through unchanged.
func Authenticate(jwtSecret string) func(http.Handler) http.Handler {
	// Precompute once per middleware init — avoids allocating []byte on every request.
	secretBytes := []byte(jwtSecret)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isUnprotected(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				slog.Warn("auth: bearer rejected", "path", r.URL.Path, "reason", "missing_or_invalid_header")
				respondUnauthorized(w)
				return
			}
			// TrimSpace guards against a trailing space in the header value
			// which would cause an otherwise-valid token to be rejected.
			tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))

			userID, err := auth.ParseJWT(tokenStr, secretBytes)
			if err != nil {
				slog.Warn("auth: bearer rejected", "path", r.URL.Path, "reason", "jwt_validation_failed")
				respondUnauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext retrieves the authenticated user ID from the request context.
// Returns empty string if not present (i.e. on unprotected routes).
func UserIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(UserIDKey).(string)
	return id
}

// isUnprotected returns true for routes that do not require authentication.
func isUnprotected(path string) bool {
	return path == "/health" ||
		strings.HasPrefix(path, "/auth/") ||
		path == auth.ReviewerLoginPath ||
		// /waitlist — called from the public landing page before the visitor
		// has an account, same as /auth/request.
		path == "/waitlist" ||
		// /internal/oauth/register — Dynamic Client Registration, called by mcp before
		// any user session exists. Network isolation is the access control.
		path == "/internal/oauth/register" ||
		// /internal/oauth/clients/{id} — client lookup, called by the frontend to validate
		// client_id + redirect_uri before showing the consent screen (no user JWT involved).
		strings.HasPrefix(path, "/internal/oauth/clients/") ||
		// /internal/oauth/token — called by mcp to exchange an auth code for tokens.
		// The PKCE code_verifier is the credential here, not a user JWT.
		path == "/internal/oauth/token"
}

func respondUnauthorized(w http.ResponseWriter) {
	// RFC 6750 §3: 401 responses for Bearer-protected resources must include
	// WWW-Authenticate so clients know which auth scheme is required.
	w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
}
