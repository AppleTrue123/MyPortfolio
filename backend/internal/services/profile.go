package services

import (
	"context"
	"portfolio-backend/internal/models"
)

type ProfileRepository interface {
	GetProfile(ctx context.Context) (*models.Profile, error)
	UpdateProfile(ctx context.Context, req *models.UpdateProfileRequest) (*models.Profile, error)
}

type ProfileService struct {
	repo ProfileRepository
}

func NewProfileService(repo ProfileRepository) *ProfileService {
	return &ProfileService{repo: repo}
}

func (s *ProfileService) GetProfile(ctx context.Context) (*models.Profile, error) {
	return s.repo.GetProfile(ctx)
}

func (s *ProfileService) UpdateProfile(ctx context.Context, req *models.UpdateProfileRequest) (*models.Profile, error) {
	return s.repo.UpdateProfile(ctx, req)
}
