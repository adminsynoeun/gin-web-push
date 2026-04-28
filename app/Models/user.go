package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a developer user account in the system
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Email     string         `gorm:"type:varchar(191);uniqueIndex;not null" json:"email"`
	Password  *string        `gorm:"default:null" json:"-"` // nil for OAuth-only accounts
	APIKey    string         `gorm:"type:varchar(191);uniqueIndex" json:"api_key"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Legacy imported fields
	GitHubID *string `gorm:"uniqueIndex" json:"github_id,omitempty"`
	GoogleID *string `gorm:"uniqueIndex" json:"google_id,omitempty"`
	Apps     []App   `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"apps,omitempty"`
}

// BeforeCreate auto-generates a UUID API key when none is provided.
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.APIKey == "" {
		u.APIKey = uuid.NewString()
	}
	return nil
}
