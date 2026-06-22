package middleware

import (
	"net/http"
	"strings"
)

// Auth checks for a valid Bearer token in the Authorization header.
// If the token is missing or invalid, it returns 401 and stops the chain —
// next.ServeHTTP is never called, so the handler never runs.
func Auth(validToken string) func(http.Handler) http.Handler {
	// Return a middleware function — this pattern lets us configure
	// middleware with parameters (the token) while keeping the standard shape.
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Read the Authorization header.
			authHeader := r.Header.Get("Authorization")

			// Check the format: "Bearer <token>"
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				// Respond with 401 and stop. next.ServeHTTP is never called.
				http.Error(w, "missing or malformed token", http.StatusUnauthorized)
				return
			}

			// Validate the token.
			// In a real app you'd verify a JWT or look up the token in a database.
			if parts[1] != validToken {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			// Token is valid — pass the request to the next handler.
			next.ServeHTTP(w, r)
		})
	}
}
