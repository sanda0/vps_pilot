package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/services"
)

// ApiTokenHandler serves /tokens: the signed-in user's own API tokens.
type ApiTokenHandler struct {
	service services.ApiTokenService
}

func NewApiTokenHandler(service services.ApiTokenService) *ApiTokenHandler {
	return &ApiTokenHandler{service: service}
}

// List handles GET /tokens
func (h *ApiTokenHandler) List(c *gin.Context) {
	tokens, err := h.service.List(actorID(c))
	if err != nil {
		apiTokenError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tokens})
}

// Create handles POST /tokens. This response is the only one with the token.
func (h *ApiTokenHandler) Create(c *gin.Context) {
	var req dto.CreateApiTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body must be JSON with a name, and optionally role and expires_in_days"})
		return
	}
	token, err := h.service.Create(actorID(c), req)
	if err != nil {
		apiTokenError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusCreated, gin.H{"data": token})
}

// Revoke handles DELETE /tokens/:id
func (h *ApiTokenHandler) Revoke(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid token ID"})
		return
	}
	if err := h.service.Revoke(actorID(c), id); err != nil {
		apiTokenError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "token revoked"})
}

func apiTokenError(c *gin.Context, err error) {
	var invalid services.ErrInvalidApiToken
	switch {
	case errors.As(err, &invalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrApiTokenNotFound), errors.Is(err, services.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrApiTokenExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
