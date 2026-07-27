package middleware

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/trace"
)

// WithTracing wraps a handler with OTel instrumentation (span + RED metrics),
// using chi's route pattern for the span name to keep cardinality bounded.
func WithTracing(next http.Handler) http.Handler {
	instrumented := otelhttp.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		routePattern(r)
	}), "HTTP")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		instrumented.ServeHTTP(w, r)
	})
}

func routePattern(r *http.Request) {
	rctx := chi.RouteContext(r.Context())
	if rctx == nil {
		return
	}

	pattern := rctx.RoutePattern()
	if pattern == "" {
		return
	}

	trace.SpanFromContext(r.Context()).SetName(r.Method + " " + pattern)
}
