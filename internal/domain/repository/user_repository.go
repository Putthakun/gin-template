// Package repository defines interfaces for data access.
// Rules:
//   - Interfaces only — no implementations here.
//   - Methods accept context.Context as the first argument (for timeouts/tracing).
//   - Return domain entities, not database models.
//
// The concrete implementations live in internal/repository/postgres/.
package repository

import (
	"context"

	"github.com/example/gin-template/internal/domain/entity"
)

// UserRepository is the contract that any storage backend must satisfy.
// The use case layer depends on this interface, NOT on the concrete implementation.
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id uint) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	FindAll(ctx context.Context) ([]*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uint) error
}
