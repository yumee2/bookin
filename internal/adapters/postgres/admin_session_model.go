package postgres

import (
	"time"
	"yumee/booking/internal/application/adminauth"
)

type AdminSessionModel struct {
	TokenHash string     `gorm:"primaryKey;column:token_hash"`
	ExpiresAt time.Time  `gorm:"not null;column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
}

func (AdminSessionModel) TableName() string {
	return "sessions"
}

func toSession(model AdminSessionModel) *adminauth.Session {
	return &adminauth.Session{
		TokenHash: model.TokenHash,
		ExpiresAt: model.ExpiresAt,
		RevokedAt: model.RevokedAt,
	}
}
