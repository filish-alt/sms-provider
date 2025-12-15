package auth

import (
	"cheche-sms-api/dto"
	"cheche-sms-api/modules/auth"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	authSvc *auth.Service
}

func NewHandler(authSvc *auth.Service) *Handler {
	return &Handler{authSvc: authSvc}
}

func (h *Handler) Login(c *gin.Context) {
	var req dto.AuthSigninRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.authSvc.Login(c.Request.Context(), &req)
	if err != nil {
		// Differentiate errors if possible, but 401/400 is common for auth failures
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
