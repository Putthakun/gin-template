package user

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/example/gin-template/internal/domain/entity"
	domainRepo "github.com/example/gin-template/internal/domain/repository"
	"github.com/example/gin-template/pkg/apperror"
	"github.com/example/gin-template/pkg/config"
)

// useCaseImpl is the concrete implementation. It is unexported so callers must
// use the UseCase interface — enforcing the Dependency Inversion Principle.
type useCaseImpl struct {
	userRepo domainRepo.UserRepository
	cfg      *config.Config
}

// NewUseCase creates a new UseCase. Dependencies are injected via the constructor
// (constructor injection pattern).
func NewUseCase(userRepo domainRepo.UserRepository, cfg *config.Config) UseCase {
	return &useCaseImpl{userRepo: userRepo, cfg: cfg}
}

func (u *useCaseImpl) Register(ctx context.Context, req RegisterRequest) (*UserResponse, error) {
	// Check for duplicate email
	existing, _ := u.userRepo.FindByEmail(ctx, req.Email)
	if existing != nil {
		return nil, apperror.ErrConflict("email already registered")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.ErrInternal("failed to process password")
	}

	user, err := entity.NewUser(req.Name, req.Email, string(hashed))
	if err != nil {
		return nil, apperror.ErrBadRequest(err.Error())
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, apperror.ErrInternal("failed to create user")
	}

	return toResponse(user), nil
}

func (u *useCaseImpl) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := u.userRepo.FindByEmail(ctx, req.Email)
	if err != nil || user == nil {
		// Always return the same message to prevent user enumeration.
		return nil, apperror.ErrUnauthorized("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, apperror.ErrUnauthorized("invalid email or password")
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, apperror.ErrInternal("failed to generate token")
	}

	return &LoginResponse{Token: token, User: *toResponse(user)}, nil
}

func (u *useCaseImpl) GetByID(ctx context.Context, id uint) (*UserResponse, error) {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil || user == nil {
		return nil, apperror.ErrNotFound("user not found")
	}
	return toResponse(user), nil
}

func (u *useCaseImpl) GetAll(ctx context.Context) ([]*UserResponse, error) {
	users, err := u.userRepo.FindAll(ctx)
	if err != nil {
		return nil, apperror.ErrInternal("failed to fetch users")
	}
	result := make([]*UserResponse, len(users))
	for i, user := range users {
		result[i] = toResponse(user)
	}
	return result, nil
}

func (u *useCaseImpl) Update(ctx context.Context, id uint, req UpdateUserRequest) (*UserResponse, error) {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil || user == nil {
		return nil, apperror.ErrNotFound("user not found")
	}

	if req.Name != "" {
		user.Name = req.Name
	}

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, apperror.ErrInternal("failed to update user")
	}
	return toResponse(user), nil
}

func (u *useCaseImpl) Delete(ctx context.Context, id uint) error {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil || user == nil {
		return apperror.ErrNotFound("user not found")
	}
	if err := u.userRepo.Delete(ctx, id); err != nil {
		return apperror.ErrInternal("failed to delete user")
	}
	return nil
}

// generateToken signs a JWT with the user's claims.
func (u *useCaseImpl) generateToken(user *entity.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    string(user.Role),
		"exp":     time.Now().Add(time.Duration(u.cfg.JWT.ExpiryHour) * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(u.cfg.JWT.Secret))
}

// toResponse converts a domain entity to a safe public DTO.
// Keep this mapping private to the use case — callers should never receive raw entities.
func toResponse(user *entity.User) *UserResponse {
	return &UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
}
