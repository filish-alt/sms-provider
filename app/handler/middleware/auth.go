package middleware

import (
	"cheche-sms-api/db"
	"cheche-sms-api/modules"
	"cheche-sms-api/utils"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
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
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := ParseJWT(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		c.Set("tenant_id", claims.TenantID)
		c.Set("user_id", claims.UserID)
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
			UserID:   userID,
			TenantID: tenantID,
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


type Claims struct {
	TenantID string `json:"tenant_id"`
	UserID   string `json:"user_id"`
	jwt.RegisteredClaims
}

func ParseJWT(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte("your-secret-key"), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

