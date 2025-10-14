package services

import (
	"context"
	"portfolio-backend/internal/models"
	"portfolio-backend/internal/vector"
)

type ProjectRepository interface {
	GetProjects(ctx context.Context, page, limit int) ([]models.Project, int, error)
	GetFeatured(ctx context.Context) ([]models.Project, error)
	GetProject(ctx context.Context, id string) (*models.Project, error)
	CreateProject(ctx context.Context, req *models.CreateProjectRequest) (*models.Project, error)
	UpdateProject(ctx context.Context, id string, req *models.UpdateProjectRequest) (*models.Project, error)
	DeleteProject(ctx context.Context, id string) error
}

type ProjectService struct {
	repo     ProjectRepository
	milvus   *vector.MilvusClient
	embedder *vector.EmbedderStub
}

func NewProjectService(repo ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) WithVector(m *vector.MilvusClient, e *vector.EmbedderStub) *ProjectService {
	s.milvus = m
	s.embedder = e
	return s
}

func (s *ProjectService) GetProjects(ctx context.Context, page, limit int) ([]models.Project, int, error) {
	return s.repo.GetProjects(ctx, page, limit)
}

func (s *ProjectService) GetProject(ctx context.Context, id string) (*models.Project, bool) {
	p, err := s.repo.GetProject(ctx, id)
	if err != nil || p == nil {
		return nil, false
	}
	return p, true
}

func (s *ProjectService) GetFeatured(ctx context.Context) []models.Project {
	items, err := s.repo.GetFeatured(ctx)
	if err != nil {
		return []models.Project{}
	}
	return items
}

// CreateProject creates a new project
func (s *ProjectService) CreateProject(ctx context.Context, req *models.CreateProjectRequest) (*models.Project, error) {
	return s.repo.CreateProject(ctx, req)
}

// UpdateProject updates an existing project
func (s *ProjectService) UpdateProject(ctx context.Context, id string, req *models.UpdateProjectRequest) (*models.Project, error) {
	return s.repo.UpdateProject(ctx, id, req)
}

// DeleteProject deletes a project
func (s *ProjectService) DeleteProject(ctx context.Context, id string) error {
	return s.repo.DeleteProject(ctx, id)
}
