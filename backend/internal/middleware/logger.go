package middleware

import "github.com/gin-gonic/gin"

// Logger returns Gin's standard request logging middleware.
func Logger() gin.HandlerFunc {
	return gin.Logger()
}
