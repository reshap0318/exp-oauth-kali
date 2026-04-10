package models

import "time"

// UserHasApplication represents the many-to-many relationship between users and applications.
type UserHasApplication struct {
	UserID        uint      `gorm:"primaryKey;column:user_id" json:"user_id"`
	ApplicationID uint      `gorm:"primaryKey;column:application_id" json:"application_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	User          User      `gorm:"foreignKey:UserID" json:"-"`
	Application   Application `gorm:"foreignKey:ApplicationID" json:"-"`
}

// TableName specifies the table name for UserHasApplication model.
func (UserHasApplication) TableName() string {
	return "user_has_applications"
}
