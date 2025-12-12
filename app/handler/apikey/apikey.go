package apikey

import (
	"cheche-sms-api/dto"
	"cheche-sms-api/handler"
	"cheche-sms-api/modules"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ApiKeyHandler struct {
	service modules.Apikey
}

func NewApiKeyHandler(service modules.Apikey) handler.ApiKey {
	return &ApiKeyHandler{service: service}
}

// Create handles POST /api/v1/api-keys
// @Summary Create a new API Key
// @Description Create a new API Key for the authenticated user/tenant
// @Tags API Keys
// @Accept json
// @Produce json
// @Param request body dto.CreateApiKeyRequest true "Create API Key Request"
// @Success 201 {object} dto.CreateApiKeyResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/api-keys [post]
func (h *ApiKeyHandler) Create(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	if tenantID == "" || userID == "" {
		 c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}

	var req dto.CreateApiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.CreateApiKey(c.Request.Context(), tenantID, userID, req.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// List handles GET /api/v1/api-keys
// @Summary List API Keys
// @Description List all API Keys for the authenticated tenant
// @Tags API Keys
// @Accept json
// @Produce json
// @Success 200 {object} map[string][]dto.ApiKeyResponse
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/api-keys [get]
func (h *ApiKeyHandler) List(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		 c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}

	resp, err := h.service.ListApiKeys(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Revoke handles DELETE /api/v1/api-keys/:id
// @Summary Revoke an API Key
// @Description Revoke an existing API Key by ID
// @Tags API Keys
// @Accept json
// @Produce json
// @Param id path string true "API Key ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/api-keys/{id} [delete]
func (h *ApiKeyHandler) Revoke(c *gin.Context) {
	id := c.Param("id")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	if tenantID == "" {
	   c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}

	if err := h.service.RevokeApiKey(c.Request.Context(), id, tenantID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}