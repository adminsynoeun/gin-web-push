package models

import (
	"time"

	"gorm.io/gorm"
)

type Channel struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	CreatedBy            uint           `gorm:"index;null" json:"created_by"`
	Name                 string         `gorm:"type:varchar(191);uniqueIndex;not null" json:"name"`
	Description          string         `json:"description"`
	Cluster              string         `json:"cluster"`
	MultipleEnvironments bool           `json:"multiple_environments"`
	FrontendStack        string         `json:"frontend_stack"`
	BackendStack         string         `json:"backend_stack"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
}
