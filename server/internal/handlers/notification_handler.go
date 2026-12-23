package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/services"
)

// NotificationHandler serves the admin-only /notifications API: where
// alerts are sent. Webhook URLs carry secrets, so viewers don't see them.
type NotificationHandler struct {
	service services.NotificationService
}

func NewNotificationHandler(service services.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

// List handles GET /notifications
func (h *NotificationHandler) List(c *gin.Context) {
	list, err := h.service.List()
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Create handles POST /notifications
func (h *NotificationHandler) Create(c *gin.Context) {
	var req dto.CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body must be JSON with a kind and a target"})
		return
	}
	d, err := h.service.Create(req)
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": d})
}

// Update handles PUT /notifications/:id
func (h *NotificationHandler) Update(c *gin.Context) {
	id, ok := notificationIDParam(c)
	if !ok {
		return
	}
	var req dto.UpdateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body must be JSON with a target, enabled or both"})
		return
	}
	d, err := h.service.Update(id, req)
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

// Delete handles DELETE /notifications/:id
func (h *NotificationHandler) Delete(c *gin.Context) {
	id, ok := notificationIDParam(c)
	if !ok {
		return
	}
	if err := h.service.Delete(id); err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "destination removed"})
}

// Test handles POST /notifications/:id/test
func (h *NotificationHandler) Test(c *gin.Context) {
	id, ok := notificationIDParam(c)
	if !ok {
		return
	}
	if err := h.service.Test(id); err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "test message sent"})
}

func notificationIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid destination ID"})
		return 0, false
	}
	return id, true
}

func notificationError(c *gin.Context, err error) {
	var invalid services.ErrInvalidDestination
	var failed services.ErrTestFailed
	switch {
	case errors.As(err, &invalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.As(err, &failed):
		// The destination refused or couldn't be reached; say why.
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrDestinationNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrDestinationExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
