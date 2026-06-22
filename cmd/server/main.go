package main

import (
	"fmt"
	"net/http"

	"github.com/FerRiosCosta/go-middleware-examples/internal/middleware"
)

// userHandler is the actual business logic.
// It doesn't know about auth, logging, or request IDs —
// all of that is handled by middleware before it runs.
func userHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve the request ID that was set by RequestID middleware.
	id := middleware.GetRequestID(r.Context())
	fmt.Fprintf(w, "hello! your request ID is %s\n", id)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/user", userHandler)

	// Chain middleware by wrapping from the outside in.
	// The outermost middleware runs first on the way IN,
	// and last on the way OUT.
	//
	// RequestID must wrap Logger — not the other way around.
	// Logger only ever sees the *r it directly receives. If RequestID
	// runs AFTER Logger, Logger is holding the original request,
	// not the enriched one RequestID produces — so the ID would be empty.
	//
	// Execution order for a request:
	//   RequestID → Logger → Auth → userHandler
	//               (then back out in reverse)
	handler := middleware.RequestID(
		middleware.Logger(
			middleware.Auth("MblhPvdo0TY9Cc1o7vw8yAmIYQo41jSkH54J3yWZ5QpFS0M5yVZr7rhXJXuzfHRO")(
				mux,
			),
		),
	)

	http.ListenAndServe(":8080", handler)
}
