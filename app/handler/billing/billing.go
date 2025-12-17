package billing

import (
	"cheche-sms-api/dto"
	"cheche-sms-api/handler"
	"cheche-sms-api/modules"
	"net/http"

	"github.com/gin-gonic/gin"
)

type billingHandler struct {
	service modules.Billing
}

func NewHandler(service modules.Billing) handler.Billing {
	return &billingHandler{
		service: service,
	}
}

// ListPackages returns all pricing packages
// @Summary List Pricing Packages
// @Description Get all available pricing tiers/packages
// @Tags Billing
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} dto.PricingTierResponse
// @Failure 500 {object} map[string]string
// @Router /billing/packages [get]
func (h *billingHandler) ListPackages(c *gin.Context) {
	resp, err := h.service.ListPackages(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// CreatePricingTier creates a new pricing tier
// @Summary Create Pricing Tier
// @Description Add a new pricing tier to the system
// @Tags Billing
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body dto.PricingTierRequest true "Pricing Tier Request"
// @Success 200 {object} dto.PricingTierResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /billing/packages [post]
func (h *billingHandler) CreatePricingTier(c *gin.Context) {
	var req dto.PricingTierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.CreatePricingTier(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdatePricingTier updates an existing pricing tier
// @Summary Update Pricing Tier
// @Description Update details of an existing pricing tier
// @Tags Billing
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Pricing Tier ID"
// @Param request body dto.UpdatePricingTierInput true "Update Request"
// @Success 200 {object} dto.PricingTierResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /billing/packages/{id} [put]
func (h *billingHandler) UpdatePricingTier(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdatePricingTierInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.UpdatePricingTier(c, id, req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)

}

// GetByPricingTierID returns a specific pricing tier
// @Summary Get Pricing Tier
// @Description Get details of a specific pricing tier
// @Tags Billing
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Pricing Tier ID"
// @Success 200 {object} dto.PricingTierResponse
// @Failure 500 {object} map[string]string
// @Router /billing/packages/{id} [get]
func (h *billingHandler) GetByPricingTierID(c *gin.Context) {
	id := c.Param("id")

	resp, err := h.service.GetByPricingTierID(c, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)

}

// DeletePricingTier deletes a pricing tier
// @Summary Delete Pricing Tier
// @Description Remove a pricing tier from the system
// @Tags Billing
// @Security ApiKeyAuth
// @Param id path string true "Pricing Tier ID"
// @Success 200 {string} string "Deleted successfully"
// @Failure 500 {object} map[string]string
// @Router /billing/packages/{id} [delete]
func (h *billingHandler) DeletePricingTier(c *gin.Context) {
	id := c.Param("id")

	err := h.service.DeletePricingTier(c, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, "Deleted Sucess fully")

}
