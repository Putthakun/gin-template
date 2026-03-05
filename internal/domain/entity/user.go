// Package entity contains the core domain models.
// Rules:
//   - NO framework imports (no GORM, no Gin, no HTTP).
//   - Structs represent real business concepts and may contain domain logic.
//   - Keep this package pure so it can be tested without any infrastructure.
package entity

import (
	"errors"
	"time"
)

// UserRole is a typed string to prevent accidental role misuse.
type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

// User is the core domain entity.
// It has NO GORM tags — those live in the repository/postgres/model package.
type User struct {
	ID        uint
	Name      string
	Email     string
	Password  string // always stored as a bcrypt hash
	Role      UserRole
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUser is a factory / constructor that enforces basic domain invariants.
// Business rule: name and email are mandatory; role defaults to RoleUser.
func NewUser(name, email, hashedPassword string) (*User, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if email == "" {
		return nil, errors.New("email is required")
	}
	if hashedPassword == "" {
		return nil, errors.New("password is required")
	}
	return &User{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
		Role:     RoleUser,
	}, nil
}

// IsAdmin is an example of domain logic living on the entity.
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}
