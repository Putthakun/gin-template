package user

import "context"

// UseCase defines the application business rules for the User domain.
// The delivery layer depends on this interface, making it easy to swap
// implementations or create mocks for testing.
type UseCase interface {
	Register(ctx context.Context, req RegisterRequest) (*UserResponse, error)
	Login(ctx context.Context, req LoginRequest) (*LoginResponse, error)
	GetByID(ctx context.Context, id uint) (*UserResponse, error)
	GetAll(ctx context.Context) ([]*UserResponse, error)
	Update(ctx context.Context, id uint, req UpdateUserRequest) (*UserResponse, error)
	Delete(ctx context.Context, id uint) error
}
