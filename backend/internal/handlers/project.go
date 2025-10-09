package handlers

import (
	"net/http"
	"strconv"

	"portfolio-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// GetProjects 获取所有项目（分页）
func GetProjects(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

		items, total := service.GetProjects(page, limit)
		hasMore := page*limit < total

		c.JSON(http.StatusOK, gin.H{
			"data":    items,
			"total":   total,
			"page":    page,
			"limit":   limit,
			"hasMore": hasMore,
		})
	}
}

// GetProject 获取单个项目
func GetProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if p, ok := service.GetProject(id); ok {
			c.JSON(http.StatusOK, p)
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
	}
}

// GetFeaturedProjects 获取精选项目
func GetFeaturedProjects(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, service.GetFeatured())
	}
}

// SearchProjects 搜索项目
func SearchProjects(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := c.Query("q")
		c.JSON(http.StatusOK, service.Search(q))
	}
}

// CreateProject/UpdateProject/DeleteProject 在后续接入存储后实现
func CreateProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, gin.H{"message": "not implemented"})
	}
}

func UpdateProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, gin.H{"message": "not implemented"})
	}
}

func DeleteProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, gin.H{"message": "not implemented"})
	}
}
