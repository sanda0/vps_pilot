package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/services"
)

const (
	mcpCallsDefault = 50
	mcpCallsMax     = 200
)

// McpCallHandler serves the admin-only MCP audit log.
type McpCallHandler struct {
	service services.McpAuditService
}

func NewMcpCallHandler(service services.McpAuditService) *McpCallHandler {
	return &McpCallHandler{service: service}
}

// List handles GET /mcp-calls?before=&limit=&username=&tool=&result=, newest
// first.
func (h *McpCallHandler) List(c *gin.Context) {
	filter := dto.McpCallFilter{Username: c.Query("username"), Tool: c.Query("tool"), Result: c.Query("result")}
	switch filter.Result {
	case "", services.McpResultOK, services.McpResultRefused, services.McpResultError:
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "result must be ok, refused or error"})
		return
	}
	if v := c.Query("before"); v != "" {
		before, err := strconv.ParseInt(v, 10, 64)
		if err != nil || before <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "before must be the next value of the previous page"})
			return
		}
		filter.Before = before
	}
	limit, err := strconv.ParseInt(c.Query("limit"), 10, 64)
	if err != nil || limit <= 0 || limit > mcpCallsMax {
		limit = mcpCallsDefault
	}
	filter.Limit = limit

	page, err := h.service.List(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, page)
}
