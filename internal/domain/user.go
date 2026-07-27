// Package domain holds the core business entities and their errors, free of any
// framework or infrastructure dependency.
package domain

import (
	"time"

	"github.com/google/uuid"

	"go-boilerplate/pkg/errorsx"
)

var ErrUserNotFound = errorsx.New("user not found")

type User struct {
	ID        uuid.UUID
	Email     string
	Name      string
	Age       int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewUser(email, name string, age int) *User {
	return &User{
		ID:        uuid.New(),
		Email:     email,
		Name:      name,
		Age:       age,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
