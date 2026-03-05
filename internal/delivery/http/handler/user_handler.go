// Package handler contains Gin HTTP handlers (controllers in MVC terms).
// Rules:
//   - Handlers ONLY handle HTTP concerns: parse request, call use case, write response.
//   - No business logic here — delegate everything to the use case layer.
//   - Depend on the UseCase interface, never on the concrete implementation.
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/example/gin-template/internal/delivery/http/middleware"
	userUC "github.com/example/gin-template/internal/usecase/user"
	"github.com/example/gin-template/pkg/apperror"
	"github.com/example/gin-template/pkg/response"
)

// UserHandler groups all user-related HTTP handlers.
type UserHandler struct {
	uc userUC.UseCase
}

// NewUserHandler creates a UserHandler with the injected use case.
func NewUserHandler(uc userUC.UseCase) *UserHandler {
	return &UserHandler{uc: uc}
}

// Register godoc
// @Summary  Register a new user
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body body userUC.RegisterRequest true "Registration payload"
// @Success  201 {object} response.Response{data=userUC.UserResponse}
// @Failure  400 {object} response.Response
// @Failure  409 {object} response.Response
// @Router   /auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req userUC.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrBadRequest(err.Error()))
		return
	}
	result, err := h.uc.Register(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, result)
}

// Login godoc
// @Summary  Login and receive a JWT
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body body userUC.LoginRequest true "Login credentials"
// @Success  200 {object} response.Response{data=userUC.LoginResponse}
// @Failure  401 {object} response.Response
// @Router   /auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req userUC.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrBadRequest(err.Error()))
		return
	}
	result, err := h.uc.Login(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

// GetMe returns the profile of the currently authenticated user.
func (h *UserHandler) GetMe(c *gin.Context) {
	userID, _ := c.Get(middleware.UserIDKey)
	result, err := h.uc.GetByID(c.Request.Context(), userID.(uint))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

// GetAll returns all users (admin only).
func (h *UserHandler) GetAll(c *gin.Context) {
	result, err := h.uc.GetAll(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

// GetByID returns a single user by ID (admin only).
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("invalid user id"))
		return
	}
	result, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

// Update modifies a user's profile (admin only).
func (h *UserHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("invalid user id"))
		return
	}
	var req userUC.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.ErrBadRequest(err.Error()))
		return
	}
	result, err := h.uc.Update(c.Request.Context(), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

// Delete removes a user (admin only).
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.Error(c, apperror.ErrBadRequest("invalid user id"))
		return
	}
	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

func parseID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	return uint(id), err
}
