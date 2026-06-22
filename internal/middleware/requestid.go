package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// key is an unexported type for context keys in this package.
// Using a custom type prevents collisions with keys from other packages.
// (Two packages both using the string "requestID" would overwrite each other.)
type key string

// RequestIDKey is the context key for the request ID.
// Exported so handlers in other packages can retrieve it.
const RequestIDKey key = "requestID"

// RequestID generates a unique ID for every incoming request,
// stores it in the context, and adds it to the response headers.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Generate a new UUID for this request.
		id := uuid.New().String()

		// Store the ID in a new context derived from the request's context.
		// r.Context() returns the existing context — we build on top of it,
		// not replace it, so any previously set values are preserved.
		ctx := context.WithValue(r.Context(), RequestIDKey, id)

		// Add the ID to the response header.
		// This lets clients (and load balancers) correlate their logs with yours.
		w.Header().Set("X-Request-ID", id)

		// This is the line from the previous explanation:
		// create a copy of the request with the new context attached,
		// then pass it to the next handler in the chain.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetRequestID is a helper to retrieve the request ID from a context.
// Handlers call this instead of reaching into the context directly.
func GetRequestID(ctx context.Context) string {
	id, _ := ctx.Value(RequestIDKey).(string)
	return id
}
