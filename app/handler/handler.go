package handler

import "github.com/gin-gonic/gin"

type ApiKey interface {
	Create(c *gin.Context)
	List(c *gin.Context)
	Revoke(c *gin.Context)
}

type Message interface {
	SendMessage(c *gin.Context)
	SendBulkMessages(c *gin.Context)
	GetMessage(c *gin.Context)
	ListMessages(c *gin.Context)
	GetMessageStatus(c *gin.Context)
}

type Billing interface {
	ListPackages(c *gin.Context)
	CreatePricingTier(c *gin.Context)
	UpdatePricingTier(c *gin.Context)
	GetByPricingTierID(c *gin.Context)
	DeletePricingTier(c *gin.Context)
}

type CustomerPricing interface {
	CreateCustomerPricing(c *gin.Context)
	UpdateCustomerPricing(c *gin.Context)
	GetCustomerPricingByID(c *gin.Context)
	ListCustomerPricing(c *gin.Context)
}

type Tenant interface {
	RegisterCompany(c *gin.Context)
}
