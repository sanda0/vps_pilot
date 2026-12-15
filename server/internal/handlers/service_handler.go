package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/services"
)

// ServiceHandler serves a node's systemd services: /nodes/:id/services.
// Services are read-only; starring one is the only change.
type ServiceHandler struct {
	service services.ServiceService
}

func NewServiceHandler(service services.ServiceService) *ServiceHandler {
	return &ServiceHandler{service: service}
}

// List handles GET /nodes/:id/services.
func (h *ServiceHandler) List(c *gin.Context) {
	nodeID, ok := nodeIDParam(c)
	if !ok {
		return
	}
	list, err := h.service.List(nodeID)
	if err != nil {
		nodeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Star handles PUT /nodes/:id/services/:name/star with {"starred": bool}.
func (h *ServiceHandler) Star(c *gin.Context) {
	nodeID, ok := nodeIDParam(c)
	if !ok {
		return
	}
	var req dto.StarServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "starred (true or false) is required"})
		return
	}
	if err := h.service.SetStarred(nodeID, c.Param("name"), *req.Starred); err != nil {
		nodeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"name": c.Param("name"), "starred": *req.Starred}})
}

func nodeServiceError(c *gin.Context, err error) {
	if errors.Is(err, services.ErrNodeNotFound) || errors.Is(err, services.ErrServiceNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}
