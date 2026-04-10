package dtos

import "github.com/reshap0318/go-boilerplate/internal/models"

// ApplicationRequest represents the request to create or update an application.
type ApplicationRequest struct {
	Name        string  `json:"name" binding:"required,min=3,max=100"`
	Description *string `json:"description" binding:"omitempty,max=255"`
	URL         *string `json:"url" binding:"omitempty,url,max=255"`
}

// ApplicationDTO represents application data transfer object.
type ApplicationDTO struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	URL         *string `json:"url"`
}

// ToApplicationDTO converts Application model to ApplicationDTO.
func ToApplicationDTO(a *models.Application) ApplicationDTO {
	return ApplicationDTO{
		ID:          a.ID,
		Name:        a.Name,
		Description: a.Description,
		URL:         a.URL,
	}
}

// ToApplicationDTOList converts a slice of Application models to ApplicationDTOs.
func ToApplicationDTOList(apps []models.Application) []ApplicationDTO {
	result := make([]ApplicationDTO, len(apps))
	for i, a := range apps {
		result[i] = ToApplicationDTO(&a)
	}
	return result
}

// ApplicationMiniDTO represents a lightweight application for user response.
type ApplicationMiniDTO struct {
	ID   uint    `json:"id"`
	Name string  `json:"name"`
	URL  *string `json:"url"`
}

// ToApplicationMiniDTO converts Application model to ApplicationMiniDTO.
func ToApplicationMiniDTO(a *models.Application) ApplicationMiniDTO {
	return ApplicationMiniDTO{
		ID:   a.ID,
		Name: a.Name,
		URL:  a.URL,
	}
}
