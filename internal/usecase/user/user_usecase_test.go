// Unit tests for the User use case.
// We mock the UserRepository so tests run without a real database.
// Pattern: Arrange → Act → Assert (AAA)
package user_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/example/gin-template/internal/domain/entity"
	"github.com/example/gin-template/internal/usecase/user"
	"github.com/example/gin-template/pkg/config"
)

// ── Mock ──────────────────────────────────────────────────────────────────────

// mockUserRepo satisfies the domainRepo.UserRepository interface using testify/mock.
type mockUserRepo struct{ mock.Mock }

func (m *mockUserRepo) Create(ctx context.Context, u *entity.User) error {
	return m.Called(ctx, u).Error(0)
}
func (m *mockUserRepo) FindByID(ctx context.Context, id uint) (*entity.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}
func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}
func (m *mockUserRepo) FindAll(ctx context.Context) ([]*entity.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*entity.User), args.Error(1)
}
func (m *mockUserRepo) Update(ctx context.Context, u *entity.User) error {
	return m.Called(ctx, u).Error(0)
}
func (m *mockUserRepo) Delete(ctx context.Context, id uint) error {
	return m.Called(ctx, id).Error(0)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func testConfig() *config.Config {
	return &config.Config{
		JWT: config.JWTConfig{Secret: "test-secret", ExpiryHour: 1},
	}
}

// ── Tests ─────────────────────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	repo := &mockUserRepo{}
	uc := user.NewUseCase(repo, testConfig())

	repo.On("FindByEmail", mock.Anything, "alice@example.com").Return(nil, nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*entity.User")).Return(nil)

	result, err := uc.Register(context.Background(), user.RegisterRequest{
		Name:     "Alice",
		Email:    "alice@example.com",
		Password: "password123",
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Alice", result.Name)
	assert.Equal(t, "alice@example.com", result.Email)
	assert.Equal(t, "user", result.Role)
	repo.AssertExpectations(t)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	repo := &mockUserRepo{}
	uc := user.NewUseCase(repo, testConfig())

	existing := &entity.User{ID: 1, Email: "alice@example.com"}
	repo.On("FindByEmail", mock.Anything, "alice@example.com").Return(existing, nil)

	_, err := uc.Register(context.Background(), user.RegisterRequest{
		Name:     "Alice",
		Email:    "alice@example.com",
		Password: "password123",
	})

	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &mockUserRepo{}
	uc := user.NewUseCase(repo, testConfig())

	repo.On("FindByID", mock.Anything, uint(99)).Return(nil, nil)

	_, err := uc.GetByID(context.Background(), 99)

	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestGetAll_Success(t *testing.T) {
	repo := &mockUserRepo{}
	uc := user.NewUseCase(repo, testConfig())

	users := []*entity.User{
		{ID: 1, Name: "Alice", Email: "alice@example.com", Role: entity.RoleUser},
		{ID: 2, Name: "Bob", Email: "bob@example.com", Role: entity.RoleAdmin},
	}
	repo.On("FindAll", mock.Anything).Return(users, nil)

	result, err := uc.GetAll(context.Background())

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	repo.AssertExpectations(t)
}

func TestDelete_NotFound(t *testing.T) {
	repo := &mockUserRepo{}
	uc := user.NewUseCase(repo, testConfig())

	repo.On("FindByID", mock.Anything, uint(99)).Return(nil, nil)

	err := uc.Delete(context.Background(), 99)

	assert.Error(t, err)
	repo.AssertExpectations(t)
}
