package adminauth

import "time"

const SessionLifetime = 7 * 24 * time.Hour

type Session struct {
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
}
