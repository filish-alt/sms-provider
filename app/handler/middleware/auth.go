package middleware

import (
	"cheche-sms-api/db"
	"cheche-sms-api/modules"
	"cheche-sms-api/pkg/auth"
	"cheche-sms-api/utils"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthMiddleware interface {
	ApiKeyAuth() gin.HandlerFunc
	AuthrizationMiddleware() gin.HandlerFunc
	RoleChecker(role string) gin.HandlerFunc
}

type authMiddleware struct {
	service modules.Apikey
}

func InitAuthMiddleware(
	service modules.Apikey,
) AuthMiddleware {
	return &authMiddleware{
		service: service,
	}
}

func (a *authMiddleware) AuthrizationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			return
		}

		tokenStr := parts[1]

		claims, err := auth.ValidateToken(tokenStr)
		if err != nil {
			status := http.StatusUnauthorized
			errMsg := "Invalid or expired token"
			// Check if the error is due to the missing key specifically
			if strings.Contains(err.Error(), "JWT secret key not configured") {
				errMsg = "Server configuration error" // Avoid exposing internal details
				status = http.StatusInternalServerError
				fmt.Printf("JWTMiddleware critical error: %v\n", err) // Log the specific key error server-side
			} else {
				fmt.Printf("Token validation error: %v\n", err) // Log other validation errors
			}
			c.AbortWithStatusJSON(status, gin.H{"error": errMsg})
			return
		}

		// Ensure it's an access token
		if claims.TokenType != auth.AccessTokenType {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Invalid token type provided, expected access token"})
			return
		}

		c.Set("userClaims", claims)
		c.Set("user_id", claims.UserID.String())
		if claims.TenantID != uuid.Nil {
			c.Set("tenant_id", claims.TenantID.String())
		}
		if claims.RoleID != uuid.Nil {
			c.Set("role_id", claims.RoleID.String())
		}
		c.Next()
	}
}

func (a *authMiddleware) RoleChecker(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantIDStr, exists := c.Get("tenant_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		userIDStr, exists := c.Get("user_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		tenantID, err := uuid.Parse(tenantIDStr.(string))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid tenant id"})
			return
		}

		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
			return
		}

		q := db.New(utils.DB)
		hasRole, err := q.CheckUserRole(c.Request.Context(), db.CheckUserRoleParams{
			UserID:   utils.UuidToNull(userID),
			TenantID: utils.UuidToNull(tenantID),
			Name:     role,
		})

		if err != nil {
			fmt.Printf("Role check error: %v\n", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		if !hasRole {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}

		c.Next()
	}
}

func (a *authMiddleware) ApiKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Check Header
		authHeader := c.GetHeader("Authorization")
		apiKey := ""

		if authHeader != "" {
			// Expecting "Bearer sk_live_..."
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 {
				apiKey = parts[1]
			}
		}

		// Also verify X-API-Key header as alternative
		if apiKey == "" {
			apiKey = c.GetHeader("X-API-Key")
		}

		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "API Key required"})
			return
		}

		tenantID, keyID, err := a.service.ValidateApiKey(c.Request.Context(), apiKey)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid API Key"})
			return
		}

		// 3. Set Context
		c.Set("tenant_id", tenantID)
		c.Set("api_key_id", keyID)

		c.Next()
	}
}


