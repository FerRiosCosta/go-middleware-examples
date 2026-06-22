package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// responseWriter wraps http.ResponseWriter to capture the status code.
// http.ResponseWriter doesn't expose the status code after it's written,
// so we intercept WriteHeader to save it.
type responseWriter struct {
	http.ResponseWriter     // embed the original — we get all its methods for free
	statusCode          int // the status code the handler wrote
}

// WriteHeader intercepts the status code before passing it through.
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code                // save it for logging
	rw.ResponseWriter.WriteHeader(code) // pass it through to the real writer
}

// Logger logs each request's method, path, status code, duration,
// and request ID (if set by the RequestID middleware).
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Record when the request arrived.
		start := time.Now()

		// Wrap the ResponseWriter so we can capture the status code.
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK, // default to 200 if WriteHeader is never called
		}

		// Call the next handler — this is where the actual work happens.
		next.ServeHTTP(wrapped, r)

		// By the time we reach here, the handler has finished.
		// We can now log everything we know about this request.
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", wrapped.statusCode,
			"duration", time.Since(start).String(),
			"requestID", GetRequestID(r.Context()), // set by RequestID middleware
		)
	})
}
