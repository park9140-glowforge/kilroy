package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		email          string
		expectedStatus int
	}{
		{
			name:           "valid glowforge email",
			email:          "user@glowforge.com",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid email domain",
			email:          "hacker@example.com",
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "no email",
			email:          "",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock handler that just returns 200 OK
			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			// Create the middleware
			// We'll use a "dev mode" style where we pass the email in a header for testing purposes
			// or a mock session store. For simplicity in this test without full OAuth setup,
			// let's assume we can mock the session lookup or use a header for the "simplified" check.
			// The implementation will likely look for a session, but for the test we need to inject state.
			// Let's assume a constructor NewAuthMiddleware that takes a specialized config or interface.
			
			// For this test, we'll verify the logic that checks the email domain.
			// We can simulate an authenticated user by setting a context key or a mock session.
			// To keep it simple and testable, let's say the middleware checks a "X-Test-Email" header
			// in dev/test mode, or we inject a function to get the user email.
			
			middleware := NewAuthMiddleware(func(r *http.Request) (string, error) {
				email := r.Header.Get("X-Test-Email")
				if email == "" {
					return "", http.ErrNoCookie // Simulate no session
				}
				return email, nil
			})

			req := httptest.NewRequest("GET", "/", nil)
			if tt.email != "" {
				req.Header.Set("X-Test-Email", tt.email)
			}

			rr := httptest.NewRecorder()
			middleware.Handle(nextHandler).ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v",
					rr.Code, tt.expectedStatus)
			}
		})
	}
}
