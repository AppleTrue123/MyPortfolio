package repository

import (
	"context"
	"portfolio-backend/internal/models"
	"time"

	"cloud.google.com/go/firestore"
)

type FirebaseRepo struct {
	client *firestore.Client
}gud

func NewFirebaseRepo(client *firestore.Client) *FirebaseRepo {
	return &FirebaseRepo{client: client}
}

func (r *FirebaseRepo) GetProjects(ctx context.Context, page, limit int) ([]models.Project, int, error) {
	q := r.client.Collection("projects").OrderBy("createdAt", firestore.Desc).Limit(limit)
	if page > 1 {
		// naive pagination using offset; for large datasets use cursors
		offset := (page - 1) * limit
		q = q.Offset(offset)
	}
	snaps, err := q.Documents(ctx).GetAll()
	if err != nil {
		return nil, 0, err
	}
	var items []models.Project
	for _, s := range snaps {
		var p models.Project
		if err := s.DataTo(&p); err == nil {
			items = append(items, p)
		}
	}
	// count (approx): could be stored or computed via aggregation; here fallback to len
	return items, len(items), nil
}

func (r *FirebaseRepo) GetFeatured(ctx context.Context) ([]models.Project, error) {
	snaps, err := r.client.Collection("projects").Where("featured", "==", true).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	var items []models.Project
	for _, s := range snaps {
		var p models.Project
		if err := s.DataTo(&p); err == nil {
			items = append(items, p)
		}
	}
	return items, nil
}

func (r *FirebaseRepo) GetProject(ctx context.Context, id string) (*models.Project, error) {
	doc := r.client.Collection("projects").Doc(id)
	snap, err := doc.Get(ctx)
	if err != nil {
		return nil, err
	}
	var p models.Project
	if err := snap.DataTo(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *FirebaseRepo) GetProfile(ctx context.Context) (*models.Profile, error) {
	snap, err := r.client.Collection("profile").Doc("me").Get(ctx)
	if err != nil {
		return nil, err
	}
	var prof models.Profile
	if err := snap.DataTo(&prof); err != nil {
		return nil, err
	}
	return &prof, nil
}

// CreateProject creates a new project
func (r *FirebaseRepo) CreateProject(ctx context.Context, req *models.CreateProjectRequest) (*models.Project, error) {
	now := time.Now()
	project := &models.Project{
		ID:           "", // Firestore will generate ID
		Title:        req.Title,
		Description:  req.Description,
		Technologies: req.Technologies,
		Images:       req.Images,
		GithubURL:    req.GithubURL,
		LiveURL:      req.LiveURL,
		Featured:     req.Featured,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	docRef, _, err := r.client.Collection("projects").Add(ctx, project)
	if err != nil {
		return nil, err
	}
	project.ID = docRef.ID

	// Update the document with the generated ID
	_, err = docRef.Set(ctx, project)
	if err != nil {
		return nil, err
	}

	return project, nil
}

// UpdateProject updates an existing project
func (r *FirebaseRepo) UpdateProject(ctx context.Context, id string, req *models.UpdateProjectRequest) (*models.Project, error) {
	docRef := r.client.Collection("projects").Doc(id)

	// Get current project to merge updates
	snap, err := docRef.Get(ctx)
	if err != nil {
		return nil, err
	}

	var current models.Project
	if err := snap.DataTo(&current); err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Title != nil {
		current.Title = *req.Title
	}
	if req.Description != nil {
		current.Description = *req.Description
	}
	if req.Technologies != nil {
		current.Technologies = req.Technologies
	}
	if req.Images != nil {
		current.Images = req.Images
	}
	if req.GithubURL != nil {
		current.GithubURL = *req.GithubURL
	}
	if req.LiveURL != nil {
		current.LiveURL = *req.LiveURL
	}
	if req.Featured != nil {
		current.Featured = *req.Featured
	}

	current.UpdatedAt = time.Now()

	_, err = docRef.Set(ctx, current)
	if err != nil {
		return nil, err
	}

	return &current, nil
}

// DeleteProject deletes a project
func (r *FirebaseRepo) DeleteProject(ctx context.Context, id string) error {
	_, err := r.client.Collection("projects").Doc(id).Delete(ctx)
	return err
}

// UpdateProfile updates the profile
func (r *FirebaseRepo) UpdateProfile(ctx context.Context, req *models.UpdateProfileRequest) (*models.Profile, error) {
	docRef := r.client.Collection("profile").Doc("me")

	// Get current profile to merge updates
	snap, err := docRef.Get(ctx)
	if err != nil {
		return nil, err
	}

	var current models.Profile
	if err := snap.DataTo(&current); err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Name != nil {
		current.Name = *req.Name
	}
	if req.Title != nil {
		current.Title = *req.Title
	}
	if req.Bio != nil {
		current.Bio = *req.Bio
	}
	if req.Skills != nil {
		current.Skills = req.Skills
	}
	if req.SocialLinks != nil {
		current.SocialLinks = req.SocialLinks
	}
	if req.Avatar != nil {
		current.Avatar = *req.Avatar
	}

	_, err = docRef.Set(ctx, current)
	if err != nil {
		return nil, err
	}

	return &current, nil
}
