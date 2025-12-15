package registration

import (
	"cheche-sms-api/dto"
	"cheche-sms-api/modules"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service modules.Registration
}

func NewHandler(service modules.Registration) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterTenant(c *gin.Context) {
	var req dto.TenantRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.RegisterTenant(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}) // Or 500 depending on error type
		return
	}

	c.JSON(http.StatusCreated, resp)
}
