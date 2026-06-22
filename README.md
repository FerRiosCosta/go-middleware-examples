# go-middleware-examples

A practical Go project demonstrating how to build and chain HTTP middleware using only the standard library.

## Middleware

| Middleware | Description |
|---|---|
| `RequestID` | Generates a UUID for each request, stores it in the context, and sets the `X-Request-ID` response header. |
| `Logger` | Logs method, path, status code, duration, and request ID for every request using `log/slog`. |
| `Auth` | Validates a Bearer token from the `Authorization` header. Returns `401` if missing or invalid. |

## Project Structure

```
go-middleware-examples/
├── cmd/
│   └── server/
│       └── main.go          # Entry point, middleware chain setup
└── internal/
    └── middleware/
        ├── auth.go          # Bearer token authentication
        ├── logger.go        # Request/response logging
        └── requestid.go     # Request ID injection
```

## Getting Started

**Prerequisites:** Go 1.22+

```bash
git clone https://github.com/FerRiosCosta/go-middleware-examples.git
cd go-middleware-examples
go mod download
go run ./cmd/server
```

The server starts on port `8080`.

## Usage

All requests to `/user` require a valid Bearer token:

```bash
# Authenticated request
curl -H "Authorization: Bearer MblhPvdo0TY9Cc1o7vw8yAmIYQo41jSkH54J3yWZ5QpFS0M5yVZr7rhXJXuzfHRO" \
  http://localhost:8080/user

# Missing token → 401
curl http://localhost:8080/user
```

## Middleware Chain

The middleware wraps handlers from outermost to innermost. The order matters — each layer runs before passing the request deeper:

```
RequestID → Logger → Auth → handler
```

- `RequestID` runs first so every subsequent middleware and handler has access to the ID via `middleware.GetRequestID(r.Context())`.
- `Logger` runs after `RequestID` so it can include the request ID in log output.
- `Auth` gates access before the handler runs.

## Example Log Output

```
2026/06/21 20:24:27 INFO request method=GET path=/user status=200 duration=31.5µs requestID="a3f1c2d4-..."
```
