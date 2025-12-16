package customerpricing

import (
	"cheche-sms-api/dto"
	"cheche-sms-api/handler"
	"cheche-sms-api/modules"
	"net/http"

	"github.com/gin-gonic/gin"
)

type customerPricingHandler struct {
	service modules.CustomerPricing
}

func NewHandler(service modules.CustomerPricing) handler.CustomerPricing {
	return &customerPricingHandler{
		service: service,
	}
}

func (h *customerPricingHandler) CreateCustomerPricing(c *gin.Context) {
	var req *dto.CustomerPricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID := c.GetString("tenantId")
	if tenantID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}

	resp, err := h.service.CreateCustomerPricing(c.Request.Context(), tenantID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *customerPricingHandler) UpdateCustomerPricing(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateCustomerPricingInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Update(c, id, req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)

}

func (h *customerPricingHandler) GetCustomerPricingByID(c *gin.Context) {
	id := c.Param("id")

	resp, err := h.service.GetCustomerPricingByID(c, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)

}

func (h *customerPricingHandler) ListCustomerPricing(c *gin.Context) {
	tenantId := c.Param("tenant-id")
	resp, err := h.service.ListByTenant(c.Request.Context(), tenantId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
