package models

import "time"

const (
	ProviderGoogle   = "google"
	StatusOK         = "ok"
	StatusNeedsLogin = "needs_login"
)

type User struct {
	ID           uint      `goram:"primaryKey" json:"id"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"notnull" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}


type ProviderAccount struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null;index" json:"user_id"`

	// The same uniqueIndex name on both fields makes ONE composite unique index,
	// so the same Google account can't be linked twice.
	Provider string `gorm:"not null;uniqueIndex:idx_provider_email" json:"provider"`
	Email    string `gorm:"not null;uniqueIndex:idx_provider_email" json:"email"`

	// Encrypted refresh token. json:"-" guarantees it can never leak in a response.
	RefreshToken []byte `gorm:"not null" json:"-"`

	QuotaTotal int64  `gorm:"not null;default:0" json:"quota_total"`
	QuotaUsed  int64  `gorm:"not null;default:0" json:"quota_used"`
	Status     string `gorm:"not null;default:ok" json:"status"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
