package models

// AppKey represents credentials for an application
type AppKey struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	AppID       uint   `gorm:"index;not null" json:"app_id"`
	AppIDString string `gorm:"type:varchar(255);uniqueIndex;not null" json:"app_id_string"` // Represents string-based unique ID, similar to Pusher AppID
	Key         string `gorm:"type:varchar(255);uniqueIndex;not null" json:"key"`
	Secret      string `gorm:"type:varchar(255);not null" json:"secret"`
	Cluster     string `gorm:"type:varchar(50);not null" json:"cluster"`
}
