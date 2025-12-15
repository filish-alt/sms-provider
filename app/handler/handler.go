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

type Registration interface {
	RegisterCompany(c *gin.Context)
}
