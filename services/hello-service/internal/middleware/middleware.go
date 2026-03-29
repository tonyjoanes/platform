// Package middleware provides composable HTTP middleware for the hello-service.
//
// Middleware functions wrap an http.Handler to add cross-cutting behaviour
// such as logging, request ID propagation, and panic recovery.
// They are composed using the Chain function.
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Middleware is a function that wraps an http.Handler.
type Middleware func(http.Handler) http.Handler

// contextKey is an unexported type for context keys in this package.
// Using a private type prevents key collisions with other packages.
type contextKey string

const requestIDKey contextKey = "request_id"

// Chain applies middleware in order: the first listed middleware is the
// outermost wrapper, i.e. it runs first on request and last on response.
//
//	Chain(mux, RequestID(), Logger(), Recovery())
//	→ RequestID → Logger → Recovery → mux
func Chain(h http.Handler, ms ...Middleware) http.Handler {
	// Apply in reverse so index 0 becomes the outer layer.
	for i := len(ms) - 1; i >= 0; i-- {
		h = ms[i](h)
	}
	return h
}

// RequestID extracts or generates a request ID, stores it in the request
// context, and echoes it in the X-Request-ID response header.
// Downstream handlers can retrieve it with RequestIDFromContext.
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Request-ID")
			if id == "" {
				id = uuid.NewString()
			}
			ctx := context.WithValue(r.Context(), requestIDKey, id)
			w.Header().Set("X-Request-ID", id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequestIDFromContext retrieves the request ID stored by the RequestID
// middleware. Returns an empty string if no ID is present.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// responseRecorder wraps http.ResponseWriter to capture the status code
// written by the handler, so middleware can log it after the fact.
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

// RequestLogger logs each request's method, path, status code, and duration
// at INFO level using structured fields.
func RequestLogger(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rr := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(rr, r)
			logger.InfoContext(r.Context(), "request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rr.statusCode,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", RequestIDFromContext(r.Context()),
			)
		})
	}
}

// Recovery catches panics from downstream handlers, logs them, and returns
// an HTTP 500 response. Without this, an unhandled panic would crash the
// goroutine and close the connection without a response.
func Recovery(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.ErrorContext(r.Context(), "panic recovered",
						"err", err,
						"request_id", RequestIDFromContext(r.Context()),
					)
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
