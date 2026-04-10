package models

import (
	"time"

	"gorm.io/gorm"
)

// Application represents an application in the system.
type Application struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Description *string        `gorm:"size:255" json:"description"`
	URL         *string        `gorm:"size:255" json:"url"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Users       []User         `gorm:"many2many:user_has_applications;joinForeignKey:application_id;joinReferences:user_id" json:"users"`
}

// TableName specifies the table name for Application model.
func (Application) TableName() string {
	return "applications"
}
