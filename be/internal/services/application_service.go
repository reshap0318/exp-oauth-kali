package services

import (
	"context"

	"github.com/reshap0318/go-boilerplate/internal/dtos"
	"github.com/reshap0318/go-boilerplate/internal/helpers"
	"github.com/reshap0318/go-boilerplate/internal/models"
	"github.com/reshap0318/go-boilerplate/internal/repositories"
)

// ApplicationCreate creates a new application.
func (s *Services) ApplicationCreate(ctx context.Context, req dtos.ApplicationRequest) (*dtos.ApplicationDTO, error) {
	s.Logger.LogStart("ApplicationCreate", "Creating application: %s", req.Name)

	application := &models.Application{
		Name:        req.Name,
		Description: req.Description,
	}

	result, err := s.repo.Application.Create(nil, application)
	if err != nil {
		s.Logger.LogEndWithError("ApplicationCreate", "Failed to create application: %v", err)
		return nil, err
	}

	dto := dtos.ToApplicationDTO(result)
	s.Logger.LogEnd("ApplicationCreate", "Application created: %s (ID: %d)", dto.Name, dto.ID)
	return &dto, nil
}

// ApplicationGetAll returns paginated applications.
func (s *Services) ApplicationGetAll(ctx context.Context, opts *repositories.QueryOptions) (*repositories.PagedResult[models.Application], error) {
	if opts == nil {
		opts = &repositories.QueryOptions{}
	}
	if opts.SortBy == "" {
		opts.SortBy = "id"
	}
	if opts.Order == "" {
		opts.Order = "ASC"
	}

	return s.repo.Application.FindAllWithOpts(nil, opts)
}

// ApplicationGetByID returns an application by ID.
func (s *Services) ApplicationGetByID(ctx context.Context, id uint) (*dtos.ApplicationDTO, error) {
	application, err := s.repo.Application.FindByID(nil, id)
	if err != nil {
		return nil, helpers.ErrNotFound
	}

	dto := dtos.ToApplicationDTO(application)
	return &dto, nil
}

// ApplicationUpdate updates an existing application.
func (s *Services) ApplicationUpdate(ctx context.Context, id uint, req dtos.ApplicationRequest) (*dtos.ApplicationDTO, error) {
	s.Logger.LogStart("ApplicationUpdate", "Updating application ID: %d", id)

	updates := map[string]interface{}{
		"name": req.Name,
	}
	if req.Description != nil {
		updates["description"] = req.Description
	}
	if req.URL != nil {
		updates["url"] = req.URL
	}

	result, err := s.repo.Application.UpdateMap(nil, &models.Application{ID: id}, updates)
	if err != nil {
		s.Logger.LogEndWithError("ApplicationUpdate", "Failed to update application: %v", err)
		return nil, err
	}

	dto := dtos.ToApplicationDTO(result)
	s.Logger.LogEnd("ApplicationUpdate", "Application updated: %s (ID: %d)", dto.Name, dto.ID)
	return &dto, nil
}

// ApplicationDelete soft deletes an application.
func (s *Services) ApplicationDelete(ctx context.Context, id uint) error {
	s.Logger.LogStart("ApplicationDelete", "Deleting application ID: %d", id)

	if _, err := s.repo.Application.Delete(nil, id); err != nil {
		s.Logger.LogEndWithError("ApplicationDelete", "Failed to delete application: %v", err)
		return err
	}

	s.Logger.LogEnd("ApplicationDelete", "Application deleted: ID: %d", id)
	return nil
}
