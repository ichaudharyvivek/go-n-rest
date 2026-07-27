package router

import (
	httpHandler "go-boilerplate/internal/handlers/http"

	"github.com/go-chi/chi/v5"
)

type HealthRouter struct {
	healthHandler *httpHandler.HealthHandler
}

func NewHealthRouter() *HealthRouter {
	return &HealthRouter{
		healthHandler: httpHandler.NewHealthHandler(),
	}
}

func (hr *HealthRouter) RegisterRoutes(r chi.Router) {
	r.Get("/health", hr.healthHandler.GetHealth)
}
