// Package service holds the application's business logic, orchestrating the
// domain model and the repository ports it depends on.
package service

import (
	"context"

	"github.com/google/uuid"

	"go-boilerplate/internal/domain"
	"go-boilerplate/pkg/errorsx"
)

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Create(ctx context.Context, email, name string, age int) (*domain.User, error) {
	ctx, span := tracer.Start(ctx, "UserService.Create")
	defer span.End()

	user := domain.NewUser(email, name, age)
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, errorsx.Wrap(err, "create user")
	}
	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	ctx, span := tracer.Start(ctx, "UserService.GetByID")
	defer span.End()

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errorsx.Wrap(err, "get user by id")
	}
	return user, nil
}

func (s *UserService) List(ctx context.Context) ([]domain.User, error) {
	ctx, span := tracer.Start(ctx, "UserService.List")
	defer span.End()

	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, errorsx.Wrap(err, "list users")
	}
	return users, nil
}
