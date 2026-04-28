package models

import (
	"time"
)

// AppStat represents usage metrics for a given application
type AppStat struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	AppID           uint      `gorm:"index;not null" json:"app_id"`
	Timestamp       time.Time `gorm:"index;not null" json:"timestamp"`
	PeakConnections int       `gorm:"not null;default:0" json:"peak_connections"`
	TotalMessages   int       `gorm:"not null;default:0" json:"total_messages"`
}
