package webhook

import (
	"cheche-sms-api/dto"
	"cheche-sms-api/modules"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service modules.Webhook
}

func NewHandler(service modules.Webhook) *Handler {
	return &Handler{
		service: service,
	}
}

// CreateWebhook handles webhook creation
// @Summary Create a webhook
// @Description Create a new webhook for event notifications
// @Tags Webhooks
// @Accept json
// @Produce json
// @Param request body dto.CreateWebhookRequest true "Webhook Request"
// @Security ApiKeyAuth
// @Success 201 {object} response.JSONSuccessResult{data=dto.WebhookResponse}
// @Router /webhooks [post]
func (h *Handler) CreateWebhook(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req dto.CreateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bad request"})
		return
	}

	wh, err := h.service.CreateWebhook(c.Request.Context(), tenantID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, wh)
}

// ListWebhooks returns all webhooks for the tenant
// @Summary List webhooks
// @Description Get all webhooks configuration
// @Tags Webhooks
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} response.JSONSuccessResult{data=[]dto.WebhookResponse}
// @Router /webhooks [get]
func (h *Handler) ListWebhooks(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	webhooks, err := h.service.ListWebhooks(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, webhooks)
}

// GetWebhook returns a specific webhook
// @Summary Get webhook
// @Description Get webhook details by ID
// @Tags Webhooks
// @Produce json
// @Param id path string true "Webhook ID"
// @Security ApiKeyAuth
// @Success 200 {object} response.JSONSuccessResult{data=dto.WebhookResponse}
// @Router /webhooks/{id} [get]
func (h *Handler) GetWebhook(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	webhookID := c.Param("id")
	wh, err := h.service.GetWebhook(c.Request.Context(), tenantID, webhookID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	c.JSON(http.StatusOK, wh)
}

// UpdateWebhook updates an existing webhook
// @Summary Update webhook
// @Description Update webhook details
// @Tags Webhooks
// @Accept json
// @Produce json
// @Param id path string true "Webhook ID"
// @Param request body dto.UpdateWebhookRequest true "Update Request"
// @Security ApiKeyAuth
// @Success 200 {object} response.JSONSuccessResult{data=dto.WebhookResponse}
// @Router /webhooks/{id} [put]
func (h *Handler) UpdateWebhook(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	webhookID := c.Param("id")
	var req dto.UpdateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	wh, err := h.service.UpdateWebhook(c.Request.Context(), tenantID, webhookID, &req)
	if err != nil {
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}


	c.JSON(http.StatusOK, wh)
}

// DeleteWebhook deletes a webhook
// @Summary Delete webhook
// @Description Remove a webhook configuration
// @Tags Webhooks
// @Param id path string true "Webhook ID"
// @Security ApiKeyAuth
// @Success 200 {object} response.JSONSuccessResult
// @Router /webhooks/{id} [delete]
func (h *Handler) DeleteWebhook(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
	c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	webhookID := c.Param("id")
	if err := h.service.DeleteWebhook(c.Request.Context(), tenantID, webhookID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, "Deleted Sucess fully")
}
