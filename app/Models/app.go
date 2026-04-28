package models

import (
	"time"
)

// App represents an application created by a user
type App struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name"`
	Type      string    `gorm:"type:varchar(50);not null" json:"type"`   // e.g., "channel" or "beam"
	Plan      string    `gorm:"type:varchar(50);not null" json:"plan"`   // e.g., "sandbox"
	Status    string    `gorm:"type:varchar(50);not null" json:"status"` // e.g., "active"
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relationships
	Keys  []AppKey  `gorm:"foreignKey:AppID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"keys,omitempty"`
	Stats []AppStat `gorm:"foreignKey:AppID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"stats,omitempty"`
}
