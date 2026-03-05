// Package model contains GORM database models.
// These are intentionally separate from domain entities so that:
//   1. Domain entities stay free of framework annotations.
//   2. We can evolve the DB schema without touching business logic.
//   3. GORM-specific features (soft delete, hooks) are isolated here.
package model

import (
	"time"

	"gorm.io/gorm"

	"github.com/example/gin-template/internal/domain/entity"
)

// User is the GORM representation of the users table.
type User struct {
	ID        uint           `gorm:"primarykey"`
	Name      string         `gorm:"type:varchar(100);not null"`
	Email     string         `gorm:"type:varchar(255);uniqueIndex;not null"`
	Password  string         `gorm:"type:varchar(255);not null"`
	Role      string         `gorm:"type:varchar(50);not null;default:'user'"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"` // soft delete
}

// TableName overrides the default table name.
func (User) TableName() string { return "users" }

// ToDomain converts the GORM model to a pure domain entity.
func (u *User) ToDomain() *entity.User {
	return &entity.User{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Password:  u.Password,
		Role:      entity.UserRole(u.Role),
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// FromDomain converts a domain entity to the GORM model.
func FromDomain(u *entity.User) *User {
	return &User{
		ID:       u.ID,
		Name:     u.Name,
		Email:    u.Email,
		Password: u.Password,
		Role:     string(u.Role),
	}
}
