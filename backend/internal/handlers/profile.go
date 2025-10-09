package handlers

import (
	"net/http"

	"portfolio-backend/internal/models"
	"portfolio-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// GetProfile 获取个人资料
func GetProfile(service *services.ProfileService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 返回一个占位Profile，后续接入Firebase
		c.JSON(http.StatusOK, models.Profile{
			ID:     "me",
			Name:   "Your Name",
			Title:  "全栈开发者",
			Bio:    "热爱用现代技术解决真实问题。",
			Skills: []string{"TypeScript", "React", "Next.js", "Go", "Gin", "Firebase", "Milvus"},
			SocialLinks: map[string]string{
				"github":   "https://github.com/yourname",
				"linkedin": "https://linkedin.com/in/yourname",
			},
			Avatar: "",
		})
	}
}

// UpdateProfile 更新个人资料
func UpdateProfile(service *services.ProfileService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 先返回501，等接入Firebase后实现
		c.JSON(http.StatusNotImplemented, gin.H{"message": "not implemented"})
	}
}
