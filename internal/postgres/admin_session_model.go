package postgres

import (
	"time"
	"yumee/booking/internal/booking"
)

type AdminSessionModel struct {
	token_hash string `gorm:"primaryKey"`
	expires_at time.Time
	revoked_at time.Time
}

func (AdminSessionModel) TableName() string {
	return "sessions"
}

func toSession(model AdminSessionModel) *booking.Session {
	return &booking.Session{
		TokenHash: model.token_hash,
		ExpiresAt: model.expires_at,
		RevokedAt: model.revoked_at,
	}
}
