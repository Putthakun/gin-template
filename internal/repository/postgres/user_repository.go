// Package postgres contains GORM-based implementations of the domain repository interfaces.
// Rules:
//   - Only this package knows about GORM and SQL.
//   - All methods accept/return domain entities (never GORM models to callers).
//   - Map between entity ↔ model using model.ToDomain() / model.FromDomain().
package postgres

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/example/gin-template/internal/domain/entity"
	domainRepo "github.com/example/gin-template/internal/domain/repository"
	"github.com/example/gin-template/internal/repository/postgres/model"
)

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository returns a UserRepository backed by PostgreSQL via GORM.
// The returned value satisfies the domainRepo.UserRepository interface.
func NewUserRepository(db *gorm.DB) domainRepo.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	m := model.FromDomain(user)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	// Populate generated fields back into the domain entity.
	user.ID = m.ID
	user.CreatedAt = m.CreatedAt
	user.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*entity.User, error) {
	var m model.User
	err := r.db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // not found → nil, nil (caller checks nil)
	}
	if err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	var m model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *userRepository) FindAll(ctx context.Context) ([]*entity.User, error) {
	var models []*model.User
	if err := r.db.WithContext(ctx).Find(&models).Error; err != nil {
		return nil, err
	}
	users := make([]*entity.User, len(models))
	for i, m := range models {
		users[i] = m.ToDomain()
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	m := model.FromDomain(user)
	return r.db.WithContext(ctx).Save(m).Error
}

func (r *userRepository) Delete(ctx context.Context, id uint) error {
	// GORM soft-delete: sets deleted_at instead of removing the row.
	return r.db.WithContext(ctx).Delete(&model.User{}, id).Error
}
