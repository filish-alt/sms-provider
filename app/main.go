package main

import (
	"cheche-sms-api/initiator"
	"cheche-sms-api/logger"
	"cheche-sms-api/modules/smpp"
	repoBilling "cheche-sms-api/repository/billing"
	repoCustomerPricing "cheche-sms-api/repository/customer_pricing"
	repoMessage "cheche-sms-api/repository/message"
	repoWebhook "cheche-sms-api/repository/webhook"
	"cheche-sms-api/utils"

	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"

	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Cheche SMS API
// @version         1.0
// @description     Cheche SMS API Server.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8000
// @BasePath  /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load Config
	cfg := utils.LoadConfig()

		// Initialize application dependencies
	if err := logger.Init(); err != nil{
       log.Fatalf("failed to initialize logger: %v", err)
	}

	// Initialize Database
	utils.InitDB()
	defer utils.CloseDB()

	// Initialize Kafka
	utils.InitKafka()
	defer utils.CloseKafka()

	// Initialize Repositories for SMPP Service
	billingRepo := repoBilling.NewBillingRepository()
	messageRepo := repoMessage.NewMessageRepository()
	creditRepo := repoCustomerPricing.NewBillingRepository()
	webhookRepo := repoWebhook.NewWebhookRepository()

	// Initialize SMPP Service
	smppService := smpp.NewSMPPService(cfg, billingRepo, *messageRepo, creditRepo, webhookRepo)
	// Set the DLR handler to queue messages to Kafka
	smppService.SetDLRHandler(smppService.ProducerDLRHandler)
	
	if err := smppService.Connect(); err != nil {
		// Log error but don't exit - allows app to start even if SMPP is down (will retry)
		log.Printf("Failed to initially connect SMPP (will retry): %v", err)
	}
	defer smppService.Disconnect()

	// Initialize Workers
	workerPool := smpp.NewWorkerPool(smppService, cfg, cfg.SMPPPoolSize)
	workerPool.Start()
	defer workerPool.Stop()

	// Initialize DLR Workers with the Consumer handler
	dlrWorkerPool := smpp.NewDLRWorkerPool(cfg, smppService.ConsumerDLRHandler)
	dlrWorkerPool.Start(cfg.SMPPPoolSize)
	defer dlrWorkerPool.Stop()



	// Initialize Gin
	r := gin.Default()
	r.Use(CORSMiddleware())

	// Swagger Route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Simple health check route
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":     "pong",
			"smpp_status": smppService.GetPoolStats(),
		})
	})

   	api := r.Group("/api/v1")
	{
		// Initialize Application Modules (API Key, Message, etc.)
		initiator.InitApp(api, smppService, cfg)
		
	}

	// Graceful shutdown handling
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		// service connections
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")

	<-quit
	log.Println("Shutting down server...")
	// Defers will run here in reverse order: DLR Pool Stop, Worker Pool Stop, SMPP Disconnect, Kafka Close, DB Close
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
