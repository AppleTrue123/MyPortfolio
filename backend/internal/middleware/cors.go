package middleware

import (
	"github.com/gin-gonic/gin"
)

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	// 仅允许来自 Cloudflare Pages（以及你可能的自定义域）的跨域请求
	allowedOrigins := map[string]bool{
		"http://localhost:3000":               true, // local dev
		"https://johnngportfolio25.pages.dev": true, // Cloudflare Pages preview/prod
		"https://johnngportfolio25.com":       true, // custom domain
		"https://www.johnngportfolio25.com":   true, // custom domain (www)
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if allowedOrigins[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
		}
		c.Header("Vary", "Origin")
		c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
