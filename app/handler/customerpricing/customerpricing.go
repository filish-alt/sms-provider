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

// CreateCustomerPricing creates a new customer pricing
// @Summary Create Customer Pricing
// @Description Assign a pricing plan to a customer
// @Tags CustomerPricing
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenantId path string true "Tenant ID"
// @Param request body dto.CustomerPricingRequest true "Customer Pricing Request"
// @Success 200 {object} dto.CustomerPricingResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /billing/customer-pricing/{tenantId} [post]
func (h *customerPricingHandler) CreateCustomerPricing(c *gin.Context) {
	var req *dto.CustomerPricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID := c.GetString("tenant_id")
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

// UpdateCustomerPricing updates an existing customer pricing
// @Summary Update Customer Pricing
// @Description Update customer pricing details
// @Tags CustomerPricing
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Customer Pricing ID"
// @Param request body dto.UpdateCustomerPricingInput true "Update Request"
// @Success 200 {object} dto.CustomerPricing
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /billing/customer-pricing/{id} [put]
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

// GetCustomerPricingByID returns a specific customer pricing
// @Summary Get Customer Pricing
// @Description Get details of a specific customer pricing
// @Tags CustomerPricing
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Customer Pricing ID"
// @Success 200 {object} dto.CustomerPricingResponse
// @Failure 500 {object} map[string]string
// @Router /billing/customer-pricing/{id} [get]
func (h *customerPricingHandler) GetCustomerPricingByID(c *gin.Context) {
	id := c.Param("id")

	resp, err := h.service.GetCustomerPricingByID(c, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)

}

// ListCustomerPricing returns all customer pricing for a tenant
// @Summary List Customer Pricing
// @Description Get all pricing plans for a tenant
// @Tags CustomerPricing
// @Produce json
// @Security ApiKeyAuth
// @Param tenant-id path string true "Tenant ID"
// @Success 200 {array} dto.CustomerPricing
// @Failure 500 {object} map[string]string
// @Router /billing/customer-pricing/tenant/{tenant-id} [get]
func (h *customerPricingHandler) ListCustomerPricing(c *gin.Context) {
	tenantId := c.Param("tenant-id")
	resp, err := h.service.ListByTenant(c.Request.Context(), tenantId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
