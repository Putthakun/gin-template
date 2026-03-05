// Package router wires HTTP routes to handlers and applies middleware chains.
// All routing decisions live here — handlers never know their own path.
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/example/gin-template/internal/delivery/http/handler"
	"github.com/example/gin-template/internal/delivery/http/middleware"
	"github.com/example/gin-template/pkg/config"
)

// Router holds dependencies needed to construct the Gin engine.
type Router struct {
	cfg         *config.Config
	userHandler *handler.UserHandler
}

// New creates a Router with the given config and handlers.
func New(cfg *config.Config, userHandler *handler.UserHandler) *Router {
	return &Router{cfg: cfg, userHandler: userHandler}
}

// Setup builds and returns the Gin engine with all routes registered.
// Call this once during application startup.
func (r *Router) Setup() *gin.Engine {
	if r.cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	// Global middleware — order matters.
	engine.Use(
		middleware.RequestID(),    // inject/propagate request ID
		middleware.RequestLogger(), // structured request logging
		middleware.CORS(),          // CORS headers
		gin.Recovery(),             // recover from panics
	)

	// Health check — no auth required, useful for load balancer probes.
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Versioned API group
	v1 := engine.Group("/api/v1")
	{
		// Public routes — no JWT required
		auth := v1.Group("/auth")
		{
			auth.POST("/register", r.userHandler.Register)
			auth.POST("/login", r.userHandler.Login)
		}

		// Protected routes — require valid JWT
		protected := v1.Group("")
		protected.Use(middleware.Auth(r.cfg))
		{
			// Any authenticated user can read their own profile
			protected.GET("/me", r.userHandler.GetMe)

			// Admin-only user management
			users := protected.Group("/users")
			users.Use(middleware.RequireRole("admin"))
			{
				users.GET("", r.userHandler.GetAll)
				users.GET("/:id", r.userHandler.GetByID)
				users.PUT("/:id", r.userHandler.Update)
				users.DELETE("/:id", r.userHandler.Delete)
			}
		}
	}

	return engine
}
