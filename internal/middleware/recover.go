package middleware

import (
	"fmt"
	obs "go-boilerplate/pkg/observability"
	"net/http"
	"runtime/debug"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Recover recovers from a panic in any downstream handler: records it on the
// active span (if any), logs it, writes a 500, and keeping the process alive.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}

			ctx := r.Context()
			err, ok := rec.(error)
			if !ok {
				err = fmt.Errorf("%v", rec)
			}

			if span := trace.SpanFromContext(ctx); span.IsRecording() {
				span.RecordError(err)
				span.SetStatus(codes.Error, "panic recovered")
			}

			obs.Log(ctx).Error().
				Err(err).
				Bytes("stack", debug.Stack()).
				Msg("panic recovered")

			w.WriteHeader(http.StatusInternalServerError)
		}()
		next.ServeHTTP(w, r)
	})
}
