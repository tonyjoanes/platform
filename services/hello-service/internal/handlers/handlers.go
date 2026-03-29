// Package handlers contains the HTTP request handlers for the hello-service.
//
// The Handler struct holds shared dependencies (logger, metrics). All handler
// methods are defined on this struct, keeping state explicit and making the
// handlers easy to test by injecting fakes.
package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/tonyjoanes/platform/services/hello-service/internal/metrics"
	"github.com/tonyjoanes/platform/services/hello-service/internal/middleware"
)

// Handler holds the shared dependencies for all HTTP handlers.
type Handler struct {
	logger    *slog.Logger
	metrics   *metrics.Registry
	startTime time.Time
}

// New creates a Handler with the given logger and metrics registry.
func New(logger *slog.Logger, reg *metrics.Registry) *Handler {
	return &Handler{
		logger:    logger,
		metrics:   reg,
		startTime: time.Now(),
	}
}

// --- Response types ---

type healthResponse struct {
	Status string `json:"status"`
	Uptime string `json:"uptime,omitempty"`
}

type helloResponse struct {
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// --- Handlers ---

// Healthz is the liveness probe endpoint (GET /healthz).
// Kubernetes uses this to decide whether to restart a pod.
// Return 200 as long as the process is alive — don't check external dependencies here.
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

// Readyz is the readiness probe endpoint (GET /readyz).
// Kubernetes uses this to decide whether to send traffic to a pod.
// In production, check DB connectivity, cache warmup, etc. before returning 200.
func (h *Handler) Readyz(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(h.startTime).Round(time.Second).String()
	writeJSON(w, http.StatusOK, healthResponse{Status: "ready", Uptime: uptime})
}

// Hello handles GET /hello.
// Returns a generic greeting with the request ID for traceability.
func (h *Handler) Hello(w http.ResponseWriter, r *http.Request) {
	h.metrics.HelloRequests.Inc()
	writeJSON(w, http.StatusOK, helloResponse{
		Message:   "Hello from the IDP!",
		RequestID: middleware.RequestIDFromContext(r.Context()),
	})
}

// HelloName handles GET /hello/{name}.
// Demonstrates Go 1.22 path parameter extraction using r.PathValue.
func (h *Handler) HelloName(w http.ResponseWriter, r *http.Request) {
	h.metrics.HelloRequests.Inc()
	name := r.PathValue("name") // Go 1.22+ stdlib path value extraction
	writeJSON(w, http.StatusOK, helloResponse{
		Message:   "Hello, " + name + "!",
		RequestID: middleware.RequestIDFromContext(r.Context()),
	})
}

// writeJSON serialises v to JSON and writes it with the given HTTP status code.
// It sets Content-Type to application/json before writing the status code.
// Order matters: WriteHeader must come after all header modifications.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// Headers are already sent; we can't change the status code.
		// The client will receive a truncated or malformed response.
		_ = err
	}
}
