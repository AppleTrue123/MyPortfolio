package handlers

import (
	"context"
	"net/http"

	"portfolio-backend/internal/models"
	"portfolio-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// GetProfile 获取个人资料
func GetProfile(service *services.ProfileService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if prof, err := service.GetProfile(context.Background()); err == nil && prof != nil {
			c.JSON(http.StatusOK, prof)
			return
		}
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
		var req models.UpdateProfileRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		profile, err := service.UpdateProfile(context.Background(), &req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
			return
		}

		c.JSON(http.StatusOK, profile)
	}
}
