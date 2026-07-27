// Package postgres provides GORM-backed implementations of the repository ports
// consumed by the service layer.
package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-boilerplate/internal/domain"
	"go-boilerplate/pkg/errorsx"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, u *domain.User) error {
	ctx, span := tracer.Start(ctx, "UserRepo.Create")
	defer span.End()

	m := fromDomain(u)
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return errorsx.Wrap(err, "insert user")
	}
	return nil
}

func (r *UserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	ctx, span := tracer.Start(ctx, "UserRepo.GetByID")
	defer span.End()

	var m userModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errorsx.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, errorsx.Wrap(err, "select user")
	}
	user := m.toDomain()
	return &user, nil
}

func (r *UserRepo) List(ctx context.Context) ([]domain.User, error) {
	ctx, span := tracer.Start(ctx, "UserRepo.List")
	defer span.End()

	var models []userModel
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&models).Error; err != nil {
		return nil, errorsx.Wrap(err, "select users")
	}

	users := make([]domain.User, len(models))
	for i, m := range models {
		users[i] = m.toDomain()
	}
	return users, nil
}
