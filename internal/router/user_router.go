package router

import (
	httpHandler "go-boilerplate/internal/handlers/http"

	"github.com/go-chi/chi/v5"
)

type UserRouter struct {
	userHandler *httpHandler.UserHandler
}

func NewUserRouter(userHandler *httpHandler.UserHandler) *UserRouter {
	return &UserRouter{userHandler: userHandler}
}

func (ur *UserRouter) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Post("/", ur.userHandler.CreateUser)
		r.Get("/", ur.userHandler.ListUsers)
		r.Route("/{userId}", func(r chi.Router) {
			r.Get("/", ur.userHandler.GetUser)
		})
	})
}
