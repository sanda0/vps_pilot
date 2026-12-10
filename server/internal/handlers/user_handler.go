package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/services"
)

// UserHandler serves the admin-only user management API under /users.
type UserHandler struct {
	service services.UserManagementService
}

func NewUserHandler(service services.UserManagementService) *UserHandler {
	return &UserHandler{service: service}
}

// List handles GET /users
func (h *UserHandler) List(c *gin.Context) {
	users, err := h.service.List()
	if err != nil {
		userError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

// Create handles POST /users
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body must be JSON with username, email, password and role"})
		return
	}
	user, err := h.service.Create(req)
	if err != nil {
		userError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": user})
}

// UpdateRole handles PUT /users/:id/role
func (h *UserHandler) UpdateRole(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	var req dto.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body must be JSON with a role"})
		return
	}
	user, err := h.service.UpdateRole(actorID(c), id, req.Role)
	if err != nil {
		userError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": user})
}

// Delete handles DELETE /users/:id
func (h *UserHandler) Delete(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	if err := h.service.Delete(actorID(c), id); err != nil {
		userError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user removed"})
}

// ResetPassword handles PUT /users/:id/password. The user is signed out of
// every session, including the admin's own when they reset themselves.
func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	var req dto.ResetUserPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body must be JSON with a password"})
		return
	}
	if err := h.service.ResetPassword(id, req.Password); err != nil {
		userError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "password reset; the user's sessions have ended"})
}

// actorID is the signed-in user, set by JwtAuthMiddleware.
func actorID(c *gin.Context) int64 {
	id, _ := c.Get("user_id")
	v, _ := id.(int32)
	return int64(v)
}

func userIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return 0, false
	}
	return id, true
}

func userError(c *gin.Context, err error) {
	var invalid services.ErrInvalidUser
	switch {
	case errors.As(err, &invalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrUserExists), errors.Is(err, services.ErrLastAdmin), errors.Is(err, services.ErrSelfChange):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
