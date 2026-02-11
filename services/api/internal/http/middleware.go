package http

import (
	"net/http"
	"strings"
)

// AuthMiddleware handles authentication for the API.
type AuthMiddleware struct {
	// emailExtractor is a function that retrieves the user's email from the request.
	// It returns the email and an error (or nil).
	emailExtractor func(r *http.Request) (string, error)
}

// NewAuthMiddleware creates a new AuthMiddleware with the given email extractor.
func NewAuthMiddleware(extractor func(r *http.Request) (string, error)) *AuthMiddleware {
	return &AuthMiddleware{
		emailExtractor: extractor,
	}
}

// Handle wraps a http.Handler with authentication logic.
func (m *AuthMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		email, err := m.emailExtractor(r)
		if err != nil {
			// Assume error means not authenticated/no session
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Check if email domain is glowforge.com
		if !strings.HasSuffix(email, "@glowforge.com") {
			http.Error(w, "Forbidden: Only @glowforge.com emails are allowed", http.StatusForbidden)
			return
		}

		// Proceed to next handler
		next.ServeHTTP(w, r)
	})
}
