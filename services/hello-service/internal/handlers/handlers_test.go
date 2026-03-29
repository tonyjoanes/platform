package handlers_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tonyjoanes/platform/services/hello-service/internal/handlers"
	"github.com/tonyjoanes/platform/services/hello-service/internal/metrics"
)

// newHandler creates a Handler wired with a real (but discarded) logger and
// a fresh metrics registry for each test.
func newHandler(t *testing.T) *handlers.Handler {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	reg := metrics.NewRegistry()
	return handlers.New(logger, reg)
}

func TestHealthz(t *testing.T) {
	h := newHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	h.Healthz(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("want status 200, got %d", rr.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["status"] != "ok" {
		t.Errorf("want status=ok, got %q", resp["status"])
	}
}

func TestReadyz(t *testing.T) {
	h := newHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rr := httptest.NewRecorder()
	h.Readyz(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("want status 200, got %d", rr.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["status"] != "ready" {
		t.Errorf("want status=ready, got %q", resp["status"])
	}
}

func TestHello(t *testing.T) {
	h := newHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/hello", nil)
	rr := httptest.NewRecorder()
	h.Hello(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("want status 200, got %d", rr.Code)
	}

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("want Content-Type application/json, got %q", ct)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !strings.Contains(resp["message"], "Hello") {
		t.Errorf("want message to contain 'Hello', got %q", resp["message"])
	}
}

func TestHelloName(t *testing.T) {
	tests := []struct {
		name     string
		wantBody string
	}{
		{"Alice", "Hello, Alice!"},
		{"World", "Hello, World!"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHandler(t)

			// Use a ServeMux to test path value extraction properly.
			// httptest.NewRequest alone doesn't populate r.PathValue.
			mux := http.NewServeMux()
			mux.HandleFunc("GET /hello/{name}", h.HelloName)

			req := httptest.NewRequest(http.MethodGet, "/hello/"+tc.name, nil)
			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("want status 200, got %d", rr.Code)
			}

			var resp map[string]string
			if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if resp["message"] != tc.wantBody {
				t.Errorf("want message %q, got %q", tc.wantBody, resp["message"])
			}
		})
	}
}
