package repositories

import (
	"gorm.io/gorm"

	"github.com/reshap0318/go-boilerplate/internal/models"
)

// ApplicationRepository provides data access methods for Application.
type ApplicationRepository struct {
	*GenericRepository[models.Application]
}

// NewApplicationRepository creates a new ApplicationRepository.
func NewApplicationRepository(db *gorm.DB) *ApplicationRepository {
	return &ApplicationRepository{
		GenericRepository: NewGenericRepository(db, &models.Application{}),
	}
}
