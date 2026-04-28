package models

import "time"

// PasswordReset holds a hashed reset token tied to a user's email.
// Only the SHA-256 hash is persisted; the raw token is sent by email only.
type PasswordReset struct {
	ID        uint      `gorm:"primaryKey" json:"-"`
	Email     string    `gorm:"type:varchar(191);not null;index" json:"-"`
	TokenHash string    `gorm:"type:char(64);not null;uniqueIndex" json:"-"` // hex(SHA-256)
	ExpiresAt time.Time `gorm:"not null" json:"-"`
	CreatedAt time.Time `json:"-"`
}

// IsExpired reports whether the token has passed its expiry time.
func (pr *PasswordReset) IsExpired() bool {
	return time.Now().After(pr.ExpiresAt)
}
