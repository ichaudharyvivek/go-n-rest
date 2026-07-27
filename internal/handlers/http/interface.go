package http

import (
	"context"

	"github.com/google/uuid"

	"go-boilerplate/internal/domain"
)

/*
Go Interface Design Guideline:

In this codebase, we adhere to the official Go style guide regarding interface definitions:
"Go interfaces generally belong in the package that uses values of the interface type,
not the package that implements those values." (https://go.dev)

Key Rules for Our Architecture:
1. Define at the Consumer: Place interfaces in the package that reads or calls the methods
   (e.g., the Controller defines the Service interface; the Service defines the Repository interface).
2. Return Concrete Types: Implementation packages (producers) should return concrete structs
   or pointers, not interfaces.
3. Leverage Implicit Implementation: Because Go uses implicit structural typing ("duck typing"),
   concrete implementations do not need to import or explicitly declare these interfaces.

This approach keeps our packages decoupled, prevents circular dependencies, avoids premature
abstraction, and allows each layer to define and mock exactly what it needs for testing.
*/

type UserService interface {
	Create(ctx context.Context, email, name string, age int) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
}
