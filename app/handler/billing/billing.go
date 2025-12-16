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

func (h *billingHandler) ListPackages(c *gin.Context) {
	resp, err := h.service.ListPackages(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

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

func (h *billingHandler) GetByPricingTierID(c *gin.Context) {
	id := c.Param("id")

	resp, err := h.service.GetByPricingTierID(c, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)

}

func (h *billingHandler) DeletePricingTier(c *gin.Context) {
	id := c.Param("id")

	err := h.service.DeletePricingTier(c, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, "Deleted Sucess fully")

}
