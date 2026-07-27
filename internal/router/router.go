package router

import "github.com/go-chi/chi/v5"

type RouteRegistrar interface {
	RegisterRoutes(r chi.Router)
}

func AddRouters(r chi.Router, registrars ...RouteRegistrar) {
	for _, registrar := range registrars {
		registrar.RegisterRoutes(r)
	}
}
