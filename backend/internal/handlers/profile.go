package handlers

import (
	"net/http"

	"portfolio-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// GetProfile 获取个人资料
func GetProfile(service *services.ProfileService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: 实现获取个人资料逻辑
		c.JSON(http.StatusOK, gin.H{"message": "Profile not implemented yet"})
	}
}

// UpdateProfile 更新个人资料
func UpdateProfile(service *services.ProfileService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: 实现更新个人资料逻辑
		c.JSON(http.StatusOK, gin.H{"message": "Profile update not implemented yet"})
	}
}
