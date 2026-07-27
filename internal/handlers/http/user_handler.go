// Package http contains the HTTP handlers, their request/response DTOs, and the
// per-package tracer/validator shared across them.
package http

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"go-boilerplate/internal/domain"
	"go-boilerplate/pkg/errorsx"
	"go-boilerplate/pkg/httpx"
	obs "go-boilerplate/pkg/observability"
)

type UserHandler struct {
	userService UserService
}

func NewUserHandler(userService UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "UserHandler.CreateUser")
	defer span.End()

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Status(http.StatusBadRequest).Error("invalid request body").JSON(w)
		return
	}
	if msgs, ok := validationErrors(&req); !ok {
		httpx.Status(http.StatusBadRequest).Errors(msgs).JSON(w)
		return
	}

	user, err := h.userService.Create(ctx, req.Email, req.Name, req.Age)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	obs.Log(ctx).Info().Str("userId", user.ID.String()).Msg("User created successfully")
	httpx.Status(http.StatusCreated).Data(newUserResponse(*user)).Message("User created successfully").JSON(w)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "UserHandler.GetUser")
	defer span.End()

	id, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		httpx.Status(http.StatusBadRequest).Error("invalid user id").JSON(w)
		return
	}

	user, err := h.userService.GetByID(ctx, id)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	httpx.Status(http.StatusOK).Data(newUserResponse(*user)).Message("User fetched successfully").JSON(w)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "UserHandler.ListUsers")
	defer span.End()

	users, err := h.userService.List(ctx)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	obs.Log(ctx).Info().Int("userLen", len(users)).Msg("Users fetched successfully")
	httpx.Status(http.StatusOK).Data(newUserResponses(users)).Message("Users fetched successfully").JSON(w)
}

// validationErrors runs the struct validator and returns human-readable messages.
// The bool is false when validation failed.
func validationErrors(v any) ([]string, bool) {
	err := validate.Struct(v)
	if err == nil {
		return nil, true
	}
	var verrs validator.ValidationErrors
	if errorsx.As(err, &verrs) {
		msgs := make([]string, len(verrs))
		for i, fe := range verrs {
			msgs[i] = fe.Field() + " failed on the '" + fe.Tag() + "' rule"
		}
		return msgs, false
	}
	return []string{"validation failed"}, false
}

// writeServiceError translates a service/domain error into an HTTP response.
// Known domain errors map to specific statuses; anything else is logged (single
// handling rule) and returned as a generic 500 so internals never leak to clients.
func writeServiceError(ctx context.Context, w http.ResponseWriter, err error) {
	switch {
	case errorsx.Is(err, domain.ErrUserNotFound):
		httpx.Status(http.StatusNotFound).Error("user not found").JSON(w)
	default:
		obs.Log(ctx).Error().Err(err).Str("tag", "Handler | user").Msg("unexpected error")
		httpx.Status(http.StatusInternalServerError).Error("internal server error").JSON(w)
	}
}
