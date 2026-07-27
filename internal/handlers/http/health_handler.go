package http

import (
	"context"
	"net/http"
	"time"

	"go-boilerplate/pkg/httpx"
	obs "go-boilerplate/pkg/observability"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) GetHealth(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "GetHealth")
	defer span.End()

	tag := "Handler | GetHealth"
	obs.Log(ctx).Info().Str("tag", tag).Msg("Health check request")

	h.checkHealth(ctx)

	httpx.Status(http.StatusOK).Message("All services are running").JSON(w)
}

func (h *HealthHandler) checkHealth(ctx context.Context) {
	_, span := tracer.Start(ctx, "checkHealth")
	defer span.End()

	// This is a dummy function that will simulate real work.
	time.Sleep(1 * time.Second)
}
