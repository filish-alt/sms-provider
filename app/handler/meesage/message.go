package meesage

import (
	"cheche-sms-api/dto"
	"cheche-sms-api/handler"
	"cheche-sms-api/modules"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	service modules.Message
}

func NewMessageHandler(service modules.Message) handler.Message {
	return &MessageHandler{service: service}
}


// SendMessage handles POST /messages/send
// @Summary Send a single SMS message
// @Tags Messages
// @Accept json
// @Produce json
// @Param request body dto.SendMessageRequest true "Message request"
// @Success 200 {object} dto.SendMessageResponse
// @Router /messages/send [post]
func (h *MessageHandler) SendMessage(c *gin.Context) {
	// Get tenant ID from context (set by auth middleware)
	tenantID := c.GetString("tenant_id")
	apiKeyID := c.GetString("api_key_id")

	// TODO: For now, use test tenant if not set
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}

	var req dto.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	resp, err := h.service.SendMessage(c.Request.Context(), tenantID, apiKeyID, &req)
	if err != nil {
		if resp == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, resp)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// SendBulkMessages handles POST /messages/send-bulk
// @Summary Send bulk SMS messages
// @Tags Messages
// @Accept json
// @Produce json
// @Param request body dto.SendBulkMessageRequest true "Bulk message request"
// @Success 200 {object} dto.SendBulkMessageResponse
// @Router /messages/send-bulk [post]
func (h *MessageHandler) SendBulkMessages(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	apiKeyID := c.GetString("api_key_id")

	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}

	var req dto.SendBulkMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	resp, err := h.service.SendBulkMessages(c.Request.Context(), tenantID, apiKeyID, &req)
	if err != nil {
		if resp == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, resp)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetMessage handles GET /messages/:id
// @Summary Get a message by ID
// @Tags Messages
// @Produce json
// @Param id path string true "Message ID"
// @Success 200 {object} dto.MessageResponse
// @Router /messages/{id} [get]
func (h *MessageHandler) GetMessage(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}

	messageID := c.Param("id")

	resp, err := h.service.GetMessage(c.Request.Context(), tenantID, messageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	if resp == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Message not found",
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ListMessages handles GET /messages
// @Summary List messages with filters
// @Tags Messages
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param status query string false "Filter by status"
// @Param direction query string false "Filter by direction"
// @Success 200 {object} dto.MessageListResponse
// @Router /messages [get]
func (h *MessageHandler) ListMessages(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}

	var req dto.MessageListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	resp, err := h.service.ListMessages(c.Request.Context(), tenantID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetMessageStatus handles GET /messages/:id/status
// @Summary Get message status
// @Tags Messages
// @Produce json
// @Param id path string true "Message ID"
// @Success 200 {object} dto.MessageStatusResponse
// @Router /messages/{id}/status [get]
func (h *MessageHandler) GetMessageStatus(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}

	messageID := c.Param("id")

	resp, err := h.service.GetMessageStatus(c.Request.Context(), tenantID, messageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	if resp == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Message not found",
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}
