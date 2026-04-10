package repositories

import (
	"gorm.io/gorm"

	"github.com/reshap0318/go-boilerplate/internal/models"
)

// UserApplicationRepository provides data access methods for User-Application relationship.
type UserApplicationRepository struct {
	*GenericRepository[models.UserHasApplication]
}

// NewUserApplicationRepository creates a new UserApplicationRepository.
func NewUserApplicationRepository(db *gorm.DB) *UserApplicationRepository {
	return &UserApplicationRepository{
		GenericRepository: NewGenericRepository(db, &models.UserHasApplication{}),
	}
}
