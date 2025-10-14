package middleware

import (
	"context"
	"net/http"
	"strings"

	"firebase.google.com/go/v4/auth"
	"github.com/gin-gonic/gin"
)

// AuthRequired 认证中间件
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		token := parts[1]

		// Get Firebase Auth client from context (set in main.go)
		authClient, exists := c.Get("authClient")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Auth client not available"})
			c.Abort()
			return
		}

		client, ok := authClient.(*auth.Client)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid auth client type"})
			c.Abort()
			return
		}

		// Verify the token
		ctx := context.Background()
		tokenResult, err := client.VerifyIDToken(ctx, token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Store user info in context for use in handlers
		c.Set("userID", tokenResult.UID)
		c.Set("userEmail", tokenResult.Claims["email"])
		c.Next()
	}
}
