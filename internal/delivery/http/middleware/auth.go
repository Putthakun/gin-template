package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/example/gin-template/pkg/apperror"
	"github.com/example/gin-template/pkg/config"
	"github.com/example/gin-template/pkg/response"
)

// Context keys — use typed constants to avoid collisions with other middleware.
const (
	UserIDKey    = "user_id"
	UserEmailKey = "user_email"
	UserRoleKey  = "user_role"
)

// Auth validates the Bearer JWT and populates the Gin context with user claims.
// Subsequent handlers (and RequireRole) read the values via c.Get(UserIDKey) etc.
func Auth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Error(c, apperror.ErrUnauthorized("missing authorization header"))
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, apperror.ErrUnauthorized("authorization header format must be 'Bearer <token>'"))
			c.Abort()
			return
		}

		token, err := jwt.Parse(parts[1], func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, apperror.ErrUnauthorized("unexpected signing method")
			}
			return []byte(cfg.JWT.Secret), nil
		})
		if err != nil || !token.Valid {
			response.Error(c, apperror.ErrUnauthorized("invalid or expired token"))
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response.Error(c, apperror.ErrUnauthorized("invalid token claims"))
			c.Abort()
			return
		}

		c.Set(UserIDKey, uint(claims["user_id"].(float64)))
		c.Set(UserEmailKey, claims["email"].(string))
		c.Set(UserRoleKey, claims["role"].(string))
		c.Next()
	}
}

// RequireRole is a RBAC middleware that must be used AFTER Auth.
// Pass the roles that are allowed to access the route.
//
//	users.Use(middleware.RequireRole("admin"))
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(UserRoleKey)
		if !exists {
			response.Error(c, apperror.ErrUnauthorized("unauthorized"))
			c.Abort()
			return
		}
		for _, r := range roles {
			if role.(string) == r {
				c.Next()
				return
			}
		}
		response.Error(c, apperror.ErrForbidden("insufficient permissions"))
		c.Abort()
	}
}
