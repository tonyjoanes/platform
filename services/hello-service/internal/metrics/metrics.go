// Package metrics sets up a custom Prometheus registry with application metrics.
//
// Using a custom registry (not the default prometheus.DefaultRegisterer) is
// best practice because:
//   - It avoids collisions between tests that might run in parallel
//   - It makes it explicit which metrics belong to this service
//   - It prevents accidentally exposing third-party library metrics
//
// The /metrics endpoint is served without the promhttp package to keep the
// dependency tree minimal. Instead, it uses expfmt directly to write the
// Prometheus text exposition format.
package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/common/expfmt"
)

// Registry wraps a Prometheus registry and exposes named metric variables.
// Callers use the exported fields directly to record observations.
type Registry struct {
	reg *prometheus.Registry

	// HelloRequests counts all requests to /hello endpoints.
	HelloRequests prometheus.Counter

	// HTTPDuration measures the latency of HTTP requests, labelled by
	// HTTP method, URL path, and response status code.
	HTTPDuration *prometheus.HistogramVec
}

// NewRegistry creates and registers all application metrics.
func NewRegistry() *Registry {
	reg := prometheus.NewRegistry()

	// GoCollector reports Go runtime stats: goroutine count, GC pauses, memory.
	reg.MustRegister(collectors.NewGoCollector())

	// ProcessCollector reports OS-level stats: CPU time, open file descriptors.
	reg.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	helloRequests := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "hello_requests_total",
		Help: "Total number of requests to /hello endpoints.",
	})

	// DefBuckets covers the range 5ms–10s, which suits most HTTP services.
	httpDuration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request latency in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path", "status_code"})

	reg.MustRegister(helloRequests, httpDuration)

	return &Registry{
		reg:           reg,
		HelloRequests: helloRequests,
		HTTPDuration:  httpDuration,
	}
}

// Handler returns an HTTP handler for the /metrics endpoint.
// It writes the Prometheus text exposition format using expfmt directly,
// avoiding the promhttp package's dependency on klauspost/compress.
func (r *Registry) Handler() http.Handler {
	format := expfmt.NewFormat(expfmt.TypeTextPlain)
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mfs, err := r.reg.Gather()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", string(format))
		enc := expfmt.NewEncoder(w, format)
		for _, mf := range mfs {
			if err := enc.Encode(mf); err != nil {
				// Headers are already sent; we can't change the status.
				return
			}
		}
	})
}
