// Package user contains the Use Case (Application Business Rules) for users.
// DTOs (Data Transfer Objects) live here — they are the contract between the
// delivery layer (HTTP handlers) and the use case layer.
//
// Binding tags (binding:"required,...") are Gin-specific but acceptable here
// because DTOs are an interface adapter concern. If you need to support
// multiple delivery mechanisms, move the binding logic to the handler layer.
package user

// RegisterRequest is the input for creating a new user account.
type RegisterRequest struct {
	Name     string `json:"name"     binding:"required,min=2,max=100"`
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// LoginRequest is the input for authenticating a user.
type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// UpdateUserRequest is the input for updating a user's profile.
// All fields are optional; only non-zero values will be applied.
type UpdateUserRequest struct {
	Name string `json:"name" binding:"omitempty,min=2,max=100"`
}

// UserResponse is the safe public representation of a User.
// Note: Password is intentionally excluded.
type UserResponse struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

// LoginResponse wraps the JWT token and user info returned after login.
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}
