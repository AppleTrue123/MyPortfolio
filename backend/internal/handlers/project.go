package handlers

import (
	"context"
	"net/http"
	"strconv"

	"portfolio-backend/internal/models"
	"portfolio-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// GetProjects 获取所有项目（分页）
func GetProjects(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

		items, total, _ := service.GetProjects(context.Background(), page, limit)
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
		if p, ok := service.GetProject(context.Background(), id); ok {
			c.JSON(http.StatusOK, p)
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
	}
}

// GetFeaturedProjects 获取精选项目
func GetFeaturedProjects(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projects := service.GetFeatured(context.Background())
		c.JSON(http.StatusOK, gin.H{
			"projects": projects,
		})
	}
}

// CreateProject creates a new project
func CreateProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateProjectRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		project, err := service.CreateProject(context.Background(), &req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create project"})
			return
		}

		c.JSON(http.StatusCreated, project)
	}
}

// UpdateProject updates an existing project
func UpdateProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req models.UpdateProjectRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		project, err := service.UpdateProject(context.Background(), id, &req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update project"})
			return
		}

		c.JSON(http.StatusOK, project)
	}
}

// DeleteProject deletes a project
func DeleteProject(service *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		err := service.DeleteProject(context.Background(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete project"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Project deleted successfully"})
	}
}
